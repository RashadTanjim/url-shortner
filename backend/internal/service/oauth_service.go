package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/rashad-admin/url-shortner/backend/internal/models"
	"github.com/rashad-admin/url-shortner/backend/internal/repository"
	"go.uber.org/zap"
)

const (
	googleProviderName = "google"
	sessionTokenPrefix = "sess"
)

type SessionAuthenticator interface {
	AuthenticateSession(ctx context.Context, presented string) (*models.Principal, error)
}

type oauthSessionCache interface {
	GetCachedPrincipal(ctx context.Context, cacheKey string) (*models.Principal, error)
	SetCachedPrincipal(ctx context.Context, cacheKey string, principal *models.Principal, ttl time.Duration) error
	InvalidatePrincipal(ctx context.Context, cacheKey string) error
}

type OAuthConfig struct {
	SessionTTL          time.Duration
	AllowedHostedDomain []string
	DefaultOrgID        string
	DefaultWorkspaceID  string
	DefaultRole         models.Role
	DefaultScopes       []string
}

// OAuthService validates Google identities and issues session tokens.
type OAuthService struct {
	users    repository.UserRepository
	cache    oauthSessionCache
	verifier GoogleTokenVerifier
	logger   *zap.Logger
	cfg      OAuthConfig
	now      func() time.Time
}

func NewOAuthService(users repository.UserRepository, cache oauthSessionCache, verifier GoogleTokenVerifier, cfg OAuthConfig, logger *zap.Logger) *OAuthService {
	if cfg.SessionTTL <= 0 {
		cfg.SessionTTL = 12 * time.Hour
	}
	if strings.TrimSpace(cfg.DefaultOrgID) == "" {
		cfg.DefaultOrgID = "org-default"
	}
	if strings.TrimSpace(cfg.DefaultWorkspaceID) == "" {
		cfg.DefaultWorkspaceID = "workspace-default"
	}
	if strings.TrimSpace(cfg.DefaultRole.String()) == "" {
		cfg.DefaultRole = models.RoleDeveloper
	}
	cfg.AllowedHostedDomain = normalizeDomains(cfg.AllowedHostedDomain)
	cfg.DefaultScopes = normalizeScopes(cfg.DefaultScopes)
	if len(cfg.DefaultScopes) == 0 {
		cfg.DefaultScopes = defaultScopesForRole(cfg.DefaultRole)
	}

	return &OAuthService{
		users:    users,
		cache:    cache,
		verifier: verifier,
		logger:   logger,
		cfg:      cfg,
		now:      time.Now,
	}
}

func (s *OAuthService) Enabled() bool {
	return s.verifier != nil && s.verifier.Enabled()
}

func (s *OAuthService) SignInWithGoogle(ctx context.Context, req models.GoogleSignInRequest) (*models.GoogleSignInResponse, error) {
	if !s.Enabled() {
		return nil, ErrGoogleAuthDisabled
	}
	identity, err := s.verifier.Verify(ctx, req.IDToken)
	if err != nil {
		return nil, err
	}

	identity.Subject = strings.TrimSpace(identity.Subject)
	identity.Email = strings.ToLower(strings.TrimSpace(identity.Email))
	if identity.Subject == "" || identity.Email == "" || !identity.EmailVerified {
		return nil, ErrInvalidGoogleToken
	}
	if !s.isDomainAllowed(identity) {
		return nil, ErrForbidden
	}

	now := s.now().UTC()
	nowUnix := now.Unix()
	providerSubject := buildProviderSubject(googleProviderName, identity.Subject)

	user, err := s.users.GetUserByProviderSubject(ctx, googleProviderName, identity.Subject)
	switch err {
	case nil:
		// no-op
	case repository.ErrNotFound:
		user = &models.User{
			UserID:       uuid.NewString(),
			Provider:     googleProviderName,
			CreatedAt:    nowUnix,
			OrgID:        s.cfg.DefaultOrgID,
			WorkspaceID:  s.cfg.DefaultWorkspaceID,
			Role:         s.cfg.DefaultRole.String(),
			Scopes:       append([]string{}, s.cfg.DefaultScopes...),
			IsActive:     true,
		}
	default:
		return nil, err
	}

	if !user.IsActive {
		return nil, ErrForbidden
	}

	user.Provider = googleProviderName
	user.ProviderSubject = providerSubject
	user.Email = identity.Email
	user.EmailVerified = identity.EmailVerified
	user.Name = strings.TrimSpace(identity.Name)
	user.PictureURL = strings.TrimSpace(identity.PictureURL)
	user.HostedDomain = strings.ToLower(strings.TrimSpace(identity.HostedDomain))
	user.LastLoginAt = nowUnix
	user.UpdatedAt = nowUnix
	if user.WorkspaceID == "" {
		user.WorkspaceID = s.cfg.DefaultWorkspaceID
	}
	if user.OrgID == "" {
		user.OrgID = s.cfg.DefaultOrgID
	}
	if strings.TrimSpace(user.Role) == "" {
		user.Role = s.cfg.DefaultRole.String()
	}
	user.Scopes = normalizeScopes(user.Scopes)
	if len(user.Scopes) == 0 {
		user.Scopes = defaultScopesForRole(models.NormalizeRole(user.Role))
	}
	user.WorkspaceUserKey = fmt.Sprintf("%s#%s", user.WorkspaceID, user.UserID)

	if err := s.users.UpsertUser(ctx, user); err != nil {
		return nil, err
	}

	principal := &models.Principal{
		APIKeyID:    "session",
		UserID:      user.UserID,
		OrgID:       user.OrgID,
		WorkspaceID: user.WorkspaceID,
		Role:        models.NormalizeRole(user.Role),
		Scopes:      append([]string{}, user.Scopes...),
	}

	sessionToken, err := s.issueSessionToken(ctx, principal)
	if err != nil {
		return nil, err
	}

	return &models.GoogleSignInResponse{
		AccessToken: sessionToken,
		TokenType:   "Bearer",
		ExpiresAt:   now.Add(s.cfg.SessionTTL).Unix(),
		User:        models.ToAuthUserResponse(user),
		Principal:   *principal,
	}, nil
}

