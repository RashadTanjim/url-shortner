package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/rashad-admin/url-shortner/backend/internal/models"
	"github.com/rashad-admin/url-shortner/backend/internal/repository"
	"github.com/rashad-admin/url-shortner/backend/internal/service"
	"go.uber.org/zap"
)

type benchmarkURLRepo struct {
	url *models.URL
}

func (b *benchmarkURLRepo) CreateURL(ctx context.Context, item *models.URL) error { return nil }
func (b *benchmarkURLRepo) GetURL(ctx context.Context, shortCode string) (*models.URL, error) {
	return b.url, nil
}
func (b *benchmarkURLRepo) GetURLByLookupKey(ctx context.Context, lookupKey string) (*models.URL, error) {
	return nil, repository.ErrNotFound
}
func (b *benchmarkURLRepo) ListURLsByUser(ctx context.Context, userID string, limit int32, lastKey string) ([]models.URL, string, error) {
	return nil, "", nil
}
func (b *benchmarkURLRepo) IncrementClickCount(ctx context.Context, shortCode string, delta int64) error {
	return nil
}
func (b *benchmarkURLRepo) UpdateURL(ctx context.Context, item *models.URL) error { return nil }
func (b *benchmarkURLRepo) MarkURLConsumed(ctx context.Context, shortCode string, consumedAt int64) error {
	return nil
}

func BenchmarkRedirectHandler(b *testing.B) {
	gin.SetMode(gin.ReleaseMode)

	repo := &benchmarkURLRepo{url: &models.URL{
		ShortCode:    "bench01",
		LookupKey:    "sho.rt/bench01",
		OriginalURL:  "https://example.com/bench",
		IsActive:     true,
		RedirectType: http.StatusMovedPermanently,
	}}

	urlService := service.NewURLService(repo, "https://sho.rt", "sho.rt", zap.NewNop(), nil, nil, nil, nil, nil)
	h := NewURLHandler(urlService, nil, nil, nil, nil, nil, nil, zap.NewNop(), nil)

	router := gin.New()
	router.GET("/:shortCode", h.Redirect)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		request := httptest.NewRequest(http.MethodGet, "/bench01", nil)
		request.Host = "sho.rt"
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		if response.Code != http.StatusMovedPermanently {
			b.Fatalf("expected %d, got %d", http.StatusMovedPermanently, response.Code)
		}
	}
}
