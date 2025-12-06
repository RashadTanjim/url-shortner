package config

import (
	"fmt"
	"strings"
	"time"

	"github.com/spf13/viper"
)

// Config represents all runtime configuration loaded from environment variables.
type Config struct {
	Server    ServerConfig
	App       AppConfig
	DynamoDB  DynamoDBConfig
	Redis     RedisConfig
	RateLimit RateLimitConfig
	Auth      AuthConfig
	Analytics AnalyticsConfig
}

type ServerConfig struct {
	Port            string
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	ShutdownTimeout time.Duration
}

type AppConfig struct {
	BaseURL string
}

type DynamoDBConfig struct {
	Region           string
	Endpoint         string
	URLsTable        string
	ClickEventsTable string
	UserIndexName    string
	DateIndexName    string
}

type RedisConfig struct {
	Addr     string
	Password string
	DB       int
}

type RateLimitConfig struct {
	Requests int
	Window   time.Duration
}

type AuthConfig struct {
	// APIKeys maps API key -> user ID.
	APIKeys map[string]string
}

type AnalyticsConfig struct {
	GeoIPAPIBaseURL      string
	GeoIPTimeout         time.Duration
	CounterFlushInterval time.Duration
	ClickEventTTLDays    int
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
	v.SetDefault("dynamodb.region", "us-east-1")
	v.SetDefault("dynamodb.endpoint", "")
	v.SetDefault("dynamodb.urls_table", "urls")
	v.SetDefault("dynamodb.click_events_table", "click_events")
	v.SetDefault("dynamodb.user_index_name", "userId-index")
	v.SetDefault("dynamodb.date_index_name", "shortCode-date-index")
	v.SetDefault("redis.addr", "localhost:6379")
	v.SetDefault("redis.password", "")
	v.SetDefault("redis.db", 0)
	v.SetDefault("rate_limit.requests", 120)
	v.SetDefault("rate_limit.window", "1m")
	v.SetDefault("auth.api_keys", "")
	v.SetDefault("analytics.geoip_api_base_url", "http://ip-api.com")
	v.SetDefault("analytics.geoip_timeout", "3s")
	v.SetDefault("analytics.counter_flush_interval", "30s")
	v.SetDefault("analytics.click_event_ttl_days", 90)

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

	geoIPTimeout, err := time.ParseDuration(v.GetString("analytics.geoip_timeout"))
	if err != nil {
		return nil, fmt.Errorf("parse analytics.geoip_timeout: %w", err)
	}

	flushInterval, err := time.ParseDuration(v.GetString("analytics.counter_flush_interval"))
	if err != nil {
		return nil, fmt.Errorf("parse analytics.counter_flush_interval: %w", err)
	}

	cfg := &Config{
		Server: ServerConfig{
			Port:            v.GetString("server.port"),
			ReadTimeout:     readTimeout,
			WriteTimeout:    writeTimeout,
			ShutdownTimeout: shutdownTimeout,
		},
		App: AppConfig{
			BaseURL: strings.TrimRight(v.GetString("app.base_url"), "/"),
		},
		DynamoDB: DynamoDBConfig{
			Region:           v.GetString("dynamodb.region"),
			Endpoint:         v.GetString("dynamodb.endpoint"),
			URLsTable:        v.GetString("dynamodb.urls_table"),
			ClickEventsTable: v.GetString("dynamodb.click_events_table"),
			UserIndexName:    v.GetString("dynamodb.user_index_name"),
			DateIndexName:    v.GetString("dynamodb.date_index_name"),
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
			APIKeys: parseAPIKeys(v.GetString("auth.api_keys")),
		},
		Analytics: AnalyticsConfig{
			GeoIPAPIBaseURL:      strings.TrimRight(v.GetString("analytics.geoip_api_base_url"), "/"),
			GeoIPTimeout:         geoIPTimeout,
			CounterFlushInterval: flushInterval,
			ClickEventTTLDays:    v.GetInt("analytics.click_event_ttl_days"),
		},
	}

	return cfg, nil
}

func parseAPIKeys(raw string) map[string]string {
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
