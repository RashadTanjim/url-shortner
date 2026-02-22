package repository

import (
	"context"

	"github.com/rashad-admin/url-shortner/backend/internal/models"
)

// APIKeyRepository persists enterprise API keys.
type APIKeyRepository interface {
	CreateAPIKey(ctx context.Context, item *models.APIKey) error
	GetAPIKeyByID(ctx context.Context, apiKeyID string) (*models.APIKey, error)
	ListAPIKeysByWorkspace(ctx context.Context, workspaceID string, limit int32) ([]models.APIKey, error)
	UpdateAPIKey(ctx context.Context, item *models.APIKey) error
	DeactivateAPIKey(ctx context.Context, apiKeyID string) error
}
