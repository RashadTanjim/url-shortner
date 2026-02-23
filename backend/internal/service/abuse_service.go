package service

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/rashad-admin/url-shortner/backend/internal/models"
	"github.com/rashad-admin/url-shortner/backend/internal/repository"
	"go.uber.org/zap"
)

var suspiciousTLDs = map[string]int{
	"zip":   25,
	"top":   20,
	"click": 20,
	"xyz":   15,
	"ru":    15,
}

var obfuscatedPattern = regexp.MustCompile(`(?i)(%[0-9a-f]{2}|@|\.\.)`)

type safeBrowsingRequest struct {
	Client struct {
		ClientID      string `json:"clientId"`
		ClientVersion string `json:"clientVersion"`
	} `json:"client"`
	ThreatInfo struct {
		ThreatTypes      []string `json:"threatTypes"`
		PlatformTypes    []string `json:"platformTypes"`
		ThreatEntryTypes []string `json:"threatEntryTypes"`
		ThreatEntries    []struct {
			URL string `json:"url"`
		} `json:"threatEntries"`
	} `json:"threatInfo"`
}

type safeBrowsingResponse struct {
	Matches []json.RawMessage `json:"matches"`
}

// SafeBrowsingChecker reports whether destination URL is unsafe.
type SafeBrowsingChecker interface {
	IsUnsafe(ctx context.Context, candidateURL string) (bool, error)
}

// GoogleSafeBrowsingChecker validates URLs against Google Safe Browsing.
type GoogleSafeBrowsingChecker struct {
	endpoint   string
	apiKey     string
	httpClient *http.Client
}

func NewGoogleSafeBrowsingChecker(endpoint, apiKey string, timeout time.Duration) *GoogleSafeBrowsingChecker {
	if timeout <= 0 {
		timeout = 3 * time.Second
	}
	normalizedEndpoint := strings.TrimSpace(endpoint)
	if normalizedEndpoint != "" {
		validated, err := sanitizeOutboundURL(normalizedEndpoint, false)
		if err != nil {
			normalizedEndpoint = ""
		} else {
			normalizedEndpoint = validated
		}
	}
	return &GoogleSafeBrowsingChecker{
		endpoint:   normalizedEndpoint,
		apiKey:     strings.TrimSpace(apiKey),
		httpClient: &http.Client{Timeout: timeout},
	}
}

