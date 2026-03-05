package repository

import (
	"context"

	"github.com/rashad-admin/url-shortner/backend/internal/models"
)

// BlockedDomainRepository stores denylisted domains.
type BlockedDomainRepository interface {
	AddBlockedDomain(ctx context.Context, domain *models.BlockedDomain) error
	GetBlockedDomain(ctx context.Context, domainName string) (*models.BlockedDomain, error)
	ListBlockedDomains(ctx context.Context, limit int32) ([]models.BlockedDomain, error)
}
