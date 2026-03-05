package repository

import (
	"context"

	"github.com/rashad-admin/url-shortner/backend/internal/models"
)

// DomainRepository stores custom domain ownership/provisioning.
type DomainRepository interface {
	CreateDomain(ctx context.Context, domain *models.CustomDomain) error
	GetDomain(ctx context.Context, domainName string) (*models.CustomDomain, error)
	ListDomainsByWorkspace(ctx context.Context, workspaceID string, limit int32) ([]models.CustomDomain, error)
	UpdateDomain(ctx context.Context, domain *models.CustomDomain) error
}
