package handler

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rashad-admin/url-shortner/backend/internal/middleware"
	"github.com/rashad-admin/url-shortner/backend/internal/models"
	"github.com/rashad-admin/url-shortner/backend/internal/repository"
	"github.com/rashad-admin/url-shortner/backend/internal/service"
	"go.uber.org/zap"
)

type OAuthService interface {
	Enabled() bool
	SignInWithGoogle(ctx context.Context, req models.GoogleSignInRequest) (*models.GoogleSignInResponse, error)
	LogoutSession(ctx context.Context, presented string) error
	GetUserByID(ctx context.Context, userID string) (*models.User, error)
}

// AuthHandler handles browser session authentication routes.
type AuthHandler struct {
	oauth  OAuthService
	logger *zap.Logger
}

func NewAuthHandler(oauth OAuthService, logger *zap.Logger) *AuthHandler {
	return &AuthHandler{oauth: oauth, logger: logger}
}

func (h *AuthHandler) GoogleSignIn(c *gin.Context) {
	if h.oauth == nil || !h.oauth.Enabled() {
		c.JSON(http.StatusNotImplemented, gin.H{"error": service.ErrGoogleAuthDisabled.Error()})
		return
	}

	var req models.GoogleSignInRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 8*time.Second)
	defer cancel()
	response, err := h.oauth.SignInWithGoogle(ctx, req)
	if err != nil {
		h.handleAuthError(c, err)
		return
	}

	c.JSON(http.StatusOK, response)
}

func (h *AuthHandler) Me(c *gin.Context) {
	principal := middleware.GetPrincipal(c)
	if principal == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": service.ErrUnauthorized.Error()})
		return
	}

	response := models.SessionProfileResponse{
		Principal: *principal,
	}
	if h.oauth == nil {
		c.JSON(http.StatusOK, response)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	user, err := h.oauth.GetUserByID(ctx, principal.UserID)
	if err != nil {
		if !errors.Is(err, repository.ErrNotFound) {
			h.logger.Warn("failed to load user profile for /auth/me", zap.Error(err), zap.String("userId", principal.UserID))
		}
		c.JSON(http.StatusOK, response)
		return
	}
	response.User = models.ToAuthUserResponse(user)
	c.JSON(http.StatusOK, response)
}

func (h *AuthHandler) Logout(c *gin.Context) {
	if h.oauth == nil {
		c.JSON(http.StatusOK, gin.H{"status": "logged_out"})
		return
	}

	token := parseBearerToken(c.GetHeader("Authorization"))
	if token == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": service.ErrInvalidSession.Error()})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
	defer cancel()
	if err := h.oauth.LogoutSession(ctx, token); err != nil {
		h.handleAuthError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "logged_out"})
}

func (h *AuthHandler) handleAuthError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrGoogleAuthDisabled):
		c.JSON(http.StatusNotImplemented, gin.H{"error": err.Error()})
	case errors.Is(err, service.ErrInvalidGoogleToken), errors.Is(err, service.ErrInvalidSession), errors.Is(err, service.ErrUnauthorized):
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
	case errors.Is(err, service.ErrForbidden):
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
	default:
		h.logger.Error("auth handler error", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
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
