package repository

import (
	"context"

	"github.com/rashad-admin/url-shortner/backend/internal/models"
)

// ClickEventRepository persists click events.
type ClickEventRepository interface {
	CreateClickEvent(ctx context.Context, event *models.ClickEvent) error
	ListClickEvents(ctx context.Context, shortCode string, fromMillis, toMillis int64, limit int32) ([]models.ClickEvent, error)
}
