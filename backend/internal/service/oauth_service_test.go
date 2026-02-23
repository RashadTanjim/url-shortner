package service

import (
	"context"
	"testing"
	"time"

	"github.com/rashad-admin/url-shortner/backend/internal/models"
	"github.com/rashad-admin/url-shortner/backend/internal/repository"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type fakeGoogleTokenVerifier struct {
	enabled  bool
	identity *GoogleIdentity
	err      error
}

func (f *fakeGoogleTokenVerifier) Enabled() bool {
	return f.enabled
}

func (f *fakeGoogleTokenVerifier) Verify(_ context.Context, _ string) (*GoogleIdentity, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.identity, nil
}

type fakeUserRepository struct {
	byID            map[string]*models.User
	byProviderSub   map[string]*models.User
}

func newFakeUserRepository() *fakeUserRepository {
	return &fakeUserRepository{
		byID:          map[string]*models.User{},
		byProviderSub: map[string]*models.User{},
	}
}

func (f *fakeUserRepository) GetUserByID(_ context.Context, userID string) (*models.User, error) {
	item, ok := f.byID[userID]
	if !ok {
		return nil, repository.ErrNotFound
	}
	copyItem := *item
	return &copyItem, nil
}

func (f *fakeUserRepository) GetUserByProviderSubject(_ context.Context, provider, subject string) (*models.User, error) {
	item, ok := f.byProviderSub[buildProviderSubject(provider, subject)]
	if !ok {
		return nil, repository.ErrNotFound
	}
	copyItem := *item
	return &copyItem, nil
}

func (f *fakeUserRepository) UpsertUser(_ context.Context, user *models.User) error {
	copyItem := *user
	f.byID[user.UserID] = &copyItem
	f.byProviderSub[user.ProviderSubject] = &copyItem
	return nil
}

type fakeSessionCache struct {
	store map[string]*models.Principal
}

func newFakeSessionCache() *fakeSessionCache {
	return &fakeSessionCache{
		store: map[string]*models.Principal{},
	}
}

func (f *fakeSessionCache) GetCachedPrincipal(_ context.Context, cacheKey string) (*models.Principal, error) {
	item, ok := f.store[cacheKey]
	if !ok {
		return nil, repository.ErrCacheMiss
	}
	copyItem := *item
	return &copyItem, nil
}

func (f *fakeSessionCache) SetCachedPrincipal(_ context.Context, cacheKey string, principal *models.Principal, _ time.Duration) error {
	copyItem := *principal
	f.store[cacheKey] = &copyItem
	return nil
}

func (f *fakeSessionCache) InvalidatePrincipal(_ context.Context, cacheKey string) error {
	delete(f.store, cacheKey)
	return nil
}

func TestOAuthService_SignInCreatesSessionAndUser(t *testing.T) {
	ctx := context.Background()
	userRepo := newFakeUserRepository()
	cache := newFakeSessionCache()
	verifier := &fakeGoogleTokenVerifier{
		enabled: true,
		identity: &GoogleIdentity{
			Subject:       "google-sub-1",
			Email:         "engineer@example.com",
			EmailVerified: true,
			Name:          "Engineer One",
		},
	}

	service := NewOAuthService(userRepo, cache, verifier, OAuthConfig{
		SessionTTL:         4 * time.Hour,
		DefaultOrgID:       "org-1",
		DefaultWorkspaceID: "workspace-1",
		DefaultRole:        models.RoleDeveloper,
	}, zap.NewNop())

	response, err := service.SignInWithGoogle(ctx, models.GoogleSignInRequest{IDToken: "id-token"})
	require.NoError(t, err)
	require.NotEmpty(t, response.AccessToken)
	require.Equal(t, "engineer@example.com", response.User.Email)
	require.Equal(t, "workspace-1", response.User.WorkspaceID)

	principal, err := service.AuthenticateSession(ctx, response.AccessToken)
	require.NoError(t, err)
	require.Equal(t, response.User.UserID, principal.UserID)
	require.Equal(t, "workspace-1", principal.WorkspaceID)

	user, err := service.GetUserByID(ctx, response.User.UserID)
	require.NoError(t, err)
	require.Equal(t, buildProviderSubject("google", "google-sub-1"), user.ProviderSubject)
}

func TestOAuthService_SignInRejectsUnauthorizedHostedDomain(t *testing.T) {
	ctx := context.Background()
	service := NewOAuthService(
		newFakeUserRepository(),
		newFakeSessionCache(),
		&fakeGoogleTokenVerifier{
			enabled: true,
			identity: &GoogleIdentity{
				Subject:       "google-sub-2",
				Email:         "analyst@outside.com",
				EmailVerified: true,
				Name:          "Analyst",
			},
		},
		OAuthConfig{
			AllowedHostedDomain: []string{"example.com"},
		},
		zap.NewNop(),
	)

	_, err := service.SignInWithGoogle(ctx, models.GoogleSignInRequest{IDToken: "id-token"})
	require.ErrorIs(t, err, ErrForbidden)
}

func TestOAuthService_LogoutInvalidatesSession(t *testing.T) {
	ctx := context.Background()
	service := NewOAuthService(
		newFakeUserRepository(),
		newFakeSessionCache(),
		&fakeGoogleTokenVerifier{
			enabled: true,
			identity: &GoogleIdentity{
				Subject:       "google-sub-3",
				Email:         "admin@example.com",
				EmailVerified: true,
			},
		},
		OAuthConfig{
			DefaultOrgID:       "org-1",
			DefaultWorkspaceID: "workspace-1",
			DefaultRole:        models.RoleAdmin,
		},
		zap.NewNop(),
	)

	response, err := service.SignInWithGoogle(ctx, models.GoogleSignInRequest{IDToken: "id-token"})
	require.NoError(t, err)

	require.NoError(t, service.LogoutSession(ctx, response.AccessToken))
	_, err = service.AuthenticateSession(ctx, response.AccessToken)
	require.ErrorIs(t, err, ErrInvalidSession)
}
