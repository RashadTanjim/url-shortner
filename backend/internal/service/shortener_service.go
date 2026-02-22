package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"
	"time"

	appmetrics "github.com/rashad-admin/url-shortner/backend/internal/metrics"
	"github.com/rashad-admin/url-shortner/backend/internal/models"
	"github.com/rashad-admin/url-shortner/backend/internal/repository"
	"github.com/rashad-admin/url-shortner/backend/pkg/shortcode"
	"go.uber.org/zap"
)

// URLCache provides cache operations used by URLService.
type URLCache interface {
	GetCachedURL(ctx context.Context, shortCode string) (*models.URL, error)
	SetCachedURL(ctx context.Context, item *models.URL, ttl time.Duration) error
}

// DomainLookupService resolves and validates registered custom domains.
type DomainLookupService interface {
	GetDomainForHost(ctx context.Context, host string) (*models.CustomDomain, error)
}

// OneTimeAccessStore provides idempotent one-time link access semantics.
type OneTimeAccessStore interface {
	AcquireOneTimeAccess(ctx context.Context, lookupKey string, ttl time.Duration) (bool, error)
}

// URLService handles URL lifecycle and resolution.
type URLService struct {
	urlRepo         repository.URLRepository
	cache           URLCache
	oneTimeStore    OneTimeAccessStore
	domainLookup    DomainLookupService
	abuse           *AbuseService
	metrics         *appmetrics.Metrics
	baseURL         string
	primaryDomain   string
	logger          *zap.Logger
	now             func() time.Time
	codeSize        int
	onetimeCacheTTL time.Duration
}

func NewURLService(
	urlRepo repository.URLRepository,
	baseURL string,
	primaryDomain string,
	logger *zap.Logger,
	cache URLCache,
	oneTimeStore OneTimeAccessStore,
	domainLookup DomainLookupService,
	metrics *appmetrics.Metrics,
	abuse *AbuseService,
) *URLService {
	return &URLService{
		urlRepo:         urlRepo,
		cache:           cache,
		oneTimeStore:    oneTimeStore,
		domainLookup:    domainLookup,
		abuse:           abuse,
		metrics:         metrics,
		baseURL:         strings.TrimRight(baseURL, "/"),
		primaryDomain:   normalizeHost(primaryDomain),
		logger:          logger,
		now:             time.Now,
		codeSize:        7,
		onetimeCacheTTL: 365 * 24 * time.Hour,
	}
}

func (s *URLService) CreateShortURL(ctx context.Context, req models.ShortenURLRequest, principal *models.Principal) (*models.URL, error) {
	if principal == nil {
		return nil, ErrUnauthorized
	}

	createdAt := s.now().UTC().Unix()
	expiresAt := req.ExpiresAt
	if req.TTLSeconds > 0 {
		ttlExpiry := createdAt + req.TTLSeconds
		expiresAt = &ttlExpiry
	}

	redirectType := req.RedirectType
	if redirectType == 0 {
		redirectType = 301
	}
	if redirectType != 301 && redirectType != 302 {
		return nil, fmt.Errorf("redirectType must be 301 or 302")
	}

	shortCode := strings.TrimSpace(req.CustomAlias)
	if shortCode != "" {
		if err := s.ensureAliasAvailable(ctx, shortCode); err != nil {
			return nil, err
		}
	} else {
		generated, err := s.nextAvailableCode(ctx)
		if err != nil {
			return nil, err
		}
		shortCode = generated
	}

	domain, err := s.resolveCreationDomain(ctx, principal, req.CustomDomain)
	if err != nil {
		return nil, err
	}
	lookupKey := buildLookupKey(domain, shortCode)

	riskScore := 0
	riskAssessment := "allow"
	if s.abuse != nil {
		assessment, err := s.abuse.AssessDestination(ctx, req.OriginalURL)
		if err != nil {
			return nil, err
		}
		riskScore = assessment.RiskScore
		riskAssessment = strings.Join(assessment.Reasons, ";")
		if !assessment.Allowed {
			return nil, ErrUnsafeURL
		}
	}

	item := &models.URL{
		ShortCode:      shortCode,
		LookupKey:      lookupKey,
		Domain:         stringPtrOrNil(domain),
		OriginalURL:    req.OriginalURL,
		CreatedAt:      createdAt,
		ExpiresAt:      expiresAt,
		UserID:         principal.UserID,
		OrgID:          principal.OrgID,
		WorkspaceID:    principal.WorkspaceID,
		ClickCount:     0,
		IsActive:       true,
		RedirectType:   redirectType,
		OneTime:        req.OneTime,
		RiskScore:      riskScore,
		RiskAssessment: riskAssessment,
	}
	if req.Password != nil && strings.TrimSpace(*req.Password) != "" {
		hash := hashLinkPassword(*req.Password)
		item.PasswordHash = &hash
	}

	if err := s.urlRepo.CreateURL(ctx, item); err != nil {
		if errors.Is(err, repository.ErrConflict) && req.CustomAlias == "" {
			return s.CreateShortURL(ctx, req, principal)
		}
		return nil, err
	}

	s.writeCache(ctx, item)
	if s.metrics != nil {
		s.metrics.RecordURLCreated()
	}
	return item, nil
}

