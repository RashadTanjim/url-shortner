package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/rashad-admin/url-shortner/backend/internal/models"
	"github.com/rashad-admin/url-shortner/backend/internal/repository"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type mockURLRepository struct {
	mock.Mock
}

func (m *mockURLRepository) CreateURL(ctx context.Context, item *models.URL) error {
	args := m.Called(ctx, item)
	return args.Error(0)
}

func (m *mockURLRepository) GetURL(ctx context.Context, shortCode string) (*models.URL, error) {
	args := m.Called(ctx, shortCode)
	item := args.Get(0)
	if item == nil {
		return nil, args.Error(1)
	}
	return item.(*models.URL), args.Error(1)
}

func (m *mockURLRepository) GetURLByLookupKey(ctx context.Context, lookupKey string) (*models.URL, error) {
	args := m.Called(ctx, lookupKey)
	item := args.Get(0)
	if item == nil {
		return nil, args.Error(1)
	}
	return item.(*models.URL), args.Error(1)
}

func (m *mockURLRepository) ListURLsByUser(ctx context.Context, userID string, limit int32, lastKey string) ([]models.URL, string, error) {
	args := m.Called(ctx, userID, limit, lastKey)
	items := args.Get(0)
	if items == nil {
		return nil, args.String(1), args.Error(2)
	}
	return items.([]models.URL), args.String(1), args.Error(2)
}

func (m *mockURLRepository) IncrementClickCount(ctx context.Context, shortCode string, delta int64) error {
	args := m.Called(ctx, shortCode, delta)
	return args.Error(0)
}

func (m *mockURLRepository) UpdateURL(ctx context.Context, item *models.URL) error {
	args := m.Called(ctx, item)
	return args.Error(0)
}

func (m *mockURLRepository) MarkURLConsumed(ctx context.Context, shortCode string, consumedAt int64) error {
	args := m.Called(ctx, shortCode, consumedAt)
	return args.Error(0)
}

type mockURLCache struct {
	mock.Mock
}

func (m *mockURLCache) GetCachedURL(ctx context.Context, shortCode string) (*models.URL, error) {
	args := m.Called(ctx, shortCode)
	item := args.Get(0)
	if item == nil {
		return nil, args.Error(1)
	}
	return item.(*models.URL), args.Error(1)
}

func (m *mockURLCache) SetCachedURL(ctx context.Context, item *models.URL, ttl time.Duration) error {
	args := m.Called(ctx, item, ttl)
	return args.Error(0)
}

type mockOneTimeStore struct {
	mock.Mock
}

func (m *mockOneTimeStore) AcquireOneTimeAccess(ctx context.Context, lookupKey string, ttl time.Duration) (bool, error) {
	args := m.Called(ctx, lookupKey, ttl)
	return args.Bool(0), args.Error(1)
}

func testPrincipal() *models.Principal {
	return &models.Principal{UserID: "user-1", OrgID: "org-1", WorkspaceID: "ws-1", Role: models.RoleAdmin, Scopes: []string{"links:write"}}
}

func TestCreateShortURL_CustomAlias(t *testing.T) {
	repo := new(mockURLRepository)
	cache := new(mockURLCache)

	repo.On("GetURL", mock.Anything, "marketing-2025").Return(nil, repository.ErrNotFound).Once()
	repo.On("CreateURL", mock.Anything, mock.MatchedBy(func(item *models.URL) bool {
		return item.ShortCode == "marketing-2025" && item.UserID == "user-1" && item.OrgID == "org-1" && item.WorkspaceID == "ws-1"
	})).Return(nil).Once()
	cache.On("SetCachedURL", mock.Anything, mock.AnythingOfType("*models.URL"), mock.Anything).Return(nil).Once()

	svc := NewURLService(repo, "https://sho.rt", "sho.rt", zap.NewNop(), cache, nil, nil, nil, nil)
	item, err := svc.CreateShortURL(context.Background(), models.ShortenURLRequest{
		OriginalURL: "https://example.com/products/alpha",
		CustomAlias: "marketing-2025",
	}, testPrincipal())

	require.NoError(t, err)
	require.Equal(t, "marketing-2025", item.ShortCode)
	require.Equal(t, "https://example.com/products/alpha", item.OriginalURL)
	repo.AssertExpectations(t)
	cache.AssertExpectations(t)
}

func TestCreateShortURL_CustomAliasConflict(t *testing.T) {
	repo := new(mockURLRepository)
	repo.On("GetURL", mock.Anything, "taken").Return(&models.URL{ShortCode: "taken"}, nil).Once()

	svc := NewURLService(repo, "https://sho.rt", "sho.rt", zap.NewNop(), nil, nil, nil, nil, nil)
	_, err := svc.CreateShortURL(context.Background(), models.ShortenURLRequest{
		OriginalURL: "https://example.com",
		CustomAlias: "taken",
	}, testPrincipal())

	require.Error(t, err)
	require.True(t, errors.Is(err, repository.ErrConflict))
	repo.AssertExpectations(t)
}

