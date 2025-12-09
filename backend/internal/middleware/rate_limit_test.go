package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type fakeLimiter struct {
	allowed   bool
	remaining int64
	called    bool
}

func (f *fakeLimiter) CheckRateLimit(ctx context.Context, ip string, limit int, window time.Duration) (bool, int64, error) {
	f.called = true
	return f.allowed, f.remaining, nil
}

func TestRateLimitMiddlewareAllowed(t *testing.T) {
	gin.SetMode(gin.TestMode)
	limiter := &fakeLimiter{allowed: true, remaining: 9}

	r := gin.New()
	r.Use(NewRateLimitMiddleware(limiter, 10, time.Minute, zap.NewNop()))
	r.GET("/ok", func(c *gin.Context) { c.Status(http.StatusOK) })

	req := httptest.NewRequest(http.MethodGet, "/ok", nil)
	resp := httptest.NewRecorder()
	r.ServeHTTP(resp, req)

	require.Equal(t, http.StatusOK, resp.Code)
	require.Equal(t, "10", resp.Header().Get("X-RateLimit-Limit"))
	require.Equal(t, "9", resp.Header().Get("X-RateLimit-Remaining"))
	require.True(t, limiter.called)
}

func TestRateLimitMiddlewareDenied(t *testing.T) {
	gin.SetMode(gin.TestMode)
	limiter := &fakeLimiter{allowed: false, remaining: 0}

	r := gin.New()
	r.Use(NewRateLimitMiddleware(limiter, 10, time.Minute, zap.NewNop()))
	r.GET("/ok", func(c *gin.Context) { c.Status(http.StatusOK) })

	req := httptest.NewRequest(http.MethodGet, "/ok", nil)
	resp := httptest.NewRecorder()
	r.ServeHTTP(resp, req)

	require.Equal(t, http.StatusTooManyRequests, resp.Code)
	require.True(t, limiter.called)
}

func TestRateLimitMiddlewareSkipsHealthAndMetrics(t *testing.T) {
	gin.SetMode(gin.TestMode)
	limiter := &fakeLimiter{allowed: false, remaining: 0}

	r := gin.New()
	r.Use(NewRateLimitMiddleware(limiter, 10, time.Minute, zap.NewNop()))
	r.GET("/healthz", func(c *gin.Context) { c.Status(http.StatusOK) })
	r.GET("/metrics", func(c *gin.Context) { c.Status(http.StatusOK) })

	req1 := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	resp1 := httptest.NewRecorder()
	r.ServeHTTP(resp1, req1)
	require.Equal(t, http.StatusOK, resp1.Code)

	req2 := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	resp2 := httptest.NewRecorder()
	r.ServeHTTP(resp2, req2)
	require.Equal(t, http.StatusOK, resp2.Code)

	require.False(t, limiter.called)
}
