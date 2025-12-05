package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/gin-gonic/gin"
	"github.com/rashad-admin/url-shortner/backend/internal/config"
	"github.com/rashad-admin/url-shortner/backend/internal/handler"
	"github.com/rashad-admin/url-shortner/backend/internal/middleware"
	"github.com/rashad-admin/url-shortner/backend/internal/repository"
	"github.com/rashad-admin/url-shortner/backend/internal/service"
	"github.com/redis/go-redis/v9"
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
	defer logger.Sync()

	ctx := context.Background()
	ddbClient, err := newDynamoClient(ctx, cfg)
	if err != nil {
		logger.Fatal("failed to initialize dynamodb client", zap.Error(err))
	}

	redisClient := newRedisClient(cfg)
	defer redisClient.Close()
	cacheRepo := repository.NewRedisCacheRepository(redisClient, logger)

	if err := cacheRepo.WarmAPIKeys(ctx, cfg.Auth.APIKeys); err != nil {
		logger.Warn("failed to warm API key cache", zap.Error(err))
	}

	urlRepo := repository.NewDynamoURLRepository(ddbClient, cfg.DynamoDB.URLsTable, cfg.DynamoDB.UserIndexName, logger)
	urlService := service.NewURLService(urlRepo, cfg.App.BaseURL, logger, cacheRepo)
	urlHandler := handler.NewURLHandler(urlService, logger)

	apiKeyAuth := middleware.NewAPIKeyAuth(cfg.Auth.APIKeys, cacheRepo, logger)

	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(gin.Logger())
	r.Use(middleware.NewRateLimitMiddleware(cacheRepo, cfg.RateLimit.Requests, cfg.RateLimit.Window, logger))

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	r.GET("/:shortCode", urlHandler.Redirect)

	v1 := r.Group("/api/v1")
	v1.Use(apiKeyAuth.Handler())
	{
		v1.POST("/urls", urlHandler.Shorten)
		v1.POST("/urls/bulk", urlHandler.BulkShorten)
		v1.GET("/urls", urlHandler.ListByUser)
	}

	srv := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      r,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}

	go func() {
		logger.Info("server starting", zap.String("addr", srv.Addr))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Fatal("server failed", zap.Error(err))
		}
	}()

	shutdownSignals := make(chan os.Signal, 1)
	signal.Notify(shutdownSignals, syscall.SIGINT, syscall.SIGTERM)
	<-shutdownSignals

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
	defer cancel()

	logger.Info("shutdown initiated")
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", zap.Error(err))
	}

	logger.Info("server stopped", zap.Time("time", time.Now().UTC()))
}

func newDynamoClient(ctx context.Context, cfg *config.Config) (*dynamodb.Client, error) {
	options := []func(*awsconfig.LoadOptions) error{
		awsconfig.WithRegion(cfg.DynamoDB.Region),
	}

	if cfg.DynamoDB.Endpoint != "" {
		resolver := aws.EndpointResolverWithOptionsFunc(func(service, region string, options ...interface{}) (aws.Endpoint, error) {
			if service == dynamodb.ServiceID {
				return aws.Endpoint{
					URL:               cfg.DynamoDB.Endpoint,
					SigningRegion:     cfg.DynamoDB.Region,
					HostnameImmutable: true,
				}, nil
			}
			return aws.Endpoint{}, &aws.EndpointNotFoundError{}
		})
		options = append(options, awsconfig.WithEndpointResolverWithOptions(resolver))
	}

	awsCfg, err := awsconfig.LoadDefaultConfig(ctx, options...)
	if err != nil {
		return nil, err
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
