package repository

import (
	"context"

	"github.com/rashad-admin/url-shortner/backend/internal/models"
)

// URLRepository abstracts URL persistence.
type URLRepository interface {
	CreateURL(ctx context.Context, item *models.URL) error
	GetURL(ctx context.Context, shortCode string) (*models.URL, error)
	GetURLByLookupKey(ctx context.Context, lookupKey string) (*models.URL, error)
	ListURLsByUser(ctx context.Context, userID string, limit int32, lastKey string) ([]models.URL, string, error)
	IncrementClickCount(ctx context.Context, shortCode string, delta int64) error
	UpdateURL(ctx context.Context, item *models.URL) error
	MarkURLConsumed(ctx context.Context, shortCode string, consumedAt int64) error
}
