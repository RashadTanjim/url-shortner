package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/rashad-admin/url-shortner/backend/internal/models"
	"github.com/rashad-admin/url-shortner/backend/internal/repository"
	"go.uber.org/zap"
)

const apiKeyPrefix = "uk"

type APIKeyAuthCache interface {
	GetCachedPrincipal(ctx context.Context, cacheKey string) (*models.Principal, error)
	SetCachedPrincipal(ctx context.Context, cacheKey string, principal *models.Principal, ttl time.Duration) error
}

type apiKeyPrincipalIndexCache interface {
	LinkPrincipalCacheKey(ctx context.Context, apiKeyID, cacheKey string, ttl time.Duration) error
	InvalidatePrincipalsByAPIKeyID(ctx context.Context, apiKeyID string) error
}

// AuthService validates API keys and provides key lifecycle operations.
type AuthService struct {
	apiKeyRepo repository.APIKeyRepository
	cache      APIKeyAuthCache
	legacyKeys map[string]string
	pepper     string
	logger     *zap.Logger
	now        func() time.Time
}

func NewAuthService(repo repository.APIKeyRepository, cache APIKeyAuthCache, legacy map[string]string, pepper string, logger *zap.Logger) *AuthService {
	legacyCopy := make(map[string]string, len(legacy))
	for k, v := range legacy {
		legacyCopy[k] = v
	}

	return &AuthService{
		apiKeyRepo: repo,
		cache:      cache,
		legacyKeys: legacyCopy,
		pepper:     pepper,
		logger:     logger,
		now:        time.Now,
	}
}

func (s *AuthService) Authenticate(ctx context.Context, presented string) (*models.Principal, error) {
	presented = strings.TrimSpace(presented)
	if presented == "" {
		return nil, ErrInvalidAPIKey
	}

	if userID, ok := s.legacyKeys[presented]; ok {
		return &models.Principal{
			APIKeyID:    "legacy",
			UserID:      userID,
			OrgID:       "legacy-org",
			WorkspaceID: "legacy-workspace",
			Role:        models.RoleDeveloper,
			Scopes: []string{
				"links:write",
				"links:read",
				"analytics:read",
				"domains:write",
				"domains:read",
				"api_keys:write",
				"api_keys:read",
				"security:write",
				"security:read",
			},
		}, nil
	}

	cacheKey := cacheDigest(presented)
	if s.cache != nil {
		if cached, err := s.cache.GetCachedPrincipal(ctx, cacheKey); err == nil {
			return cached, nil
		} else if err != nil && err != repository.ErrCacheMiss {
			s.logger.Warn("auth principal cache lookup failed", zap.Error(err))
		}
	}

	apiKeyID, secret, err := splitPresentedAPIKey(presented)
	if err != nil {
		return nil, ErrInvalidAPIKey
	}

	item, err := s.apiKeyRepo.GetAPIKeyByID(ctx, apiKeyID)
	if err != nil {
		if err == repository.ErrNotFound {
			return nil, ErrInvalidAPIKey
		}
		return nil, err
	}
	if !item.IsActive {
		return nil, ErrAPIKeyInactive
	}
	if item.ExpiresAt != nil && s.now().UTC().Unix() >= *item.ExpiresAt {
		return nil, ErrAPIKeyExpired
	}

	expected := hashSecret(secret, item.SecretSalt, s.pepper)
	if subtle.ConstantTimeCompare([]byte(expected), []byte(item.SecretHash)) != 1 {
		return nil, ErrInvalidAPIKey
	}

	principal := &models.Principal{
		APIKeyID:    item.APIKeyID,
		UserID:      item.UserID,
		OrgID:       item.OrgID,
		WorkspaceID: item.WorkspaceID,
		Role:        models.NormalizeRole(item.Role),
		Scopes:      normalizeScopes(item.Scopes),
	}

	if s.cache != nil {
		ttl := 24 * time.Hour
		if item.ExpiresAt != nil {
			remaining := time.Until(time.Unix(*item.ExpiresAt, 0))
			if remaining > 0 && remaining < ttl {
				ttl = remaining
			}
		}
		if err := s.cache.SetCachedPrincipal(ctx, cacheKey, principal, ttl); err != nil {
			s.logger.Warn("auth principal cache write failed", zap.Error(err))
		} else if err := s.linkPrincipalCacheKey(ctx, item.APIKeyID, cacheKey, ttl); err != nil {
			s.logger.Warn("auth principal cache index write failed", zap.Error(err), zap.String("apiKeyID", item.APIKeyID))
		}
	}

	return principal, nil
}

