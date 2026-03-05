package config

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/viper"
)

// Config represents all runtime configuration loaded from environment variables.
type Config struct {
	Server         ServerConfig
	App            AppConfig
	DynamoDB       DynamoDBConfig
	Redis          RedisConfig
	RateLimit      RateLimitConfig
	Auth           AuthConfig
	Analytics      AnalyticsConfig
	Security       SecurityConfig
	AsyncIngestion AsyncIngestionConfig
	Tracing        TracingConfig
	Export         ExportConfig
	SLO            SLOConfig
}

type ServerConfig struct {
	Port            string
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	ShutdownTimeout time.Duration
}

type AppConfig struct {
	BaseURL          string
	PrimaryDomain    string
	CloudFrontDomain string
}

type DynamoDBConfig struct {
	Region                string
	Endpoint              string
	URLsTable             string
	ClickEventsTable      string
	APIKeysTable          string
	UsersTable            string
	CustomDomainsTable    string
	BlockedDomainsTable   string
	AnalyticsExportsTable string
	WorkspacesTable       string
	WorkspaceMembersTable string
	UserIndexName         string
	DateIndexName         string
	URLLookupIndexName    string
	APIKeyWorkspaceIndex  string
	UserProviderSubIndex  string
	DomainWorkspaceIndex  string
	ExportWorkspaceIndex  string
}

type RedisConfig struct {
	Addr string
	// #nosec G117 -- configuration field name for Redis auth secret.
	Password string
	DB       int
}

type RateLimitConfig struct {
	Requests int
	Window   time.Duration
}

type AuthConfig struct {
	LegacyAPIKeys      map[string]string
	AllowLegacyAPIKeys bool
	APIKeyPepper       string
	GoogleClientIDs    []string
	GoogleAllowedHD    []string
	SessionTTL         time.Duration
	DefaultOrgID       string
	DefaultWorkspaceID string
	DefaultRole        string
	DefaultScopes      []string
}

type AnalyticsConfig struct {
	GeoIPAPIBaseURL      string
	GeoIPTimeout         time.Duration
	CounterFlushInterval time.Duration
	ClickEventTTLDays    int
}

type SecurityConfig struct {
	SafeBrowsingAPIKey   string
	SafeBrowsingEndpoint string
	MaxRiskScore         int
	BlockBots            bool
	BotDetectionMode     string
}

type AsyncIngestionConfig struct {
	Provider          string
	QueueBuffer       int
	WorkerConcurrency int
	SQSQueueURL       string
	KinesisStreamName string
	BatchSize         int
	FlushInterval     time.Duration
}

type TracingConfig struct {
	Enabled      bool
	Exporter     string
	ServiceName  string
	OTLPEndpoint string
	SampleRatio  float64
}

type ExportConfig struct {
	S3Bucket         string
	ScheduleInterval time.Duration
	WebhookTimeout   time.Duration
	BIWebhookURL     string
}

type SLOConfig struct {
	AvailabilityTarget float64
	LatencyP95TargetMS int
}

