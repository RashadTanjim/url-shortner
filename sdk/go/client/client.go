package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

type Client struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

type ShortenURLRequest struct {
	OriginalURL  string  `json:"originalUrl"`
	CustomAlias  string  `json:"customAlias,omitempty"`
	CustomDomain string  `json:"customDomain,omitempty"`
	TTLSeconds   int64   `json:"ttlSeconds,omitempty"`
	RedirectType int     `json:"redirectType,omitempty"`
	Password     string  `json:"password,omitempty"`
	OneTime      bool    `json:"oneTime,omitempty"`
}

type ShortenURLResponse struct {
	ShortCode    string  `json:"shortCode"`
	ShortURL     string  `json:"shortUrl"`
	OriginalURL  string  `json:"originalUrl"`
	CreatedAt    int64   `json:"createdAt"`
	ClickCount   int64   `json:"clickCount"`
	ExpiresAt    *int64  `json:"expiresAt,omitempty"`
	IsActive     bool    `json:"isActive"`
	Domain       *string `json:"domain,omitempty"`
	OneTime      bool    `json:"oneTime"`
	RiskScore    int     `json:"riskScore"`
	RequiresAuth bool    `json:"requiresAuth"`
}

func New(baseURL, apiKey string) *Client {
	return &Client{
		baseURL:    strings.TrimRight(baseURL, "/"),
		apiKey:     apiKey,
		httpClient: &http.Client{},
	}
}

func (c *Client) Shorten(ctx context.Context, req ShortenURLRequest) (*ShortenURLResponse, error) {
	var out ShortenURLResponse
	if err := c.do(ctx, http.MethodPost, "/urls", req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) do(ctx context.Context, method, path string, requestBody any, responseBody any) error {
	var bodyBytes []byte
	if requestBody != nil {
		serialized, err := json.Marshal(requestBody)
		if err != nil {
			return fmt.Errorf("marshal request: %w", err)
		}
		bodyBytes = serialized
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, bytes.NewReader(bodyBytes))
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-Key", c.apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= http.StatusBadRequest {
		var errPayload map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&errPayload)
		if message, ok := errPayload["error"].(string); ok && message != "" {
			return fmt.Errorf("request failed: %s", message)
		}
		return fmt.Errorf("request failed with status %d", resp.StatusCode)
	}

	if responseBody != nil {
		if err := json.NewDecoder(resp.Body).Decode(responseBody); err != nil {
			return fmt.Errorf("decode response: %w", err)
		}
	}
	return nil
}
