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

func TestCreateShortURL_CustomAlias(t *testing.T) {
	repo := new(mockURLRepository)
	cache := new(mockURLCache)

	repo.On("GetURL", mock.Anything, "marketing-2025").Return(nil, repository.ErrNotFound).Once()
	repo.On("CreateURL", mock.Anything, mock.MatchedBy(func(item *models.URL) bool {
		return item.ShortCode == "marketing-2025" && item.UserID == "user-1" && item.RedirectType == 301
	})).Return(nil).Once()
	cache.On("SetCachedURL", mock.Anything, mock.AnythingOfType("*models.URL"), mock.Anything).Return(nil).Once()

	svc := NewURLService(repo, "https://sho.rt", zap.NewNop(), cache, nil)
	item, err := svc.CreateShortURL(context.Background(), models.ShortenURLRequest{
		OriginalURL: "https://example.com/products/alpha",
		CustomAlias: "marketing-2025",
	}, "user-1")

	require.NoError(t, err)
	require.Equal(t, "marketing-2025", item.ShortCode)
	require.Equal(t, "https://example.com/products/alpha", item.OriginalURL)
	repo.AssertExpectations(t)
	cache.AssertExpectations(t)
}

func TestCreateShortURL_CustomAliasConflict(t *testing.T) {
	repo := new(mockURLRepository)
	repo.On("GetURL", mock.Anything, "taken").Return(&models.URL{ShortCode: "taken"}, nil).Once()

	svc := NewURLService(repo, "https://sho.rt", zap.NewNop(), nil, nil)
	_, err := svc.CreateShortURL(context.Background(), models.ShortenURLRequest{
		OriginalURL: "https://example.com",
		CustomAlias: "taken",
	}, "user-1")

	require.Error(t, err)
	require.True(t, errors.Is(err, repository.ErrConflict))
	repo.AssertExpectations(t)
}

func TestResolveShortURL_CacheHit(t *testing.T) {
	repo := new(mockURLRepository)
	cache := new(mockURLCache)

	cached := &models.URL{
		ShortCode:    "abc123",
		OriginalURL:  "https://example.com",
		IsActive:     true,
		RedirectType: 301,
	}
	cache.On("GetCachedURL", mock.Anything, "abc123").Return(cached, nil).Once()

	svc := NewURLService(repo, "https://sho.rt", zap.NewNop(), cache, nil)
	resolved, err := svc.ResolveShortURL(context.Background(), "abc123")

	require.NoError(t, err)
	require.Equal(t, "https://example.com", resolved.OriginalURL)
	repo.AssertNotCalled(t, "GetURL", mock.Anything, "abc123")
	cache.AssertExpectations(t)
}

func TestResolveShortURL_Expired(t *testing.T) {
	repo := new(mockURLRepository)
	cache := new(mockURLCache)

	cache.On("GetCachedURL", mock.Anything, "exp123").Return(nil, repository.ErrCacheMiss).Once()

	expiredAt := time.Now().Add(-10 * time.Minute).Unix()
	repo.On("GetURL", mock.Anything, "exp123").Return(&models.URL{
		ShortCode:   "exp123",
		OriginalURL: "https://expired.example.com",
		IsActive:    true,
		ExpiresAt:   &expiredAt,
	}, nil).Once()

	svc := NewURLService(repo, "https://sho.rt", zap.NewNop(), cache, nil)
	_, err := svc.ResolveShortURL(context.Background(), "exp123")

	require.Error(t, err)
	require.True(t, errors.Is(err, ErrURLExpired))
	repo.AssertExpectations(t)
	cache.AssertExpectations(t)
}
