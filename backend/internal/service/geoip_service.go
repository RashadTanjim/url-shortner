package service

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"

	"go.uber.org/zap"
)

type geoIPResponse struct {
	Status  string `json:"status"`
	Country string `json:"country"`
}

// GeoIPService resolves country by IP address.
type GeoIPService struct {
	baseURL    string
	httpClient *http.Client
	logger     *zap.Logger
}

func NewGeoIPService(baseURL string, timeout time.Duration, logger *zap.Logger) *GeoIPService {
	if timeout <= 0 {
		timeout = 3 * time.Second
	}
	normalizedBaseURL := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if normalizedBaseURL != "" {
		validated, err := sanitizeOutboundURL(normalizedBaseURL, true)
		if err != nil {
			logger.Warn("geoip base url rejected for outbound safety", zap.Error(err), zap.String("baseURL", normalizedBaseURL))
			normalizedBaseURL = ""
		} else {
			normalizedBaseURL = strings.TrimRight(validated, "/")
		}
	}
	return &GeoIPService{
		baseURL: normalizedBaseURL,
		httpClient: &http.Client{
			Timeout: timeout,
		},
		logger: logger,
	}
}

func (s *GeoIPService) LookupCountry(ctx context.Context, ip string) string {
	if s.baseURL == "" || ip == "" || isPrivateOrLoopbackIP(ip) {
		return "Unknown"
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("%s/json/%s?fields=status,country", s.baseURL, ip), nil)
	if err != nil {
		s.logger.Debug("geoip request build failed", zap.Error(err))
		return "Unknown"
	}

	// #nosec G704 -- outbound target URL is sanitized in constructor via sanitizeOutboundURL.
	resp, err := s.httpClient.Do(req)
	if err != nil {
		s.logger.Debug("geoip request failed", zap.Error(err))
		return "Unknown"
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode >= http.StatusBadRequest {
		return "Unknown"
	}

	var payload geoIPResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		s.logger.Debug("geoip decode failed", zap.Error(err))
		return "Unknown"
	}

	if !strings.EqualFold(payload.Status, "success") || payload.Country == "" {
		return "Unknown"
	}

	return payload.Country
}

func isPrivateOrLoopbackIP(raw string) bool {
	ip := net.ParseIP(raw)
	if ip == nil {
		return true
	}
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsMulticast() || ip.IsUnspecified() {
		return true
	}
	return false
}
