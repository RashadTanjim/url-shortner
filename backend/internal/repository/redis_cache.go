package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/rashad-admin/url-shortner/backend/internal/models"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

const (
	urlCachePrefix      = "url:"
	rateLimitPrefix     = "ratelimit:"
	apiKeyHashKey       = "auth:api_keys"
	defaultURLCacheTTL  = time.Hour
	defaultAPIKeyTTL    = 24 * time.Hour
	maxRateKeyKeepalive = 2
)

// RedisCacheRepository centralizes Redis-based cache and limiter operations.
type RedisCacheRepository struct {
	client    *redis.Client
	logger    *zap.Logger
	urlTTL    time.Duration
	apiKeyTTL time.Duration
}

func NewRedisCacheRepository(client *redis.Client, logger *zap.Logger) *RedisCacheRepository {
	return &RedisCacheRepository{
		client:    client,
		logger:    logger,
		urlTTL:    defaultURLCacheTTL,
		apiKeyTTL: defaultAPIKeyTTL,
	}
}

func (r *RedisCacheRepository) GetCachedURL(ctx context.Context, shortCode string) (*models.URL, error) {
	payload, err := r.client.Get(ctx, urlCachePrefix+shortCode).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, ErrCacheMiss
		}
		return nil, fmt.Errorf("get cached url: %w", err)
	}

	var item models.URL
	if err := json.Unmarshal([]byte(payload), &item); err != nil {
		return nil, fmt.Errorf("unmarshal cached url: %w", err)
	}

	return &item, nil
}

func (r *RedisCacheRepository) SetCachedURL(ctx context.Context, item *models.URL, ttl time.Duration) error {
	if ttl <= 0 {
		ttl = r.urlTTL
	}

	payload, err := json.Marshal(item)
	if err != nil {
		return fmt.Errorf("marshal cached url: %w", err)
	}

	if err := r.client.Set(ctx, urlCachePrefix+item.ShortCode, payload, ttl).Err(); err != nil {
		return fmt.Errorf("set cached url: %w", err)
	}
	return nil
}

func (r *RedisCacheRepository) CheckRateLimit(ctx context.Context, ip string, limit int, window time.Duration) (bool, int64, error) {
	if limit <= 0 {
		return true, 0, nil
	}

	now := time.Now().UTC().UnixMilli()
	windowStart := now - window.Milliseconds()
	key := rateLimitPrefix + ip
	member := uuid.NewString()

	pipe := r.client.TxPipeline()
	pipe.ZRemRangeByScore(ctx, key, "-inf", strconv.FormatInt(windowStart, 10))
	pipe.ZAdd(ctx, key, redis.Z{Score: float64(now), Member: member})
	countCmd := pipe.ZCard(ctx, key)
	pipe.Expire(ctx, key, window*time.Duration(maxRateKeyKeepalive))
	if _, err := pipe.Exec(ctx); err != nil {
		return false, 0, fmt.Errorf("execute rate limit pipeline: %w", err)
	}

	count := countCmd.Val()
	if count > int64(limit) {
		return false, 0, nil
	}
	remaining := int64(limit) - count
	if remaining < 0 {
		remaining = 0
	}

	return true, remaining, nil
}

func (r *RedisCacheRepository) WarmAPIKeys(ctx context.Context, apiKeys map[string]string) error {
	if len(apiKeys) == 0 {
		return nil
	}

	args := make([]interface{}, 0, len(apiKeys)*2)
	for apiKey, userID := range apiKeys {
		args = append(args, apiKey, userID)
	}

	pipe := r.client.TxPipeline()
	pipe.HSet(ctx, apiKeyHashKey, args...)
	pipe.Expire(ctx, apiKeyHashKey, r.apiKeyTTL)
	if _, err := pipe.Exec(ctx); err != nil {
		return fmt.Errorf("warm api keys cache: %w", err)
	}
	return nil
}

func (r *RedisCacheRepository) GetAPIKeyUser(ctx context.Context, apiKey string) (string, error) {
	userID, err := r.client.HGet(ctx, apiKeyHashKey, apiKey).Result()
	if err != nil {
		if err == redis.Nil {
			return "", ErrCacheMiss
		}
		return "", fmt.Errorf("get api key from cache: %w", err)
	}
	return userID, nil
}

func (r *RedisCacheRepository) CacheAPIKey(ctx context.Context, apiKey, userID string) error {
	if err := r.client.HSet(ctx, apiKeyHashKey, apiKey, userID).Err(); err != nil {
		return fmt.Errorf("cache api key: %w", err)
	}
	if err := r.client.Expire(ctx, apiKeyHashKey, r.apiKeyTTL).Err(); err != nil {
		return fmt.Errorf("expire api key cache: %w", err)
	}
	return nil
}