func (s *URLService) BulkCreate(ctx context.Context, req models.BulkShortenRequest, principal *models.Principal) ([]models.BulkShortenItem, error) {
	items := make([]models.BulkShortenItem, 0, len(req.URLs))
	for _, input := range req.URLs {
		created, err := s.CreateShortURL(ctx, input, principal)
		if err != nil {
			items = append(items, models.BulkShortenItem{Error: err.Error()})
			continue
		}
		items = append(items, models.BulkShortenItem{
			ShortenURLResponse: s.toResponse(created),
		})
	}
	return items, nil
}

func (s *URLService) ResolveShortURL(ctx context.Context, shortCode, host, password string) (*models.URL, error) {
	if s.cache != nil {
		cached, err := s.cache.GetCachedURL(ctx, shortCode)
		if err == nil {
			if s.metrics != nil {
				s.metrics.RecordCacheHit()
			}
			if err := s.validateURL(cached); err == nil {
				if err := s.validatePassword(cached, password); err == nil {
					if err := s.consumeIfOneTime(ctx, cached); err == nil {
						return cached, nil
					}
				}
			}
		} else if s.metrics != nil {
			s.metrics.RecordCacheMiss()
		}
	}

	item, err := s.resolveByLookup(ctx, shortCode, host)
	if err != nil {
		return nil, err
	}

	if err := s.validateURL(item); err != nil {
		return nil, err
	}
	if err := s.validatePassword(item, password); err != nil {
		return nil, err
	}
	if err := s.consumeIfOneTime(ctx, item); err != nil {
		return nil, err
	}

	s.writeCache(ctx, item)
	return item, nil
}

func (s *URLService) ListByUser(ctx context.Context, userID string, limit int32, lastKey string) ([]models.URL, string, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	return s.urlRepo.ListURLsByUser(ctx, userID, limit, lastKey)
}

func (s *URLService) UpdateURL(ctx context.Context, shortCode string, req models.UpdateURLRequest, principal *models.Principal) (*models.URL, error) {
	if principal == nil {
		return nil, ErrUnauthorized
	}
	item, err := s.urlRepo.GetURL(ctx, shortCode)
	if err != nil {
		return nil, err
	}
	if err := ensureOwnership(item, principal); err != nil {
		return nil, err
	}

	if req.OriginalURL != nil {
		candidate := strings.TrimSpace(*req.OriginalURL)
		if candidate != "" {
			if s.abuse != nil {
				assessment, err := s.abuse.AssessDestination(ctx, candidate)
				if err != nil {
					return nil, err
				}
				if !assessment.Allowed {
					return nil, ErrUnsafeURL
				}
				item.RiskScore = assessment.RiskScore
				item.RiskAssessment = strings.Join(assessment.Reasons, ";")
			}
			item.OriginalURL = candidate
		}
	}
	if req.ExpiresAt != nil {
		item.ExpiresAt = req.ExpiresAt
	}
	updatedAt := s.now().UTC().Unix()
	item.UpdatedAt = &updatedAt

	if err := s.urlRepo.UpdateURL(ctx, item); err != nil {
		return nil, err
	}
	s.writeCache(ctx, item)
	return item, nil
}