// Load reads all config from environment using Viper.
func Load() (*Config, error) {
	v := viper.New()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	v.SetDefault("server.port", "8080")
	v.SetDefault("server.read_timeout", "15s")
	v.SetDefault("server.write_timeout", "15s")
	v.SetDefault("server.shutdown_timeout", "15s")

	v.SetDefault("app.base_url", "http://localhost:8080")
	v.SetDefault("app.primary_domain", "localhost:8080")
	v.SetDefault("app.cloudfront_domain", "")

	v.SetDefault("dynamodb.region", "us-east-1")
	v.SetDefault("dynamodb.endpoint", "")
	v.SetDefault("dynamodb.urls_table", "urls")
	v.SetDefault("dynamodb.click_events_table", "click_events")
	v.SetDefault("dynamodb.api_keys_table", "api_keys")
	v.SetDefault("dynamodb.users_table", "users")
	v.SetDefault("dynamodb.custom_domains_table", "custom_domains")
	v.SetDefault("dynamodb.blocked_domains_table", "blocked_domains")
	v.SetDefault("dynamodb.analytics_exports_table", "analytics_exports")
	v.SetDefault("dynamodb.workspaces_table", "workspaces")
	v.SetDefault("dynamodb.workspace_members_table", "workspace_members")
	v.SetDefault("dynamodb.user_index_name", "userId-index")
	v.SetDefault("dynamodb.date_index_name", "shortCode-date-index")
	v.SetDefault("dynamodb.url_lookup_index_name", "lookupKey-index")
	v.SetDefault("dynamodb.api_key_workspace_index", "workspaceId-index")
	v.SetDefault("dynamodb.user_provider_sub_index", "providerSubject-index")
	v.SetDefault("dynamodb.domain_workspace_index", "workspaceId-index")
	v.SetDefault("dynamodb.export_workspace_index", "workspaceId-index")

	v.SetDefault("redis.addr", "localhost:6379")
	v.SetDefault("redis.password", "")
	v.SetDefault("redis.db", 0)

	v.SetDefault("rate_limit.requests", 120)
	v.SetDefault("rate_limit.window", "1m")

	v.SetDefault("auth.api_keys", "")
	v.SetDefault("auth.allow_legacy_api_keys", false)
	v.SetDefault("auth.api_key_pepper", "")
	v.SetDefault("auth.google_client_ids", "")
	v.SetDefault("auth.google_allowed_hd", "")
	v.SetDefault("auth.session_ttl", "12h")
	v.SetDefault("auth.default_org_id", "org-default")
	v.SetDefault("auth.default_workspace_id", "workspace-default")
	v.SetDefault("auth.default_role", "developer")
	v.SetDefault("auth.default_scopes", "")

	v.SetDefault("analytics.geoip_api_base_url", "http://ip-api.com")
	v.SetDefault("analytics.geoip_timeout", "3s")
	v.SetDefault("analytics.counter_flush_interval", "30s")
	v.SetDefault("analytics.click_event_ttl_days", 90)

	v.SetDefault("security.safe_browsing_api_key", "")
	v.SetDefault("security.safe_browsing_endpoint", "https://safebrowsing.googleapis.com/v4/threatMatches:find")
	v.SetDefault("security.max_risk_score", 70)
	v.SetDefault("security.block_bots", false)
	v.SetDefault("security.bot_detection_mode", "passive")

	v.SetDefault("async_ingestion.provider", "memory")
	v.SetDefault("async_ingestion.queue_buffer", 5000)
	v.SetDefault("async_ingestion.worker_concurrency", 4)
	v.SetDefault("async_ingestion.sqs_queue_url", "")
	v.SetDefault("async_ingestion.kinesis_stream_name", "")
	v.SetDefault("async_ingestion.batch_size", 100)
	v.SetDefault("async_ingestion.flush_interval", "3s")

	v.SetDefault("tracing.enabled", true)
	v.SetDefault("tracing.exporter", "stdout")
	v.SetDefault("tracing.service_name", "url-shortener-api")
	v.SetDefault("tracing.otlp_endpoint", "")
	v.SetDefault("tracing.sample_ratio", "1.0")

	v.SetDefault("export.s3_bucket", "")
	v.SetDefault("export.schedule_interval", "12h")
	v.SetDefault("export.webhook_timeout", "5s")
	v.SetDefault("export.bi_webhook_url", "")

	v.SetDefault("slo.availability_target", "99.9")
	v.SetDefault("slo.latency_p95_target_ms", 250)

	readTimeout, err := time.ParseDuration(v.GetString("server.read_timeout"))
	if err != nil {
		return nil, fmt.Errorf("parse server.read_timeout: %w", err)
	}
	writeTimeout, err := time.ParseDuration(v.GetString("server.write_timeout"))
	if err != nil {
		return nil, fmt.Errorf("parse server.write_timeout: %w", err)
	}
	shutdownTimeout, err := time.ParseDuration(v.GetString("server.shutdown_timeout"))
	if err != nil {
		return nil, fmt.Errorf("parse server.shutdown_timeout: %w", err)
	}
	window, err := time.ParseDuration(v.GetString("rate_limit.window"))
	if err != nil {
		return nil, fmt.Errorf("parse rate_limit.window: %w", err)
	}
	sessionTTL, err := time.ParseDuration(v.GetString("auth.session_ttl"))
	if err != nil {
		return nil, fmt.Errorf("parse auth.session_ttl: %w", err)
	}
	geoIPTimeout, err := time.ParseDuration(v.GetString("analytics.geoip_timeout"))
	if err != nil {
		return nil, fmt.Errorf("parse analytics.geoip_timeout: %w", err)
	}
	counterFlushInterval, err := time.ParseDuration(v.GetString("analytics.counter_flush_interval"))
	if err != nil {
		return nil, fmt.Errorf("parse analytics.counter_flush_interval: %w", err)
	}
	asyncFlushInterval, err := time.ParseDuration(v.GetString("async_ingestion.flush_interval"))
	if err != nil {
		return nil, fmt.Errorf("parse async_ingestion.flush_interval: %w", err)
	}
	exportScheduleInterval, err := time.ParseDuration(v.GetString("export.schedule_interval"))
	if err != nil {
		return nil, fmt.Errorf("parse export.schedule_interval: %w", err)
	}
	exportWebhookTimeout, err := time.ParseDuration(v.GetString("export.webhook_timeout"))
	if err != nil {
		return nil, fmt.Errorf("parse export.webhook_timeout: %w", err)
	}
	sampleRatio, err := strconv.ParseFloat(v.GetString("tracing.sample_ratio"), 64)
	if err != nil {
		return nil, fmt.Errorf("parse tracing.sample_ratio: %w", err)
	}
	availabilityTarget, err := strconv.ParseFloat(v.GetString("slo.availability_target"), 64)
	if err != nil {
		return nil, fmt.Errorf("parse slo.availability_target: %w", err)
	}

	cfg := &Config{
		Server: ServerConfig{
			Port:            v.GetString("server.port"),
			ReadTimeout:     readTimeout,
			WriteTimeout:    writeTimeout,
			ShutdownTimeout: shutdownTimeout,
		},
		App: AppConfig{
			BaseURL:          strings.TrimRight(v.GetString("app.base_url"), "/"),
			PrimaryDomain:    strings.TrimSpace(v.GetString("app.primary_domain")),
			CloudFrontDomain: strings.TrimSpace(v.GetString("app.cloudfront_domain")),
		},
		DynamoDB: DynamoDBConfig{
			Region:                v.GetString("dynamodb.region"),
			Endpoint:              v.GetString("dynamodb.endpoint"),
			URLsTable:             v.GetString("dynamodb.urls_table"),
			ClickEventsTable:      v.GetString("dynamodb.click_events_table"),
			APIKeysTable:          v.GetString("dynamodb.api_keys_table"),
			UsersTable:            v.GetString("dynamodb.users_table"),
			CustomDomainsTable:    v.GetString("dynamodb.custom_domains_table"),
			BlockedDomainsTable:   v.GetString("dynamodb.blocked_domains_table"),
			AnalyticsExportsTable: v.GetString("dynamodb.analytics_exports_table"),
			WorkspacesTable:       v.GetString("dynamodb.workspaces_table"),
			WorkspaceMembersTable: v.GetString("dynamodb.workspace_members_table"),
			UserIndexName:         v.GetString("dynamodb.user_index_name"),
			DateIndexName:         v.GetString("dynamodb.date_index_name"),
			URLLookupIndexName:    v.GetString("dynamodb.url_lookup_index_name"),
			APIKeyWorkspaceIndex:  v.GetString("dynamodb.api_key_workspace_index"),
			UserProviderSubIndex:  v.GetString("dynamodb.user_provider_sub_index"),
			DomainWorkspaceIndex:  v.GetString("dynamodb.domain_workspace_index"),
			ExportWorkspaceIndex:  v.GetString("dynamodb.export_workspace_index"),
		},
		Redis: RedisConfig{
			Addr:     v.GetString("redis.addr"),
			Password: v.GetString("redis.password"),
			DB:       v.GetInt("redis.db"),
		},
		RateLimit: RateLimitConfig{
			Requests: v.GetInt("rate_limit.requests"),
			Window:   window,
		},
		Auth: AuthConfig{
			LegacyAPIKeys:      parseLegacyAPIKeys(v.GetString("auth.api_keys")),
			AllowLegacyAPIKeys: v.GetBool("auth.allow_legacy_api_keys"),
			APIKeyPepper:       strings.TrimSpace(v.GetString("auth.api_key_pepper")),
			GoogleClientIDs:    parseStringList(v.GetString("auth.google_client_ids")),
			GoogleAllowedHD:    parseStringList(v.GetString("auth.google_allowed_hd")),
			SessionTTL:         sessionTTL,
			DefaultOrgID:       strings.TrimSpace(v.GetString("auth.default_org_id")),
			DefaultWorkspaceID: strings.TrimSpace(v.GetString("auth.default_workspace_id")),
			DefaultRole:        strings.TrimSpace(v.GetString("auth.default_role")),
			DefaultScopes:      parseStringList(v.GetString("auth.default_scopes")),
		},
		Analytics: AnalyticsConfig{
			GeoIPAPIBaseURL:      strings.TrimRight(v.GetString("analytics.geoip_api_base_url"), "/"),
			GeoIPTimeout:         geoIPTimeout,
			CounterFlushInterval: counterFlushInterval,
			ClickEventTTLDays:    v.GetInt("analytics.click_event_ttl_days"),
		},
		Security: SecurityConfig{
			SafeBrowsingAPIKey:   strings.TrimSpace(v.GetString("security.safe_browsing_api_key")),
			SafeBrowsingEndpoint: strings.TrimSpace(v.GetString("security.safe_browsing_endpoint")),
			MaxRiskScore:         v.GetInt("security.max_risk_score"),
			BlockBots:            v.GetBool("security.block_bots"),
			BotDetectionMode:     strings.TrimSpace(v.GetString("security.bot_detection_mode")),
		},
		AsyncIngestion: AsyncIngestionConfig{
			Provider:          strings.TrimSpace(v.GetString("async_ingestion.provider")),
			QueueBuffer:       v.GetInt("async_ingestion.queue_buffer"),
			WorkerConcurrency: v.GetInt("async_ingestion.worker_concurrency"),
			SQSQueueURL:       strings.TrimSpace(v.GetString("async_ingestion.sqs_queue_url")),
			KinesisStreamName: strings.TrimSpace(v.GetString("async_ingestion.kinesis_stream_name")),
			BatchSize:         v.GetInt("async_ingestion.batch_size"),
			FlushInterval:     asyncFlushInterval,
		},
		Tracing: TracingConfig{
			Enabled:      v.GetBool("tracing.enabled"),
			Exporter:     strings.TrimSpace(v.GetString("tracing.exporter")),
			ServiceName:  strings.TrimSpace(v.GetString("tracing.service_name")),
			OTLPEndpoint: strings.TrimSpace(v.GetString("tracing.otlp_endpoint")),
			SampleRatio:  sampleRatio,
		},
		Export: ExportConfig{
			S3Bucket:         strings.TrimSpace(v.GetString("export.s3_bucket")),
			ScheduleInterval: exportScheduleInterval,
			WebhookTimeout:   exportWebhookTimeout,
			BIWebhookURL:     strings.TrimSpace(v.GetString("export.bi_webhook_url")),
		},
		SLO: SLOConfig{
			AvailabilityTarget: availabilityTarget,
			LatencyP95TargetMS: v.GetInt("slo.latency_p95_target_ms"),
		},
	}

	if cfg.Security.MaxRiskScore <= 0 {
		cfg.Security.MaxRiskScore = 70
	}
	if cfg.AsyncIngestion.QueueBuffer <= 0 {
		cfg.AsyncIngestion.QueueBuffer = 1000
	}
	if cfg.AsyncIngestion.WorkerConcurrency <= 0 {
		cfg.AsyncIngestion.WorkerConcurrency = 2
	}
	if cfg.AsyncIngestion.BatchSize <= 0 {
		cfg.AsyncIngestion.BatchSize = 100
	}

	return cfg, nil
}

func parseLegacyAPIKeys(raw string) map[string]string {
	result := map[string]string{}
	if strings.TrimSpace(raw) == "" {
		return result
	}

	entries := strings.Split(raw, ",")
	for _, entry := range entries {
		parts := strings.SplitN(strings.TrimSpace(entry), ":", 2)
		if len(parts) != 2 {
			continue
		}
		apiKey := strings.TrimSpace(parts[0])
		userID := strings.TrimSpace(parts[1])
		if apiKey == "" || userID == "" {
			continue
		}
		result[apiKey] = userID
	}

	return result
}

func parseStringList(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return []string{}
	}
	parts := strings.Split(raw, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		normalized := strings.TrimSpace(part)
		if normalized == "" {
			continue
		}
		result = append(result, normalized)
	}
	return result
}
