package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func setupAPIKeyRouter(auth *APIKeyAuth) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(auth.Handler())
	r.GET("/private", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"userId": c.GetString(CtxUserID)})
	})
	return r
}

func TestAPIKeyAuthMissing(t *testing.T) {
	auth := NewAPIKeyAuth(map[string]string{"valid-key": "user-1"}, nil, zap.NewNop())
	r := setupAPIKeyRouter(auth)

	req := httptest.NewRequest(http.MethodGet, "/private", nil)
	resp := httptest.NewRecorder()
	r.ServeHTTP(resp, req)

	require.Equal(t, http.StatusUnauthorized, resp.Code)
}

func TestAPIKeyAuthInvalid(t *testing.T) {
	auth := NewAPIKeyAuth(map[string]string{"valid-key": "user-1"}, nil, zap.NewNop())
	r := setupAPIKeyRouter(auth)

	req := httptest.NewRequest(http.MethodGet, "/private", nil)
	req.Header.Set("X-API-Key", "invalid")
	resp := httptest.NewRecorder()
	r.ServeHTTP(resp, req)

	require.Equal(t, http.StatusUnauthorized, resp.Code)
}

func TestAPIKeyAuthValid(t *testing.T) {
	auth := NewAPIKeyAuth(map[string]string{"valid-key": "user-1"}, nil, zap.NewNop())
	r := setupAPIKeyRouter(auth)

	req := httptest.NewRequest(http.MethodGet, "/private", nil)
	req.Header.Set("X-API-Key", "valid-key")
	resp := httptest.NewRecorder()
	r.ServeHTTP(resp, req)

	require.Equal(t, http.StatusOK, resp.Code)
	require.Contains(t, resp.Body.String(), "user-1")
}
