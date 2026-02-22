package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/rashad-admin/url-shortner/backend/internal/models"
	"github.com/rashad-admin/url-shortner/backend/internal/repository"
)

// CertificateAutomation requests TLS certificates and validation records.
type CertificateAutomation interface {
	RequestCertificate(ctx context.Context, domainName string) (certificateARN string, validationName string, validationType string, validationValue string, err error)
}

// DNSAutomation can apply DNS records for custom domains.
type DNSAutomation interface {
	UpsertRecord(ctx context.Context, hostedZoneID, recordName, recordType, recordValue string) error
}

// DomainService manages custom domain lifecycle for tenants.
type DomainService struct {
	repo      repository.DomainRepository
	cert      CertificateAutomation
	dns       DNSAutomation
	now       func() time.Time
	baseCNAME string
}

func NewDomainService(repo repository.DomainRepository, cert CertificateAutomation, dns DNSAutomation, baseCNAME string) *DomainService {
	return &DomainService{
		repo:      repo,
		cert:      cert,
		dns:       dns,
		now:       time.Now,
		baseCNAME: strings.TrimSpace(baseCNAME),
	}
}

func (s *DomainService) RegisterDomain(ctx context.Context, principal *models.Principal, req models.CreateCustomDomainRequest) (*models.CustomDomain, error) {
	domainName := strings.ToLower(strings.TrimSpace(req.DomainName))
	if domainName == "" {
		return nil, fmt.Errorf("domainName is required")
	}

	if existing, err := s.repo.GetDomain(ctx, domainName); err == nil && existing != nil {
		return nil, repository.ErrConflict
	}

	nowUnix := s.now().UTC().Unix()
	token := uuid.NewString()
	item := &models.CustomDomain{
		DomainName:        domainName,
		WorkspaceID:       principal.WorkspaceID,
		OrgID:             principal.OrgID,
		Status:            "pending_verification",
		CreatedAt:         nowUnix,
		IsActive:          false,
		VerificationToken: &token,
	}

	if hostedZone := strings.TrimSpace(req.HostedZoneID); hostedZone != "" {
		item.HostedZoneID = &hostedZone
	}
	if s.baseCNAME != "" {
		target := s.baseCNAME
		item.CloudFrontTarget = &target
	}

	if s.cert != nil {
		certARN, validationName, validationType, validationValue, err := s.cert.RequestCertificate(ctx, domainName)
		if err != nil {
			return nil, fmt.Errorf("request certificate: %w", err)
		}
		item.CertificateARN = &certARN
		item.ValidationName = &validationName
		item.ValidationType = &validationType
		item.ValidationValue = &validationValue
		item.Status = "pending_dns"

		if s.dns != nil && item.HostedZoneID != nil {
			if err := s.dns.UpsertRecord(ctx, *item.HostedZoneID, validationName, validationType, validationValue); err != nil {
				return nil, fmt.Errorf("create certificate validation record: %w", err)
			}
		}
	}

	if err := s.repo.CreateDomain(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *DomainService) VerifyDomain(ctx context.Context, principal *models.Principal, domainName string, req models.VerifyCustomDomainRequest) (*models.CustomDomain, error) {
	domain, err := s.repo.GetDomain(ctx, strings.ToLower(strings.TrimSpace(domainName)))
	if err != nil {
		return nil, err
	}
	if domain.WorkspaceID != principal.WorkspaceID || domain.OrgID != principal.OrgID {
		return nil, ErrForbidden
	}
	if domain.VerificationToken == nil || *domain.VerificationToken != strings.TrimSpace(req.Token) {
		return nil, ErrForbidden
	}

	nowUnix := s.now().UTC().Unix()
	domain.IsActive = true
	domain.Status = "active"
	domain.VerifiedAt = &nowUnix

	if s.dns != nil && domain.HostedZoneID != nil && domain.CloudFrontTarget != nil {
		if err := s.dns.UpsertRecord(ctx, *domain.HostedZoneID, domain.DomainName, "CNAME", *domain.CloudFrontTarget); err != nil {
			return nil, fmt.Errorf("upsert tenant CNAME: %w", err)
		}
	}

	if err := s.repo.UpdateDomain(ctx, domain); err != nil {
		return nil, err
	}
	return domain, nil
}

func (s *DomainService) GetDomainForHost(ctx context.Context, host string) (*models.CustomDomain, error) {
	host = strings.ToLower(strings.TrimSpace(host))
	if host == "" {
		return nil, repository.ErrNotFound
	}
	domain, err := s.repo.GetDomain(ctx, host)
	if err != nil {
		return nil, err
	}
	if !domain.IsActive {
		return nil, ErrForbidden
	}
	return domain, nil
}

func (s *DomainService) ListWorkspaceDomains(ctx context.Context, workspaceID string, limit int32) ([]models.CustomDomain, error) {
	return s.repo.ListDomainsByWorkspace(ctx, workspaceID, limit)
}
