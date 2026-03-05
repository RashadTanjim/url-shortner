package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/acm"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/kinesis"
	"github.com/aws/aws-sdk-go-v2/service/route53"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/gin-gonic/gin"
	"github.com/rashad-admin/url-shortner/backend/internal/config"
	"github.com/rashad-admin/url-shortner/backend/internal/handler"
	appmetrics "github.com/rashad-admin/url-shortner/backend/internal/metrics"
	"github.com/rashad-admin/url-shortner/backend/internal/middleware"
	"github.com/rashad-admin/url-shortner/backend/internal/models"
	"github.com/rashad-admin/url-shortner/backend/internal/repository"
	"github.com/rashad-admin/url-shortner/backend/internal/service"
	"github.com/redis/go-redis/extra/redisotel/v9"
	"github.com/redis/go-redis/v9"
	"go.opentelemetry.io/contrib/instrumentation/github.com/aws/aws-sdk-go-v2/otelaws"
	"go.uber.org/zap"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(fmt.Errorf("load config: %w", err))
	}

	logger, err := zap.NewProduction()
	if err != nil {
		panic(fmt.Errorf("init logger: %w", err))
	}
	defer func() {
		_ = logger.Sync()
	}()

	metrics := appmetrics.New()
	tracingShutdown, err := initTracer(context.Background(), cfg, logger)
	if err != nil {
		logger.Fatal("failed to initialize tracer", zap.Error(err))
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := tracingShutdown(ctx); err != nil {
			logger.Warn("tracer shutdown failed", zap.Error(err))
		}
	}()

	ctx := context.Background()
	ddbClient, err := newDynamoClient(ctx, cfg)
	if err != nil {
		logger.Fatal("failed to initialize dynamodb client", zap.Error(err))
	}

	awsCfg, err := newAWSConfig(ctx, cfg)
	if err != nil {
		logger.Fatal("failed to initialize aws config", zap.Error(err))
	}

	redisClient := newRedisClient(cfg)
	defer func() {
		if err := redisClient.Close(); err != nil {
			logger.Warn("failed to close redis client", zap.Error(err))
		}
	}()
	if cfg.Tracing.Enabled {
		if err := redisotel.InstrumentTracing(redisClient); err != nil {
			logger.Warn("failed to instrument redis tracing", zap.Error(err))
		}
	}
	cacheRepo := repository.NewRedisCacheRepository(redisClient, logger)

	legacyAPIKeys := map[string]string{}
	if cfg.Auth.AllowLegacyAPIKeys {
		legacyAPIKeys = cfg.Auth.LegacyAPIKeys
	}

	if len(legacyAPIKeys) > 0 {
		if err := cacheRepo.WarmAPIKeys(ctx, legacyAPIKeys); err != nil {
			logger.Warn("failed to warm legacy API key cache", zap.Error(err))
		}
	}

	urlRepo := repository.NewDynamoURLRepository(
		ddbClient,
		cfg.DynamoDB.URLsTable,
		cfg.DynamoDB.UserIndexName,
		cfg.DynamoDB.URLLookupIndexName,
		logger,
		metrics,
	)
	clickRepo := repository.NewDynamoClickEventRepository(ddbClient, cfg.DynamoDB.ClickEventsTable, cfg.DynamoDB.DateIndexName, logger, metrics)
	apiKeyRepo := repository.NewDynamoAPIKeyRepository(ddbClient, cfg.DynamoDB.APIKeysTable, cfg.DynamoDB.APIKeyWorkspaceIndex, logger, metrics)
	userRepo := repository.NewDynamoUserRepository(ddbClient, cfg.DynamoDB.UsersTable, cfg.DynamoDB.UserProviderSubIndex, metrics)
	domainRepo := repository.NewDynamoDomainRepository(ddbClient, cfg.DynamoDB.CustomDomainsTable, cfg.DynamoDB.DomainWorkspaceIndex, metrics)
	blockedRepo := repository.NewDynamoBlockedDomainRepository(ddbClient, cfg.DynamoDB.BlockedDomainsTable, metrics)
	exportRepo := repository.NewDynamoExportRepository(ddbClient, cfg.DynamoDB.AnalyticsExportsTable, cfg.DynamoDB.ExportWorkspaceIndex, metrics)

	rbacService := service.NewRBACService()
	authService := service.NewAuthService(apiKeyRepo, cacheRepo, legacyAPIKeys, cfg.Auth.APIKeyPepper, logger)
	oauthService := service.NewOAuthService(
		userRepo,
		cacheRepo,
		service.NewGoogleIDTokenVerifier(cfg.Auth.GoogleClientIDs),
		service.OAuthConfig{
			SessionTTL:          cfg.Auth.SessionTTL,
			AllowedHostedDomain: cfg.Auth.GoogleAllowedHD,
			DefaultOrgID:        cfg.Auth.DefaultOrgID,
			DefaultWorkspaceID:  cfg.Auth.DefaultWorkspaceID,
			DefaultRole:         models.NormalizeRole(cfg.Auth.DefaultRole),
			DefaultScopes:       cfg.Auth.DefaultScopes,
		},
		logger,
	)
	domainService := service.NewDomainService(
		domainRepo,
		service.NewAWSCertificateAutomation(acm.NewFromConfig(awsCfg)),
		service.NewRoute53Automation(route53.NewFromConfig(awsCfg)),
		cfg.App.CloudFrontDomain,
	)
	geoIPService := service.NewGeoIPService(cfg.Analytics.GeoIPAPIBaseURL, cfg.Analytics.GeoIPTimeout, logger)
	safeBrowsing := service.NewGoogleSafeBrowsingChecker(cfg.Security.SafeBrowsingEndpoint, cfg.Security.SafeBrowsingAPIKey, cfg.Analytics.GeoIPTimeout)
	abuseService := service.NewAbuseService(blockedRepo, safeBrowsing, cfg.Security.MaxRiskScore, logger)
	analyticsService := service.NewAnalyticsService(clickRepo, urlRepo, cacheRepo, geoIPService, cfg.Analytics.ClickEventTTLDays, logger)
	urlService := service.NewURLService(
		urlRepo,
		cfg.App.BaseURL,
		cfg.App.PrimaryDomain,
		logger,
		cacheRepo,
		cacheRepo,
		domainService,
		metrics,
		abuseService,
	)

	var s3Client *s3.Client
	if strings.TrimSpace(cfg.Export.S3Bucket) != "" {
		s3Client = s3.NewFromConfig(awsCfg)
	}
	exportService := service.NewExportService(exportRepo, analyticsService, s3Client, cfg.Export.S3Bucket, cfg.Export.ScheduleInterval, cfg.Export.WebhookTimeout, cfg.Export.BIWebhookURL, logger)

	clickIngestion := newClickIngestion(cfg, awsCfg, logger)
	urlHandler := handler.NewURLHandler(urlService, analyticsService, authService, domainService, abuseService, exportService, clickIngestion, logger, metrics)
	authHandler := handler.NewAuthHandler(oauthService, logger)

	workerCtx, workerCancel := context.WithCancel(context.Background())
	defer workerCancel()

	if clickIngestion != nil {
		clickIngestion.Start(workerCtx, func(ctx context.Context, payload service.ClickEventPayload) error {
			return analyticsService.TrackClick(ctx, payload.ShortCode, payload.IP, payload.UserAgent, payload.Referer)
		})
	}
	exportService.Start(workerCtx)
	go startClickFlusher(workerCtx, analyticsService, cfg.Analytics.CounterFlushInterval, logger)

	apiKeyAuth := middleware.NewEnterpriseAuth(authService, oauthService, logger)

	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(gin.Logger())
	r.Use(middleware.CorrelationID())
	r.Use(middleware.Tracing(cfg.Tracing.ServiceName))
	r.Use(middleware.NewRateLimitMiddleware(cacheRepo, cfg.RateLimit.Requests, cfg.RateLimit.Window, logger))

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":                "ok",
			"sloAvailabilityTarget": cfg.SLO.AvailabilityTarget,
			"sloLatencyP95MS":       cfg.SLO.LatencyP95TargetMS,
		})
	})
	r.GET("/metrics", gin.WrapH(metrics.Handler()))
	r.GET("/openapi.yaml", handler.OpenAPISpec)
	r.GET("/:shortCode", middleware.BotFilter(cfg.Security.BlockBots), urlHandler.Redirect)

	v1Public := r.Group("/api/v1")
	{
		v1Public.POST("/auth/google", authHandler.GoogleSignIn)
	}

	v1 := r.Group("/api/v1")
	v1.Use(apiKeyAuth.Handler())
	{
		v1.GET("/auth/me", authHandler.Me)
		v1.POST("/auth/logout", authHandler.Logout)

		v1.POST("/urls", middleware.RequireScopes(rbacService, "links:write"), urlHandler.Shorten)
		v1.POST("/urls/bulk", middleware.RequireScopes(rbacService, "links:write"), urlHandler.BulkShorten)
		v1.GET("/urls", middleware.RequireScopes(rbacService, "links:read"), urlHandler.ListByUser)
		v1.PATCH("/urls/:shortCode", middleware.RequireScopes(rbacService, "links:write"), urlHandler.UpdateURL)
		v1.POST("/urls/:shortCode/pause", middleware.RequireScopes(rbacService, "links:write"), urlHandler.PauseURL)
		v1.POST("/urls/:shortCode/reactivate", middleware.RequireScopes(rbacService, "links:write"), urlHandler.ReactivateURL)
		v1.POST("/urls/:shortCode/password/verify", middleware.RequireScopes(rbacService, "links:read"), urlHandler.VerifyLinkPassword)
		v1.GET("/urls/:shortCode/analytics", middleware.RequireScopes(rbacService, "analytics:read"), urlHandler.Analytics)

		v1.POST("/domains", middleware.RequireScopes(rbacService, "domains:write"), urlHandler.CreateDomain)
		v1.GET("/domains", middleware.RequireScopes(rbacService, "domains:read"), urlHandler.ListDomains)
		v1.POST("/domains/:domainName/verify", middleware.RequireScopes(rbacService, "domains:write"), urlHandler.VerifyDomain)

		v1.POST("/exports", middleware.RequireScopes(rbacService, "analytics:read"), urlHandler.RequestExport)
		v1.GET("/exports", middleware.RequireScopes(rbacService, "analytics:read"), urlHandler.ListExports)

		admin := v1.Group("")
		admin.Use(middleware.RequireRole(rbacService, models.RoleAdmin))
		{
			admin.POST("/api-keys", middleware.RequireScopes(rbacService, "api_keys:write"), urlHandler.CreateAPIKey)
			admin.GET("/api-keys", middleware.RequireScopes(rbacService, "api_keys:read"), urlHandler.ListAPIKeys)
			admin.POST("/api-keys/:apiKeyId/rotate", middleware.RequireScopes(rbacService, "api_keys:write"), urlHandler.RotateAPIKey)
			admin.POST("/api-keys/:apiKeyId/deactivate", middleware.RequireScopes(rbacService, "api_keys:write"), urlHandler.DeactivateAPIKey)
			admin.POST("/security/blocked-domains", middleware.RequireScopes(rbacService, "security:write"), urlHandler.AddBlockedDomain)
			admin.GET("/security/blocked-domains", middleware.RequireScopes(rbacService, "security:read"), urlHandler.ListBlockedDomains)
		}
	}

	srv := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      r,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}

	go func() {
		logger.Info("server starting", zap.String("addr", srv.Addr), zap.String("asyncProvider", cfg.AsyncIngestion.Provider))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Fatal("server failed", zap.Error(err))
		}
	}()

	shutdownSignals := make(chan os.Signal, 1)
	signal.Notify(shutdownSignals, syscall.SIGINT, syscall.SIGTERM)
	<-shutdownSignals

	workerCancel()
	finalFlushCtx, finalFlushCancel := context.WithTimeout(context.Background(), 8*time.Second)
	if err := analyticsService.FlushBufferedCounters(finalFlushCtx); err != nil {
		logger.Warn("failed final click counter flush", zap.Error(err))
	}
	finalFlushCancel()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
	defer cancel()

	logger.Info("shutdown initiated")
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", zap.Error(err))
	}
	logger.Info("server stopped", zap.Time("time", time.Now().UTC()))
}

