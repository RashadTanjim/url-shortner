package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/rashad-admin/url-shortner/backend/internal/models"
	"github.com/rashad-admin/url-shortner/backend/internal/service"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type fakeAuthenticator struct {
	principal *models.Principal
	err       error
}

func (f *fakeAuthenticator) Authenticate(ctx context.Context, presented string) (*models.Principal, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.principal, nil
}

type fakeSessionAuthenticator struct {
	principal *models.Principal
	err       error
}

func (f *fakeSessionAuthenticator) AuthenticateSession(ctx context.Context, presented string) (*models.Principal, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.principal, nil
}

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
	auth := NewAPIKeyAuth(&fakeAuthenticator{}, zap.NewNop())
	r := setupAPIKeyRouter(auth)

	req := httptest.NewRequest(http.MethodGet, "/private", nil)
	resp := httptest.NewRecorder()
	r.ServeHTTP(resp, req)

	require.Equal(t, http.StatusUnauthorized, resp.Code)
}

func TestAPIKeyAuthInvalid(t *testing.T) {
	auth := NewAPIKeyAuth(&fakeAuthenticator{err: service.ErrInvalidAPIKey}, zap.NewNop())
	r := setupAPIKeyRouter(auth)

	req := httptest.NewRequest(http.MethodGet, "/private", nil)
	req.Header.Set("X-API-Key", "invalid")
	resp := httptest.NewRecorder()
	r.ServeHTTP(resp, req)

	require.Equal(t, http.StatusUnauthorized, resp.Code)
}

func TestAPIKeyAuthUnexpectedError(t *testing.T) {
	auth := NewAPIKeyAuth(&fakeAuthenticator{err: errors.New("boom")}, zap.NewNop())
	r := setupAPIKeyRouter(auth)

	req := httptest.NewRequest(http.MethodGet, "/private", nil)
	req.Header.Set("X-API-Key", "invalid")
	resp := httptest.NewRecorder()
	r.ServeHTTP(resp, req)

	require.Equal(t, http.StatusUnauthorized, resp.Code)
}

func TestAPIKeyAuthValid(t *testing.T) {
	auth := NewAPIKeyAuth(&fakeAuthenticator{principal: &models.Principal{UserID: "user-1", OrgID: "org-1", WorkspaceID: "ws-1", Role: models.RoleAdmin}}, zap.NewNop())
	r := setupAPIKeyRouter(auth)

	req := httptest.NewRequest(http.MethodGet, "/private", nil)
	req.Header.Set("X-API-Key", "valid")
	resp := httptest.NewRecorder()
	r.ServeHTTP(resp, req)

	require.Equal(t, http.StatusOK, resp.Code)
	require.Contains(t, resp.Body.String(), "user-1")
}

func TestEnterpriseAuthValidSessionBearer(t *testing.T) {
	auth := NewEnterpriseAuth(
		&fakeAuthenticator{},
		&fakeSessionAuthenticator{principal: &models.Principal{UserID: "user-sso", OrgID: "org-1", WorkspaceID: "ws-1", Role: models.RoleDeveloper}},
		zap.NewNop(),
	)
	r := setupAPIKeyRouter(auth)

	req := httptest.NewRequest(http.MethodGet, "/private", nil)
	req.Header.Set("Authorization", "Bearer sess_token_abc")
	resp := httptest.NewRecorder()
	r.ServeHTTP(resp, req)

	require.Equal(t, http.StatusOK, resp.Code)
	require.Contains(t, resp.Body.String(), "user-sso")
}

func TestEnterpriseAuthInvalidSessionWithoutAPIKey(t *testing.T) {
	auth := NewEnterpriseAuth(
		&fakeAuthenticator{},
		&fakeSessionAuthenticator{err: service.ErrInvalidSession},
		zap.NewNop(),
	)
	r := setupAPIKeyRouter(auth)

	req := httptest.NewRequest(http.MethodGet, "/private", nil)
	req.Header.Set("Authorization", "Bearer sess_token_abc")
	resp := httptest.NewRecorder()
	r.ServeHTTP(resp, req)

	require.Equal(t, http.StatusUnauthorized, resp.Code)
}