func TestResolveShortURL_CacheHit(t *testing.T) {
	repo := new(mockURLRepository)
	cache := new(mockURLCache)

	cached := &models.URL{
		ShortCode:    "abc123",
		LookupKey:    "sho.rt/abc123",
		OriginalURL:  "https://example.com",
		IsActive:     true,
		RedirectType: 301,
	}
	cache.On("GetCachedURL", mock.Anything, "abc123").Return(cached, nil).Once()

	svc := NewURLService(repo, "https://sho.rt", "sho.rt", zap.NewNop(), cache, nil, nil, nil, nil)
	resolved, err := svc.ResolveShortURL(context.Background(), "abc123", "sho.rt", "")

	require.NoError(t, err)
	require.Equal(t, "https://example.com", resolved.OriginalURL)
	repo.AssertNotCalled(t, "GetURL", mock.Anything, "abc123")
	cache.AssertExpectations(t)
}

func TestResolveShortURL_Expired(t *testing.T) {
	repo := new(mockURLRepository)
	cache := new(mockURLCache)

	cache.On("GetCachedURL", mock.Anything, "exp123").Return(nil, repository.ErrCacheMiss).Once()
	repo.On("GetURLByLookupKey", mock.Anything, "sho.rt/exp123").Return(nil, repository.ErrNotFound).Once()

	expiredAt := time.Now().Add(-10 * time.Minute).Unix()
	repo.On("GetURL", mock.Anything, "exp123").Return(&models.URL{
		ShortCode:   "exp123",
		OriginalURL: "https://expired.example.com",
		IsActive:    true,
		ExpiresAt:   &expiredAt,
	}, nil).Once()

	svc := NewURLService(repo, "https://sho.rt", "sho.rt", zap.NewNop(), cache, nil, nil, nil, nil)
	_, err := svc.ResolveShortURL(context.Background(), "exp123", "sho.rt", "")

	require.Error(t, err)
	require.True(t, errors.Is(err, ErrURLExpired))
	repo.AssertExpectations(t)
	cache.AssertExpectations(t)
}

func TestResolveShortURL_PasswordRequired(t *testing.T) {
	repo := new(mockURLRepository)
	cache := new(mockURLCache)

	cache.On("GetCachedURL", mock.Anything, "pass123").Return(nil, repository.ErrCacheMiss).Once()
	repo.On("GetURLByLookupKey", mock.Anything, "sho.rt/pass123").Return(nil, repository.ErrNotFound).Once()
	passwordHash := hashLinkPassword("secret")
	repo.On("GetURL", mock.Anything, "pass123").Return(&models.URL{
		ShortCode:    "pass123",
		LookupKey:    "sho.rt/pass123",
		OriginalURL:  "https://private.example.com",
		IsActive:     true,
		RedirectType: 302,
		PasswordHash: &passwordHash,
	}, nil).Once()

	svc := NewURLService(repo, "https://sho.rt", "sho.rt", zap.NewNop(), cache, nil, nil, nil, nil)
	_, err := svc.ResolveShortURL(context.Background(), "pass123", "sho.rt", "")

	require.ErrorIs(t, err, ErrURLPasswordRequired)
	repo.AssertExpectations(t)
	cache.AssertExpectations(t)
}

func TestResolveShortURL_OneTimeAlreadyUsed(t *testing.T) {
	repo := new(mockURLRepository)
	cache := new(mockURLCache)
	oneTime := new(mockOneTimeStore)

	cache.On("GetCachedURL", mock.Anything, "one123").Return(nil, repository.ErrCacheMiss).Once()
	repo.On("GetURLByLookupKey", mock.Anything, "sho.rt/one123").Return(nil, repository.ErrNotFound).Once()
	repo.On("GetURL", mock.Anything, "one123").Return(&models.URL{
		ShortCode:    "one123",
		LookupKey:    "sho.rt/one123",
		OriginalURL:  "https://example.com/one-time",
		IsActive:     true,
		RedirectType: 302,
		OneTime:      true,
	}, nil).Once()
	oneTime.On("AcquireOneTimeAccess", mock.Anything, "sho.rt/one123", mock.Anything).Return(false, nil).Once()

	svc := NewURLService(repo, "https://sho.rt", "sho.rt", zap.NewNop(), cache, oneTime, nil, nil, nil)
	_, err := svc.ResolveShortURL(context.Background(), "one123", "sho.rt", "")

	require.ErrorIs(t, err, ErrURLConsumed)
	repo.AssertExpectations(t)
	cache.AssertExpectations(t)
	oneTime.AssertExpectations(t)
}