func (s *GoogleSafeBrowsingChecker) IsUnsafe(ctx context.Context, candidateURL string) (bool, error) {
	if s.endpoint == "" || s.apiKey == "" {
		return false, nil
	}

	payload := safeBrowsingRequest{}
	payload.Client.ClientID = "url-shortener"
	payload.Client.ClientVersion = "1.0"
	payload.ThreatInfo.ThreatTypes = []string{"MALWARE", "SOCIAL_ENGINEERING", "UNWANTED_SOFTWARE"}
	payload.ThreatInfo.PlatformTypes = []string{"ANY_PLATFORM"}
	payload.ThreatInfo.ThreatEntryTypes = []string{"URL"}
	payload.ThreatInfo.ThreatEntries = []struct {
		URL string `json:"url"`
	}{{URL: candidateURL}}

	body, err := json.Marshal(payload)
	if err != nil {
		return false, fmt.Errorf("marshal safe browsing payload: %w", err)
	}

	requestURL := strings.TrimRight(s.endpoint, "?") + "?key=" + url.QueryEscape(s.apiKey)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, requestURL, strings.NewReader(string(body)))
	if err != nil {
		return false, fmt.Errorf("build safe browsing request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	// #nosec G704 -- safe browsing endpoint is sanitized in constructor via sanitizeOutboundURL.
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return false, fmt.Errorf("safe browsing request: %w", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode >= http.StatusBadRequest {
		return false, fmt.Errorf("safe browsing status %d", resp.StatusCode)
	}

	var decoded safeBrowsingResponse
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		return false, fmt.Errorf("decode safe browsing response: %w", err)
	}
	return len(decoded.Matches) > 0, nil
}

// AbuseService performs destination safety checks and blocklist operations.
type AbuseService struct {
	blockedRepo  repository.BlockedDomainRepository
	safeBrowsing SafeBrowsingChecker
	maxRiskScore int
	logger       *zap.Logger
}

func NewAbuseService(blockedRepo repository.BlockedDomainRepository, safeBrowsing SafeBrowsingChecker, maxRiskScore int, logger *zap.Logger) *AbuseService {
	if maxRiskScore <= 0 {
		maxRiskScore = 70
	}
	return &AbuseService{blockedRepo: blockedRepo, safeBrowsing: safeBrowsing, maxRiskScore: maxRiskScore, logger: logger}
}

func (s *AbuseService) AssessDestination(ctx context.Context, candidateURL string) (*models.URLRiskAssessment, error) {
	parsed, err := url.Parse(strings.TrimSpace(candidateURL))
	if err != nil {
		return &models.URLRiskAssessment{Allowed: false, RiskScore: 100, Reasons: []string{"invalid url"}}, nil
	}

	host := strings.ToLower(parsed.Hostname())
	assessment := &models.URLRiskAssessment{
		Allowed:      true,
		RiskScore:    0,
		Reasons:      []string{},
		SourceDomain: host,
	}

	if host == "" {
		assessment.Allowed = false
		assessment.RiskScore = 100
		assessment.Reasons = append(assessment.Reasons, "missing hostname")
		return assessment, nil
	}

	if s.blockedRepo != nil {
		if blocked, err := s.blockedRepo.GetBlockedDomain(ctx, host); err == nil && blocked != nil {
			assessment.Allowed = false
			assessment.RiskScore = 100
			assessment.Reasons = append(assessment.Reasons, "domain is blocklisted")
			return assessment, nil
		}
	}

	if ip := net.ParseIP(host); ip != nil {
		assessment.RiskScore += 35
		assessment.Reasons = append(assessment.Reasons, "hostname is raw IP")
	}
	if len(candidateURL) > 140 {
		assessment.RiskScore += 15
		assessment.Reasons = append(assessment.Reasons, "long url")
	}
	if obfuscatedPattern.MatchString(candidateURL) {
		assessment.RiskScore += 20
		assessment.Reasons = append(assessment.Reasons, "contains obfuscation markers")
	}

	parts := strings.Split(host, ".")
	if len(parts) > 1 {
		tld := parts[len(parts)-1]
		if bonus, ok := suspiciousTLDs[tld]; ok {
			assessment.RiskScore += bonus
			assessment.Reasons = append(assessment.Reasons, "suspicious TLD")
		}
	}

	if s.safeBrowsing != nil {
		unsafe, err := s.safeBrowsing.IsUnsafe(ctx, candidateURL)
		if err != nil {
			s.logger.Warn("safe browsing check failed", zap.Error(err), zap.String("url", candidateURL))
		} else if unsafe {
			assessment.Allowed = false
			assessment.RiskScore = 100
			assessment.Reasons = append(assessment.Reasons, "safe browsing match")
			return assessment, nil
		}
	}

	if assessment.RiskScore >= s.maxRiskScore {
		assessment.Allowed = false
	}
	return assessment, nil
}

func (s *AbuseService) AddBlockedDomain(ctx context.Context, principal *models.Principal, req models.AddBlockedDomainRequest) error {
	domain := strings.ToLower(strings.TrimSpace(req.DomainName))
	if domain == "" {
		return fmt.Errorf("domainName is required")
	}

	item := &models.BlockedDomain{
		DomainName: domain,
		Reason:     strings.TrimSpace(req.Reason),
		CreatedAt:  time.Now().UTC().Unix(),
		CreatedBy:  principal.UserID,
	}
	return s.blockedRepo.AddBlockedDomain(ctx, item)
}

func (s *AbuseService) ListBlockedDomains(ctx context.Context, limit int32) ([]models.BlockedDomain, error) {
	return s.blockedRepo.ListBlockedDomains(ctx, limit)
}
