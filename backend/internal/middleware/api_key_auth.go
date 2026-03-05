package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/rashad-admin/url-shortner/backend/internal/models"
	"github.com/rashad-admin/url-shortner/backend/internal/service"
	"go.uber.org/zap"
)

const (
	CtxUserID = "auth_user_id"
	// #nosec G101 -- request-context key name, not credential material.
	CtxAPIKey      = "auth_api_key"
	CtxPrincipal   = "auth_principal"
	CtxOrgID       = "auth_org_id"
	CtxWorkspaceID = "auth_workspace_id"
	CtxRole        = "auth_role"
)

// APIKeyAuth validates enterprise API keys.
type APIKeyAuth struct {
	authService    APIKeyAuthenticator
	sessionService SessionAuthenticator
	logger         *zap.Logger
}

type APIKeyAuthenticator interface {
	Authenticate(ctx context.Context, presented string) (*models.Principal, error)
}

type SessionAuthenticator interface {
	AuthenticateSession(ctx context.Context, presented string) (*models.Principal, error)
}

func NewAPIKeyAuth(authService APIKeyAuthenticator, logger *zap.Logger) *APIKeyAuth {
	return &APIKeyAuth{authService: authService, logger: logger}
}

func NewEnterpriseAuth(authService APIKeyAuthenticator, sessionService SessionAuthenticator, logger *zap.Logger) *APIKeyAuth {
	return &APIKeyAuth{
		authService:    authService,
		sessionService: sessionService,
		logger:         logger,
	}
}

func (m *APIKeyAuth) Handler() gin.HandlerFunc {
	return func(c *gin.Context) {
		authz := parseBearerToken(c.GetHeader("Authorization"))
		if authz != "" && m.sessionService != nil {
			principal, err := m.sessionService.AuthenticateSession(c.Request.Context(), authz)
			if err == nil {
				setPrincipalContext(c, "session", principal)
				c.Next()
				return
			}
			if c.GetHeader("X-API-Key") == "" {
				switch err {
				case service.ErrInvalidSession, service.ErrUnauthorized:
					c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
				default:
					m.logger.Warn("session auth failed", zap.Error(err))
					c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid session"})
				}
				return
			}
			m.logger.Warn("session auth failed, falling back to API key", zap.Error(err))
		}

		apiKey := c.GetHeader("X-API-Key")
		if apiKey == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing API key"})
			return
		}

		principal, err := m.authService.Authenticate(c.Request.Context(), apiKey)
		if err != nil {
			switch err {
			case service.ErrAPIKeyExpired, service.ErrAPIKeyInactive, service.ErrInvalidAPIKey:
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			default:
				m.logger.Warn("api key auth failed", zap.Error(err))
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid API key"})
			}
			return
		}

		setPrincipalContext(c, apiKey, principal)
		c.Next()
	}
}

func setPrincipalContext(c *gin.Context, apiKey string, principal *models.Principal) {
	c.Set(CtxAPIKey, apiKey)
	c.Set(CtxUserID, principal.UserID)
	c.Set(CtxOrgID, principal.OrgID)
	c.Set(CtxWorkspaceID, principal.WorkspaceID)
	c.Set(CtxRole, principal.Role.String())
	c.Set(CtxPrincipal, principal)
}

func parseBearerToken(headerValue string) string {
	value := strings.TrimSpace(headerValue)
	if value == "" {
		return ""
	}
	if len(value) < 7 || !strings.EqualFold(value[:7], "bearer ") {
		return ""
	}
	return strings.TrimSpace(value[7:])
}

func GetPrincipal(c *gin.Context) *models.Principal {
	value, exists := c.Get(CtxPrincipal)
	if !exists {
		return nil
	}
	principal, ok := value.(*models.Principal)
	if !ok {
		return nil
	}
	return principal
}