func (s *OAuthService) AuthenticateSession(ctx context.Context, presented string) (*models.Principal, error) {
	if s.cache == nil {
		return nil, ErrInvalidSession
	}
	cacheKey, err := parseSessionCacheKey(presented)
	if err != nil {
		return nil, ErrInvalidSession
	}

	principal, err := s.cache.GetCachedPrincipal(ctx, cacheKey)
	if err != nil {
		if err == repository.ErrCacheMiss {
			return nil, ErrInvalidSession
		}
		return nil, err
	}
	return principal, nil
}

func (s *OAuthService) LogoutSession(ctx context.Context, presented string) error {
	if s.cache == nil {
		return nil
	}
	cacheKey, err := parseSessionCacheKey(presented)
	if err != nil {
		return ErrInvalidSession
	}
	if err := s.cache.InvalidatePrincipal(ctx, cacheKey); err != nil {
		return err
	}
	return nil
}

func (s *OAuthService) GetUserByID(ctx context.Context, userID string) (*models.User, error) {
	return s.users.GetUserByID(ctx, userID)
}

func (s *OAuthService) issueSessionToken(ctx context.Context, principal *models.Principal) (string, error) {
	secret, err := randomToken(24)
	if err != nil {
		return "", fmt.Errorf("generate session token secret: %w", err)
	}
	token := fmt.Sprintf("%s_%s_%s", sessionTokenPrefix, uuid.NewString(), secret)
	cacheKey := sessionCacheKey(token)
	if err := s.cache.SetCachedPrincipal(ctx, cacheKey, principal, s.cfg.SessionTTL); err != nil {
		return "", err
	}
	return token, nil
}

func (s *OAuthService) isDomainAllowed(identity *GoogleIdentity) bool {
	if len(s.cfg.AllowedHostedDomain) == 0 {
		return true
	}

	candidates := []string{
		strings.ToLower(strings.TrimSpace(identity.HostedDomain)),
		emailDomain(identity.Email),
	}
	for _, candidate := range candidates {
		if candidate == "" {
			continue
		}
		for _, allowed := range s.cfg.AllowedHostedDomain {
			if candidate == allowed {
				return true
			}
		}
	}
	return false
}

func parseSessionCacheKey(presented string) (string, error) {
	raw := strings.TrimSpace(presented)
	if raw == "" {
		return "", ErrInvalidSession
	}
	parts := strings.SplitN(raw, "_", 3)
	if len(parts) != 3 || parts[0] != sessionTokenPrefix || strings.TrimSpace(parts[1]) == "" || strings.TrimSpace(parts[2]) == "" {
		return "", ErrInvalidSession
	}
	return sessionCacheKey(raw), nil
}

func sessionCacheKey(presented string) string {
	return "session:" + cacheDigest(strings.TrimSpace(presented))
}

func buildProviderSubject(provider, subject string) string {
	return fmt.Sprintf("%s#%s", strings.ToLower(strings.TrimSpace(provider)), strings.TrimSpace(subject))
}

func emailDomain(email string) string {
	parts := strings.Split(strings.ToLower(strings.TrimSpace(email)), "@")
	if len(parts) != 2 {
		return ""
	}
	return strings.TrimSpace(parts[1])
}

func normalizeDomains(values []string) []string {
	seen := map[string]struct{}{}
	result := make([]string, 0, len(values))
	for _, value := range values {
		normalized := strings.ToLower(strings.TrimSpace(value))
		if normalized == "" {
			continue
		}
		if _, ok := seen[normalized]; ok {
			continue
		}
		seen[normalized] = struct{}{}
		result = append(result, normalized)
	}
	return result
}

func defaultScopesForRole(role models.Role) []string {
	switch role {
	case models.RoleAdmin:
		return []string{
			"links:write",
			"links:read",
			"analytics:read",
			"domains:write",
			"domains:read",
			"api_keys:write",
			"api_keys:read",
			"security:write",
			"security:read",
		}
	case models.RoleAnalyst:
		return []string{
			"links:read",
			"analytics:read",
			"domains:read",
			"api_keys:read",
			"security:read",
		}
	default:
		return []string{
			"links:write",
			"links:read",
			"analytics:read",
			"domains:read",
		}
	}
}
