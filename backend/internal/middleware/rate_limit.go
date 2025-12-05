package middleware

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// RateLimiter checks whether an IP can proceed.
type RateLimiter interface {
	CheckRateLimit(ctx context.Context, ip string, limit int, window time.Duration) (bool, int64, error)
}

func NewRateLimitMiddleware(limiter RateLimiter, limit int, window time.Duration, logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.Request.URL.Path
		if path == "/healthz" || strings.HasPrefix(path, "/metrics") {
			c.Next()
			return
		}

		ip := c.ClientIP()
		allowed, remaining, err := limiter.CheckRateLimit(c.Request.Context(), ip, limit, window)
		if err != nil {
			logger.Warn("rate limiter failed", zap.Error(err), zap.String("ip", ip))
			c.Next()
			return
		}

		c.Header("X-RateLimit-Limit", fmt.Sprintf("%d", limit))
		c.Header("X-RateLimit-Remaining", fmt.Sprintf("%d", remaining))

		if !allowed {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": "rate limit exceeded"})
			return
		}
		c.Next()
	}
}
