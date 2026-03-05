package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rashad-admin/url-shortner/backend/internal/models"
	"github.com/rashad-admin/url-shortner/backend/internal/service"
)

// RequireRole enforces minimum role priority.
func RequireRole(rbac *service.RBACService, minimum models.Role) gin.HandlerFunc {
	return func(c *gin.Context) {
		principal := GetPrincipal(c)
		if !rbac.RequireRole(principal, minimum) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "insufficient role"})
			return
		}
		c.Next()
	}
}

// RequireScopes enforces all scopes.
func RequireScopes(rbac *service.RBACService, scopes ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		principal := GetPrincipal(c)
		if !rbac.RequireScopes(principal, scopes...) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "missing required scopes"})
			return
		}
		c.Next()
	}
}
