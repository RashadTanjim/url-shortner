package middleware

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const (
	CorrelationHeader = "X-Correlation-ID"
	CtxCorrelationID  = "correlation_id"
)

type correlationContextKey string

const correlationIDContextKey correlationContextKey = "correlation_id"

// CorrelationID ensures every request has a correlation ID and propagates it.
func CorrelationID() gin.HandlerFunc {
	return func(c *gin.Context) {
		correlationID := c.GetHeader(CorrelationHeader)
		if correlationID == "" {
			correlationID = uuid.NewString()
		}
		c.Set(CtxCorrelationID, correlationID)
		c.Writer.Header().Set(CorrelationHeader, correlationID)

		ctx := context.WithValue(c.Request.Context(), correlationIDContextKey, correlationID)
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}

func GetCorrelationID(c *gin.Context) string {
	value, exists := c.Get(CtxCorrelationID)
	if !exists {
		return ""
	}
	stringValue, _ := value.(string)
	return stringValue
}
