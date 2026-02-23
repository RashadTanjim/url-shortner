package repository

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/rashad-admin/url-shortner/backend/internal/models"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func setupRedisCache(t *testing.T) (*RedisCacheRepository, func()) {
	t.Helper()

	mini, err := miniredis.Run()
	require.NoError(t, err)

	client := redis.NewClient(&redis.Options{Addr: mini.Addr()})
	repo := NewRedisCacheRepository(client, zap.NewNop())

	cleanup := func() {
		_ = client.Close()
		mini.Close()
	}

	return repo, cleanup
}

func TestRedisCache_SetAndGetURL(t *testing.T) {
	repo, cleanup := setupRedisCache(t)
	defer cleanup()

	ctx := context.Background()
	item := &models.URL{
		ShortCode:    "abc123",
		OriginalURL:  "https://example.com",
		CreatedAt:    time.Now().Unix(),
		UserID:       "user-1",
		IsActive:     true,
		RedirectType: 301,
	}

	require.NoError(t, repo.SetCachedURL(ctx, item, time.Minute))
	resolved, err := repo.GetCachedURL(ctx, "abc123")
	require.NoError(t, err)
	require.Equal(t, item.OriginalURL, resolved.OriginalURL)
}

func TestRedisCache_RateLimitSlidingWindow(t *testing.T) {
	repo, cleanup := setupRedisCache(t)
	defer cleanup()

	ctx := context.Background()
	limit := 3
	window := time.Minute

	for i := 0; i < limit; i++ {
		allowed, _, err := repo.CheckRateLimit(ctx, "203.0.113.1", limit, window)
		require.NoError(t, err)
		require.True(t, allowed)
	}

	allowed, remaining, err := repo.CheckRateLimit(ctx, "203.0.113.1", limit, window)
	require.NoError(t, err)
	require.False(t, allowed)
	require.Equal(t, int64(0), remaining)
}

func TestRedisCache_WarmAndGetAPIKey(t *testing.T) {
	repo, cleanup := setupRedisCache(t)
	defer cleanup()

	ctx := context.Background()
	require.NoError(t, repo.WarmAPIKeys(ctx, map[string]string{"k-1": "user-1"}))

	userID, err := repo.GetAPIKeyUser(ctx, "k-1")
	require.NoError(t, err)
	require.Equal(t, "user-1", userID)
}

func TestRedisCache_LinkAndInvalidatePrincipalsByAPIKeyID(t *testing.T) {
	repo, cleanup := setupRedisCache(t)
	defer cleanup()

	ctx := context.Background()
	principal := &models.Principal{
		APIKeyID:    "api-1",
		UserID:      "user-1",
		OrgID:       "org-1",
		WorkspaceID: "workspace-1",
		Role:        models.RoleDeveloper,
		Scopes:      []string{"links:read"},
	}

	require.NoError(t, repo.SetCachedPrincipal(ctx, "digest-1", principal, time.Minute))
	require.NoError(t, repo.LinkPrincipalCacheKey(ctx, "api-1", "digest-1", time.Minute))

	_, err := repo.GetCachedPrincipal(ctx, "digest-1")
	require.NoError(t, err)

	require.NoError(t, repo.InvalidatePrincipalsByAPIKeyID(ctx, "api-1"))
	_, err = repo.GetCachedPrincipal(ctx, "digest-1")
	require.ErrorIs(t, err, ErrCacheMiss)
}