func (s *AuthService) IssueAPIKey(ctx context.Context, req models.APIKeyCreateRequest) (*models.APIKeyIssueResponse, error) {
	nowUnix := s.now().UTC().Unix()
	apiKeyID := uuid.NewString()
	secret, err := randomToken(24)
	if err != nil {
		return nil, fmt.Errorf("generate api key secret: %w", err)
	}
	salt, err := randomToken(16)
	if err != nil {
		return nil, fmt.Errorf("generate api key salt: %w", err)
	}

	var expiresAt *int64
	if req.TTLSeconds > 0 {
		value := nowUnix + req.TTLSeconds
		expiresAt = &value
	}

	item := &models.APIKey{
		APIKeyID:    apiKeyID,
		WorkspaceID: req.WorkspaceID,
		OrgID:       req.OrgID,
		UserID:      req.UserID,
		Role:        models.NormalizeRole(req.Role).String(),
		Scopes:      normalizeScopes(req.Scopes),
		SecretHash:  hashSecret(secret, salt, s.pepper),
		SecretSalt:  salt,
		CreatedAt:   nowUnix,
		ExpiresAt:   expiresAt,
		IsActive:    true,
	}

	if err := s.apiKeyRepo.CreateAPIKey(ctx, item); err != nil {
		return nil, err
	}

	return &models.APIKeyIssueResponse{
		APIKeyResponse: toAPIKeyResponse(item),
		PlaintextKey:   formatPresentedAPIKey(apiKeyID, secret),
	}, nil
}

func (s *AuthService) RotateAPIKey(ctx context.Context, apiKeyID string, req models.APIKeyRotateRequest) (*models.APIKeyIssueResponse, error) {
	existing, err := s.apiKeyRepo.GetAPIKeyByID(ctx, apiKeyID)
	if err != nil {
		return nil, err
	}
	if !existing.IsActive {
		return nil, ErrAPIKeyInactive
	}

	nowUnix := s.now().UTC().Unix()
	if existing.ExpiresAt != nil && nowUnix >= *existing.ExpiresAt {
		return nil, ErrAPIKeyExpired
	}

	secret, err := randomToken(24)
	if err != nil {
		return nil, fmt.Errorf("generate rotate secret: %w", err)
	}
	salt, err := randomToken(16)
	if err != nil {
		return nil, fmt.Errorf("generate rotate salt: %w", err)
	}

	newKeyID := uuid.NewString()
	newItem := *existing
	newItem.APIKeyID = newKeyID
	newItem.SecretSalt = salt
	newItem.SecretHash = hashSecret(secret, salt, s.pepper)
	newItem.CreatedAt = nowUnix
	newItem.LastRotatedAt = &nowUnix
	newItem.IsActive = true
	newItem.RotatedFrom = &existing.APIKeyID

	if req.TTLSeconds > 0 {
		expiresAt := nowUnix + req.TTLSeconds
		newItem.ExpiresAt = &expiresAt
	}

	if err := s.apiKeyRepo.CreateAPIKey(ctx, &newItem); err != nil {
		return nil, err
	}

	existing.IsActive = false
	existing.LastRotatedAt = &nowUnix
	if err := s.apiKeyRepo.UpdateAPIKey(ctx, existing); err != nil {
		return nil, err
	}
	if err := s.invalidatePrincipalCache(ctx, existing.APIKeyID); err != nil {
		s.logger.Warn("failed to invalidate rotated api key cache", zap.Error(err), zap.String("apiKeyID", existing.APIKeyID))
	}

	return &models.APIKeyIssueResponse{
		APIKeyResponse: toAPIKeyResponse(&newItem),
		PlaintextKey:   formatPresentedAPIKey(newItem.APIKeyID, secret),
	}, nil
}