func (s *URLService) SetActive(ctx context.Context, shortCode string, active bool, principal *models.Principal) (*models.URL, error) {
	if principal == nil {
		return nil, ErrUnauthorized
	}
	item, err := s.urlRepo.GetURL(ctx, shortCode)
	if err != nil {
		return nil, err
	}
	if err := ensureOwnership(item, principal); err != nil {
		return nil, err
	}
	item.IsActive = active
	updatedAt := s.now().UTC().Unix()
	item.UpdatedAt = &updatedAt
	if err := s.urlRepo.UpdateURL(ctx, item); err != nil {
		return nil, err
	}
	s.writeCache(ctx, item)
	return item, nil
}

func (s *URLService) ValidateLinkPassword(item *models.URL, password string) error {
	return s.validatePassword(item, password)
}

func (s *URLService) ShortURL(shortCode string) string {
	if s.baseURL == "" {
		return "/" + strings.TrimPrefix(shortCode, "/")
	}
	return s.baseURL + "/" + strings.TrimPrefix(shortCode, "/")
}

func (s *URLService) BuildShortURL(item *models.URL) string {
	if item == nil {
		return ""
	}
	domain := s.primaryDomain
	if item.Domain != nil && strings.TrimSpace(*item.Domain) != "" {
		domain = normalizeHost(*item.Domain)
	}
	if domain == "" {
		return s.ShortURL(item.ShortCode)
	}
	scheme := "https://"
	if strings.Contains(domain, "localhost") || net.ParseIP(domain) != nil || strings.Contains(domain, ":") {
		scheme = "http://"
	}
	if strings.HasPrefix(domain, "http://") || strings.HasPrefix(domain, "https://") {
		return strings.TrimRight(domain, "/") + "/" + item.ShortCode
	}
	return scheme + domain + "/" + item.ShortCode
}

func (s *URLService) toResponse(item *models.URL) models.ShortenURLResponse {
	return models.ShortenURLResponse{
		ShortCode:    item.ShortCode,
		ShortURL:     s.BuildShortURL(item),
		OriginalURL:  item.OriginalURL,
		CreatedAt:    item.CreatedAt,
		UpdatedAt:    item.UpdatedAt,
		ClickCount:   item.ClickCount,
		ExpiresAt:    item.ExpiresAt,
		IsActive:     item.IsActive,
		Domain:       item.Domain,
		OneTime:      item.OneTime,
		RiskScore:    item.RiskScore,
		RequiresAuth: item.PasswordHash != nil,
	}
}

func (s *URLService) ensureAliasAvailable(ctx context.Context, alias string) error {
	_, err := s.urlRepo.GetURL(ctx, alias)
	if errors.Is(err, repository.ErrNotFound) {
		return nil
	}
	if err == nil {
		return repository.ErrConflict
	}
	return err
}

func (s *URLService) nextAvailableCode(ctx context.Context) (string, error) {
	for range 10 {
		code, err := shortcode.Generate(s.codeSize)
		if err != nil {
			return "", fmt.Errorf("generate short code: %w", err)
		}
		if err := s.ensureAliasAvailable(ctx, code); err != nil {
			if errors.Is(err, repository.ErrConflict) {
				continue
			}
			return "", err
		}
		return code, nil
	}
	return "", fmt.Errorf("exhausted short code attempts")
}

func (s *URLService) validateURL(item *models.URL) error {
	if !item.IsActive {
		return ErrURLInactive
	}
	if item.ExpiresAt != nil && s.now().UTC().Unix() > *item.ExpiresAt {
		return ErrURLExpired
	}
	if item.OneTime && item.ConsumedAt != nil {
		return ErrURLConsumed
	}
	return nil
}

func (s *URLService) validatePassword(item *models.URL, password string) error {
	if item.PasswordHash == nil {
		return nil
	}
	if strings.TrimSpace(password) == "" {
		return ErrURLPasswordRequired
	}
	provided := hashLinkPassword(password)
	if provided != *item.PasswordHash {
		return ErrURLPasswordInvalid
	}
	return nil
}

