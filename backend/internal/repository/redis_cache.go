package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/rashad-admin/url-shortner/backend/internal/models"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

const (
	urlCachePrefix  = "url:"
	rateLimitPrefix = "ratelimit:"
	// #nosec G101 -- Redis namespace key, not a credential.
	apiKeyHashKey       = "auth:api_keys"
	authPrincipalPrefix = "authv2:"
	authPrincipalIndex  = "authv2:index:"
	oneTimeAccessPrefix = "onetime:"
	clickBufferPrefix   = "clickbuf:"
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
	member := fmt.Sprintf("%d:%s", now, uuid.NewString())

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

func (r *RedisCacheRepository) GetCachedPrincipal(ctx context.Context, cacheKey string) (*models.Principal, error) {
	payload, err := r.client.Get(ctx, authPrincipalPrefix+cacheKey).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, ErrCacheMiss
		}
		return nil, fmt.Errorf("get auth principal cache: %w", err)
	}

	var principal models.Principal
	if err := json.Unmarshal([]byte(payload), &principal); err != nil {
		return nil, fmt.Errorf("unmarshal auth principal cache: %w", err)
	}
	return &principal, nil
}

func (r *RedisCacheRepository) SetCachedPrincipal(ctx context.Context, cacheKey string, principal *models.Principal, ttl time.Duration) error {
	if ttl <= 0 {
		ttl = r.apiKeyTTL
	}
	payload, err := json.Marshal(principal)
	if err != nil {
		return fmt.Errorf("marshal auth principal cache: %w", err)
	}
	if err := r.client.Set(ctx, authPrincipalPrefix+cacheKey, payload, ttl).Err(); err != nil {
		return fmt.Errorf("set auth principal cache: %w", err)
	}
	return nil
}

func (r *RedisCacheRepository) InvalidatePrincipal(ctx context.Context, cacheKey string) error {
	if err := r.client.Del(ctx, authPrincipalPrefix+cacheKey).Err(); err != nil {
		return fmt.Errorf("delete auth principal cache: %w", err)
	}
	return nil
}

func (r *RedisCacheRepository) LinkPrincipalCacheKey(ctx context.Context, apiKeyID, cacheKey string, ttl time.Duration) error {
	apiKeyID = strings.TrimSpace(apiKeyID)
	cacheKey = strings.TrimSpace(cacheKey)
	if apiKeyID == "" || cacheKey == "" {
		return nil
	}
	if ttl <= 0 {
		ttl = r.apiKeyTTL
	}

	indexKey := authPrincipalIndex + apiKeyID
	pipe := r.client.TxPipeline()
	pipe.SAdd(ctx, indexKey, cacheKey)
	pipe.Expire(ctx, indexKey, ttl)
	if _, err := pipe.Exec(ctx); err != nil {
		return fmt.Errorf("link principal cache key: %w", err)
	}
	return nil
}

func (r *RedisCacheRepository) InvalidatePrincipalsByAPIKeyID(ctx context.Context, apiKeyID string) error {
	apiKeyID = strings.TrimSpace(apiKeyID)
	if apiKeyID == "" {
		return nil
	}

	indexKey := authPrincipalIndex + apiKeyID
	cacheKeys, err := r.client.SMembers(ctx, indexKey).Result()
	if err != nil && err != redis.Nil {
		return fmt.Errorf("list principal cache index: %w", err)
	}

	redisKeys := make([]string, 0, len(cacheKeys)+1)
	for _, cacheKey := range cacheKeys {
		cacheKey = strings.TrimSpace(cacheKey)
		if cacheKey == "" {
			continue
		}
		redisKeys = append(redisKeys, authPrincipalPrefix+cacheKey)
	}
	redisKeys = append(redisKeys, indexKey)

	if err := r.client.Del(ctx, redisKeys...).Err(); err != nil {
		return fmt.Errorf("delete principal cache index: %w", err)
	}
	return nil
}

func (r *RedisCacheRepository) AcquireOneTimeAccess(ctx context.Context, lookupKey string, ttl time.Duration) (bool, error) {
	if ttl <= 0 {
		ttl = 365 * 24 * time.Hour
	}
	result, err := r.client.SetArgs(ctx, oneTimeAccessPrefix+lookupKey, "1", redis.SetArgs{
		TTL:  ttl,
		Mode: "NX",
	}).Result()
	if err != nil {
		return false, fmt.Errorf("set one-time access: %w", err)
	}
	return result == "OK", nil
}

func (r *RedisCacheRepository) IncrementClickBuffer(ctx context.Context, shortCode string) error {
	if err := r.client.Incr(ctx, clickBufferPrefix+shortCode).Err(); err != nil {
		return fmt.Errorf("increment click buffer: %w", err)
	}
	return nil
}

func (r *RedisCacheRepository) FlushClickBuffers(ctx context.Context, handler func(shortCode string, delta int64) error) error {
	var cursor uint64
	pattern := clickBufferPrefix + "*"

	for {
		keys, nextCursor, err := r.client.Scan(ctx, cursor, pattern, 100).Result()
		if err != nil {
			return fmt.Errorf("scan click buffers: %w", err)
		}

		for _, key := range keys {
			deltaRaw, err := r.client.GetDel(ctx, key).Result()
			if err != nil {
				if err == redis.Nil {
					continue
				}
				return fmt.Errorf("read buffered counter for %s: %w", key, err)
			}

			delta, err := strconv.ParseInt(deltaRaw, 10, 64)
			if err != nil {
				r.logger.Warn("invalid buffered counter value", zap.String("key", key), zap.String("value", deltaRaw))
				continue
			}
			if delta <= 0 {
				continue
			}

			shortCode := strings.TrimPrefix(key, clickBufferPrefix)
			if err := handler(shortCode, delta); err != nil {
				// Best effort rollback to avoid losing counts.
				if rollbackErr := r.client.IncrBy(ctx, key, delta).Err(); rollbackErr != nil {
					r.logger.Error(
						"failed to rollback click buffer after handler error",
						zap.Error(rollbackErr),
						zap.String("shortCode", shortCode),
						zap.Int64("delta", delta),
					)
				}
				return fmt.Errorf("flush buffered counter for %s: %w", shortCode, err)
			}
		}

		cursor = nextCursor
		if cursor == 0 {
			break
		}
	}

	return nil
}
