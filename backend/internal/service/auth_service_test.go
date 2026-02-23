package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/rashad-admin/url-shortner/backend/internal/models"
	"github.com/rashad-admin/url-shortner/backend/internal/repository"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type fakeAPIKeyRepository struct {
	items         map[string]*models.APIKey
	getCount      int
	deactivateErr error
}

func newFakeAPIKeyRepository() *fakeAPIKeyRepository {
	return &fakeAPIKeyRepository{items: map[string]*models.APIKey{}}
}

func (f *fakeAPIKeyRepository) CreateAPIKey(_ context.Context, item *models.APIKey) error {
	if _, exists := f.items[item.APIKeyID]; exists {
		return repository.ErrConflict
	}
	copyItem := *item
	f.items[item.APIKeyID] = &copyItem
	return nil
}

func (f *fakeAPIKeyRepository) GetAPIKeyByID(_ context.Context, apiKeyID string) (*models.APIKey, error) {
	f.getCount++
	item, ok := f.items[apiKeyID]
	if !ok {
		return nil, repository.ErrNotFound
	}
	copyItem := *item
	return &copyItem, nil
}

func (f *fakeAPIKeyRepository) ListAPIKeysByWorkspace(_ context.Context, workspaceID string, _ int32) ([]models.APIKey, error) {
	items := make([]models.APIKey, 0)
	for _, item := range f.items {
		if item.WorkspaceID == workspaceID {
			copyItem := *item
			items = append(items, copyItem)
		}
	}
	return items, nil
}

func (f *fakeAPIKeyRepository) UpdateAPIKey(_ context.Context, item *models.APIKey) error {
	copyItem := *item
	f.items[item.APIKeyID] = &copyItem
	return nil
}

func (f *fakeAPIKeyRepository) DeactivateAPIKey(_ context.Context, apiKeyID string) error {
	if f.deactivateErr != nil {
		return f.deactivateErr
	}
	item, ok := f.items[apiKeyID]
	if !ok {
		return repository.ErrNotFound
	}
	item.IsActive = false
	return nil
}

type fakeAuthCache struct {
	principals      map[string]*models.Principal
	indexByAPIKeyID map[string][]string
	setCalls        int
}

func newFakeAuthCache() *fakeAuthCache {
	return &fakeAuthCache{
		principals:      map[string]*models.Principal{},
		indexByAPIKeyID: map[string][]string{},
	}
}

func (f *fakeAuthCache) GetCachedPrincipal(_ context.Context, cacheKey string) (*models.Principal, error) {
	item, ok := f.principals[cacheKey]
	if !ok {
		return nil, repository.ErrCacheMiss
	}
	copyItem := *item
	return &copyItem, nil
}

func (f *fakeAuthCache) SetCachedPrincipal(_ context.Context, cacheKey string, principal *models.Principal, _ time.Duration) error {
	copyItem := *principal
	f.principals[cacheKey] = &copyItem
	f.setCalls++
	return nil
}

func (f *fakeAuthCache) LinkPrincipalCacheKey(_ context.Context, apiKeyID, cacheKey string, _ time.Duration) error {
	f.indexByAPIKeyID[apiKeyID] = append(f.indexByAPIKeyID[apiKeyID], cacheKey)
	return nil
}

func (f *fakeAuthCache) InvalidatePrincipalsByAPIKeyID(_ context.Context, apiKeyID string) error {
	keys := f.indexByAPIKeyID[apiKeyID]
	for _, key := range keys {
		delete(f.principals, key)
	}
	delete(f.indexByAPIKeyID, apiKeyID)
	return nil
}

func TestAuthService_AuthenticateCachesAndIndexesPrincipal(t *testing.T) {
	ctx := context.Background()
	repo := newFakeAPIKeyRepository()
	cache := newFakeAuthCache()

	secret := "secret-value"
	salt := "salt-value"
	item := &models.APIKey{
		APIKeyID:    "api-key-1",
		UserID:      "user-1",
		OrgID:       "org-1",
		WorkspaceID: "workspace-1",
		Role:        models.RoleDeveloper.String(),
		Scopes:      []string{"links:read"},
		SecretSalt:  salt,
		SecretHash:  hashSecret(secret, salt, "pepper"),
		IsActive:    true,
	}
	repo.items[item.APIKeyID] = item

	service := NewAuthService(repo, cache, nil, "pepper", zap.NewNop())
	presented := formatPresentedAPIKey(item.APIKeyID, secret)
	cacheKey := cacheDigest(presented)

	principal, err := service.Authenticate(ctx, presented)
	require.NoError(t, err)
	require.Equal(t, item.APIKeyID, principal.APIKeyID)
	require.Equal(t, 1, cache.setCalls)
	require.Equal(t, 1, repo.getCount)
	require.Contains(t, cache.indexByAPIKeyID[item.APIKeyID], cacheKey)

	_, err = service.Authenticate(ctx, presented)
	require.NoError(t, err)
	require.Equal(t, 1, repo.getCount)
}