func (s *URLService) consumeIfOneTime(ctx context.Context, item *models.URL) error {
	if !item.OneTime {
		return nil
	}
	lookupKey := item.LookupKey
	if strings.TrimSpace(lookupKey) == "" {
		lookupKey = buildLookupKey(s.primaryDomain, item.ShortCode)
	}
	if s.oneTimeStore != nil {
		acquired, err := s.oneTimeStore.AcquireOneTimeAccess(ctx, lookupKey, s.onetimeCacheTTL)
		if err != nil {
			return err
		}
		if !acquired {
			return ErrURLConsumed
		}
	}
	consumedAt := s.now().UTC().Unix()
	if err := s.urlRepo.MarkURLConsumed(ctx, item.ShortCode, consumedAt); err != nil {
		if errors.Is(err, repository.ErrConflict) {
			return ErrURLConsumed
		}
		return err
	}
	item.ConsumedAt = &consumedAt
	return nil
}

func (s *URLService) writeCache(ctx context.Context, item *models.URL) {
	if s.cache == nil {
		return
	}

	ttl := time.Hour
	if item.ExpiresAt != nil {
		remaining := time.Until(time.Unix(*item.ExpiresAt, 0))
		if remaining <= 0 {
			return
		}
		if remaining < ttl {
			ttl = remaining
		}
	}
	if err := s.cache.SetCachedURL(ctx, item, ttl); err != nil {
		s.logger.Warn("failed to write url cache", zap.Error(err), zap.String("shortCode", item.ShortCode))
	}
}

func (s *URLService) resolveCreationDomain(ctx context.Context, principal *models.Principal, requested *string) (string, error) {
	domain := s.primaryDomain
	if requested != nil && strings.TrimSpace(*requested) != "" {
		domain = normalizeHost(*requested)
		if domain == "" {
			return "", fmt.Errorf("customDomain is invalid")
		}
		if s.domainLookup != nil {
			registered, err := s.domainLookup.GetDomainForHost(ctx, domain)
			if err != nil {
				return "", err
			}
			if registered.WorkspaceID != principal.WorkspaceID || registered.OrgID != principal.OrgID {
				return "", ErrForbidden
			}
		}
	}
	if domain == "" {
		domain = normalizeHost(s.baseURL)
	}
	return domain, nil
}

func (s *URLService) resolveByLookup(ctx context.Context, shortCode, host string) (*models.URL, error) {
	host = normalizeHost(host)
	if host != "" {
		lookupKey := buildLookupKey(host, shortCode)
		item, err := s.urlRepo.GetURLByLookupKey(ctx, lookupKey)
		if err == nil {
			return item, nil
		}
		if err != nil && !errors.Is(err, repository.ErrNotFound) {
			return nil, err
		}
	}
	return s.urlRepo.GetURL(ctx, shortCode)
}

func ensureOwnership(item *models.URL, principal *models.Principal) error {
	if item == nil || principal == nil {
		return ErrUnauthorized
	}
	if item.OrgID != principal.OrgID || item.WorkspaceID != principal.WorkspaceID {
		return ErrForbidden
	}
	return nil
}

func buildLookupKey(domain, shortCode string) string {
	domain = normalizeHost(domain)
	shortCode = strings.TrimSpace(shortCode)
	if domain == "" {
		return shortCode
	}
	return domain + "/" + shortCode
}

func normalizeHost(value string) string {
	value = strings.TrimSpace(strings.ToLower(value))
	if value == "" {
		return ""
	}
	if strings.HasPrefix(value, "http://") || strings.HasPrefix(value, "https://") {
		if parsed, err := url.Parse(value); err == nil {
			value = parsed.Host
		}
	}
	if host, _, err := net.SplitHostPort(value); err == nil {
		return strings.TrimSpace(strings.ToLower(host))
	}
	return strings.TrimSpace(strings.ToLower(value))
}

func hashLinkPassword(password string) string {
	digest := sha256.Sum256([]byte(strings.TrimSpace(password)))
	return hex.EncodeToString(digest[:])
}

func stringPtrOrNil(value string) *string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	return &value
}
