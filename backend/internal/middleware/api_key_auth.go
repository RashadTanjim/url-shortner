package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

const (
	CtxUserID = "auth_user_id"
	CtxAPIKey = "auth_api_key"
)

// APIKeyAuth validates enterprise API keys.
type APIKeyAuth struct {
	apiKeys map[string]string
}

func NewAPIKeyAuth(apiKeys map[string]string) *APIKeyAuth {
	copyMap := make(map[string]string, len(apiKeys))
	for k, v := range apiKeys {
		copyMap[k] = v
	}
	return &APIKeyAuth{apiKeys: copyMap}
}

func (m *APIKeyAuth) Handler() gin.HandlerFunc {
	return func(c *gin.Context) {
		apiKey := c.GetHeader("X-API-Key")
		if apiKey == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing API key"})
			return
		}
		userID, ok := m.apiKeys[apiKey]
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid API key"})
			return
		}

		c.Set(CtxAPIKey, apiKey)
		c.Set(CtxUserID, userID)
		c.Next()
	}
}