func newClickIngestion(cfg *config.Config, awsCfg aws.Config, logger *zap.Logger) service.ClickEventIngestion {
	switch strings.ToLower(strings.TrimSpace(cfg.AsyncIngestion.Provider)) {
	case "sqs":
		if cfg.AsyncIngestion.SQSQueueURL == "" {
			logger.Warn("SQS ingestion requested but queue URL is empty; falling back to memory")
			return service.NewMemoryClickIngestion(cfg.AsyncIngestion.QueueBuffer, cfg.AsyncIngestion.WorkerConcurrency, logger)
		}
		return service.NewSQSClickIngestion(sqs.NewFromConfig(awsCfg), cfg.AsyncIngestion.SQSQueueURL, cfg.AsyncIngestion.WorkerConcurrency, logger)
	case "kinesis":
		if cfg.AsyncIngestion.KinesisStreamName == "" {
			logger.Warn("Kinesis ingestion requested but stream name is empty; falling back to memory")
			return service.NewMemoryClickIngestion(cfg.AsyncIngestion.QueueBuffer, cfg.AsyncIngestion.WorkerConcurrency, logger)
		}
		return service.NewKinesisClickIngestion(kinesis.NewFromConfig(awsCfg), cfg.AsyncIngestion.KinesisStreamName, logger)
	default:
		return service.NewMemoryClickIngestion(cfg.AsyncIngestion.QueueBuffer, cfg.AsyncIngestion.WorkerConcurrency, logger)
	}
}

