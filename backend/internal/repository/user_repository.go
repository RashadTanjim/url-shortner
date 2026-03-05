package repository

import (
	"context"

	"github.com/rashad-admin/url-shortner/backend/internal/models"
)

// UserRepository provides user profile persistence and lookup operations.
type UserRepository interface {
	GetUserByID(ctx context.Context, userID string) (*models.User, error)
	GetUserByProviderSubject(ctx context.Context, provider, subject string) (*models.User, error)
	UpsertUser(ctx context.Context, user *models.User) error
}
