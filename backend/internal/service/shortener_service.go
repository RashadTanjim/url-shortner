package service

import (
	"context"
	"errors"
	"fmt"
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

// URLService handles URL creation and resolution.
type URLService struct {
	urlRepo  repository.URLRepository
	cache    URLCache
	metrics  *appmetrics.Metrics
	baseURL  string
	logger   *zap.Logger
	now      func() time.Time
	codeSize int
}

func NewURLService(urlRepo repository.URLRepository, baseURL string, logger *zap.Logger, cache URLCache, metrics *appmetrics.Metrics) *URLService {
	return &URLService{
		urlRepo:  urlRepo,
		cache:    cache,
		metrics:  metrics,
		baseURL:  strings.TrimRight(baseURL, "/"),
		logger:   logger,
		now:      time.Now,
		codeSize: 7,
	}
}

func (s *URLService) CreateShortURL(ctx context.Context, req models.ShortenURLRequest, userID string) (*models.URL, error) {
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

	item := &models.URL{
		ShortCode:    shortCode,
		OriginalURL:  req.OriginalURL,
		CreatedAt:    createdAt,
		ExpiresAt:    expiresAt,
		UserID:       userID,
		ClickCount:   0,
		IsActive:     true,
		RedirectType: redirectType,
	}

	if err := s.urlRepo.CreateURL(ctx, item); err != nil {
		if errors.Is(err, repository.ErrConflict) && req.CustomAlias == "" {
			return s.CreateShortURL(ctx, req, userID)
		}
		return nil, err
	}

	s.writeCache(ctx, item)
	if s.metrics != nil {
		s.metrics.RecordURLCreated()
	}
	return item, nil
}

func (s *URLService) BulkCreate(ctx context.Context, req models.BulkShortenRequest, userID string) ([]models.BulkShortenItem, error) {
	items := make([]models.BulkShortenItem, 0, len(req.URLs))
	for _, input := range req.URLs {
		created, err := s.CreateShortURL(ctx, input, userID)
		if err != nil {
			items = append(items, models.BulkShortenItem{Error: err.Error()})
			continue
		}
		items = append(items, models.BulkShortenItem{
			ShortenURLResponse: models.ShortenURLResponse{
				ShortCode:   created.ShortCode,
				ShortURL:    s.ShortURL(created.ShortCode),
				OriginalURL: created.OriginalURL,
				CreatedAt:   created.CreatedAt,
				ClickCount:  created.ClickCount,
				ExpiresAt:   created.ExpiresAt,
			},
		})
	}
	return items, nil
}

func (s *URLService) ResolveShortURL(ctx context.Context, shortCode string) (*models.URL, error) {
	if s.cache != nil {
		cached, err := s.cache.GetCachedURL(ctx, shortCode)
		if err == nil {
			if s.metrics != nil {
				s.metrics.RecordCacheHit()
			}
			if err := s.validateURL(cached); err == nil {
				return cached, nil
			}
		} else if s.metrics != nil {
			s.metrics.RecordCacheMiss()
		}
	}

	item, err := s.urlRepo.GetURL(ctx, shortCode)
	if err != nil {
		return nil, err
	}

	if err := s.validateURL(item); err != nil {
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

func (s *URLService) ShortURL(shortCode string) string {
	return s.baseURL + "/" + shortCode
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
