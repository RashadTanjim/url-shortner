package middleware

import (
	"context"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rashad-admin/url-shortner/backend/internal/repository"
	"go.uber.org/zap"
)

const (
	CtxUserID = "auth_user_id"
	CtxAPIKey = "auth_api_key"
)

// APIKeyStore abstracts cache operations for API key validation.
type APIKeyStore interface {
	GetAPIKeyUser(ctx context.Context, apiKey string) (string, error)
	WarmAPIKeys(ctx context.Context, apiKeys map[string]string) error
	CacheAPIKey(ctx context.Context, apiKey, userID string) error
}

// APIKeyAuth validates enterprise API keys.
type APIKeyAuth struct {
	apiKeys map[string]string
	store   APIKeyStore
	logger  *zap.Logger
}

func NewAPIKeyAuth(apiKeys map[string]string, store APIKeyStore, logger *zap.Logger) *APIKeyAuth {
	copyMap := make(map[string]string, len(apiKeys))
	for k, v := range apiKeys {
		copyMap[k] = v
	}
	return &APIKeyAuth{apiKeys: copyMap, store: store, logger: logger}
}

func (m *APIKeyAuth) Handler() gin.HandlerFunc {
	return func(c *gin.Context) {
		apiKey := c.GetHeader("X-API-Key")
		if apiKey == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing API key"})
			return
		}

		if m.store != nil {
			if userID, err := m.store.GetAPIKeyUser(c.Request.Context(), apiKey); err == nil {
				m.attach(c, apiKey, userID)
				return
			} else if !errors.Is(err, repository.ErrCacheMiss) {
				m.logger.Warn("api key cache lookup failed", zap.Error(err))
			}
		}

		userID, ok := m.apiKeys[apiKey]
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid API key"})
			return
		}

		if m.store != nil {
			if err := m.store.CacheAPIKey(c.Request.Context(), apiKey, userID); err != nil {
				m.logger.Warn("failed to write api key cache", zap.Error(err))
			}
		}

		m.attach(c, apiKey, userID)
	}
}

func (m *APIKeyAuth) attach(c *gin.Context, apiKey, userID string) {
	c.Set(CtxAPIKey, apiKey)
	c.Set(CtxUserID, userID)
	c.Next()
}