func startClickFlusher(ctx context.Context, analytics *service.AnalyticsService, interval time.Duration, logger *zap.Logger) {
	if interval <= 0 {
		interval = 30 * time.Second
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			flushCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
			if err := analytics.FlushBufferedCounters(flushCtx); err != nil {
				logger.Warn("click counter flush failed", zap.Error(err))
			}
			cancel()
		}
	}
}

func newAWSConfig(ctx context.Context, cfg *config.Config) (aws.Config, error) {
	options := []func(*awsconfig.LoadOptions) error{awsconfig.WithRegion(cfg.DynamoDB.Region)}
	awsCfg, err := awsconfig.LoadDefaultConfig(ctx, options...)
	if err != nil {
		return aws.Config{}, err
	}
	if cfg.Tracing.Enabled {
		otelaws.AppendMiddlewares(&awsCfg.APIOptions)
	}
	return awsCfg, nil
}

func newDynamoClient(ctx context.Context, cfg *config.Config) (*dynamodb.Client, error) {
	awsCfg, err := awsconfig.LoadDefaultConfig(ctx, awsconfig.WithRegion(cfg.DynamoDB.Region))
	if err != nil {
		return nil, err
	}
	if cfg.Tracing.Enabled {
		otelaws.AppendMiddlewares(&awsCfg.APIOptions)
	}
	if cfg.DynamoDB.Endpoint != "" {
		return dynamodb.NewFromConfig(awsCfg, func(o *dynamodb.Options) {
			o.BaseEndpoint = aws.String(cfg.DynamoDB.Endpoint)
		}), nil
	}
	return dynamodb.NewFromConfig(awsCfg), nil
}

func newRedisClient(cfg *config.Config) *redis.Client {
	return redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Addr,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})
}