func TestAuthService_RotateAPIKeyInvalidatesPrincipalCache(t *testing.T) {
	ctx := context.Background()
	repo := newFakeAPIKeyRepository()
	cache := newFakeAuthCache()

	oldSecret := "old-secret"
	oldSalt := "old-salt"
	existing := &models.APIKey{
		APIKeyID:    "api-key-old",
		UserID:      "user-1",
		OrgID:       "org-1",
		WorkspaceID: "workspace-1",
		Role:        models.RoleDeveloper.String(),
		Scopes:      []string{"links:read"},
		SecretSalt:  oldSalt,
		SecretHash:  hashSecret(oldSecret, oldSalt, "pepper"),
		IsActive:    true,
	}
	repo.items[existing.APIKeyID] = existing

	oldPresented := formatPresentedAPIKey(existing.APIKeyID, oldSecret)
	oldCacheKey := cacheDigest(oldPresented)
	require.NoError(t, cache.SetCachedPrincipal(ctx, oldCacheKey, &models.Principal{APIKeyID: existing.APIKeyID}, time.Minute))
	require.NoError(t, cache.LinkPrincipalCacheKey(ctx, existing.APIKeyID, oldCacheKey, time.Minute))

	service := NewAuthService(repo, cache, nil, "pepper", zap.NewNop())
	resp, err := service.RotateAPIKey(ctx, existing.APIKeyID, models.APIKeyRotateRequest{})
	require.NoError(t, err)
	require.NotEmpty(t, resp.PlaintextKey)
	require.NotEqual(t, existing.APIKeyID, resp.APIKeyID)

	storedOld, ok := repo.items[existing.APIKeyID]
	require.True(t, ok)
	require.False(t, storedOld.IsActive)
	_, err = cache.GetCachedPrincipal(ctx, oldCacheKey)
	require.ErrorIs(t, err, repository.ErrCacheMiss)
}

func TestAuthService_DeactivateAPIKeyInvalidatesPrincipalCache(t *testing.T) {
	ctx := context.Background()
	repo := newFakeAPIKeyRepository()
	cache := newFakeAuthCache()

	item := &models.APIKey{
		APIKeyID:    "api-key-1",
		UserID:      "user-1",
		OrgID:       "org-1",
		WorkspaceID: "workspace-1",
		Role:        models.RoleDeveloper.String(),
		Scopes:      []string{"links:read"},
		IsActive:    true,
	}
	repo.items[item.APIKeyID] = item

	cacheKey := "cache-key-1"
	require.NoError(t, cache.SetCachedPrincipal(ctx, cacheKey, &models.Principal{APIKeyID: item.APIKeyID}, time.Minute))
	require.NoError(t, cache.LinkPrincipalCacheKey(ctx, item.APIKeyID, cacheKey, time.Minute))

	service := NewAuthService(repo, cache, nil, "pepper", zap.NewNop())
	require.NoError(t, service.DeactivateAPIKey(ctx, item.APIKeyID))

	require.False(t, repo.items[item.APIKeyID].IsActive)
	_, err := cache.GetCachedPrincipal(ctx, cacheKey)
	require.ErrorIs(t, err, repository.ErrCacheMiss)
}

func TestAuthService_DeactivateAPIKeyReturnsRepositoryError(t *testing.T) {
	ctx := context.Background()
	repo := newFakeAPIKeyRepository()
	cache := newFakeAuthCache()
	repo.deactivateErr = errors.New("boom")

	service := NewAuthService(repo, cache, nil, "pepper", zap.NewNop())
	err := service.DeactivateAPIKey(ctx, "api-key-1")
	require.ErrorContains(t, err, "boom")
}