func (s *AuthService) ListWorkspaceKeys(ctx context.Context, workspaceID string, limit int32) ([]models.APIKeyResponse, error) {
	items, err := s.apiKeyRepo.ListAPIKeysByWorkspace(ctx, workspaceID, limit)
	if err != nil {
		return nil, err
	}

	responses := make([]models.APIKeyResponse, 0, len(items))
	for _, item := range items {
		copyItem := item
		responses = append(responses, toAPIKeyResponse(&copyItem))
	}
	return responses, nil
}

func (s *AuthService) DeactivateAPIKey(ctx context.Context, apiKeyID string) error {
	if err := s.apiKeyRepo.DeactivateAPIKey(ctx, apiKeyID); err != nil {
		return err
	}
	if err := s.invalidatePrincipalCache(ctx, apiKeyID); err != nil {
		s.logger.Warn("failed to invalidate deactivated api key cache", zap.Error(err), zap.String("apiKeyID", apiKeyID))
	}
	return nil
}

func (s *AuthService) linkPrincipalCacheKey(ctx context.Context, apiKeyID, cacheKey string, ttl time.Duration) error {
	indexCache, ok := s.cache.(apiKeyPrincipalIndexCache)
	if !ok {
		return nil
	}
	return indexCache.LinkPrincipalCacheKey(ctx, apiKeyID, cacheKey, ttl)
}

func (s *AuthService) invalidatePrincipalCache(ctx context.Context, apiKeyID string) error {
	indexCache, ok := s.cache.(apiKeyPrincipalIndexCache)
	if !ok {
		return nil
	}
	return indexCache.InvalidatePrincipalsByAPIKeyID(ctx, apiKeyID)
}

func toAPIKeyResponse(item *models.APIKey) models.APIKeyResponse {
	return models.APIKeyResponse{
		APIKeyID:      item.APIKeyID,
		WorkspaceID:   item.WorkspaceID,
		OrgID:         item.OrgID,
		UserID:        item.UserID,
		Role:          item.Role,
		Scopes:        normalizeScopes(item.Scopes),
		CreatedAt:     item.CreatedAt,
		ExpiresAt:     item.ExpiresAt,
		LastRotatedAt: item.LastRotatedAt,
		IsActive:      item.IsActive,
	}
}

func formatPresentedAPIKey(apiKeyID, secret string) string {
	return fmt.Sprintf("%s_%s_%s", apiKeyPrefix, apiKeyID, secret)
}

func splitPresentedAPIKey(presented string) (string, string, error) {
	parts := strings.SplitN(strings.TrimSpace(presented), "_", 3)
	if len(parts) != 3 {
		return "", "", fmt.Errorf("invalid API key format")
	}
	if parts[0] != apiKeyPrefix {
		return "", "", fmt.Errorf("invalid API key prefix")
	}
	if strings.TrimSpace(parts[1]) == "" || strings.TrimSpace(parts[2]) == "" {
		return "", "", fmt.Errorf("invalid API key content")
	}
	return parts[1], parts[2], nil
}

func hashSecret(secret, salt, pepper string) string {
	digest := sha256.Sum256([]byte(secret + ":" + salt + ":" + pepper))
	return hex.EncodeToString(digest[:])
}

func cacheDigest(value string) string {
	digest := sha256.Sum256([]byte(value))
	return hex.EncodeToString(digest[:])
}

func randomToken(byteLen int) (string, error) {
	if byteLen <= 0 {
		byteLen = 16
	}
	buf := make([]byte, byteLen)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

func normalizeScopes(scopes []string) []string {
	if len(scopes) == 0 {
		return []string{}
	}
	seen := map[string]struct{}{}
	output := make([]string, 0, len(scopes))
	for _, scope := range scopes {
		normalized := strings.ToLower(strings.TrimSpace(scope))
		if normalized == "" {
			continue
		}
		if _, ok := seen[normalized]; ok {
			continue
		}
		seen[normalized] = struct{}{}
		output = append(output, normalized)
	}
	return output
}
