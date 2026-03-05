package service

import (
	"context"
	"fmt"
	"strings"

	"google.golang.org/api/idtoken"
)

// GoogleIdentity represents verified Google identity claims.
type GoogleIdentity struct {
	Subject       string
	Email         string
	EmailVerified bool
	Name          string
	PictureURL    string
	HostedDomain  string
}

// GoogleTokenVerifier verifies Google-issued ID tokens.
type GoogleTokenVerifier interface {
	Enabled() bool
	Verify(ctx context.Context, presentedIDToken string) (*GoogleIdentity, error)
}

// GoogleIDTokenVerifier validates id_token using Google public keys.
type GoogleIDTokenVerifier struct {
	audiences []string
}

func NewGoogleIDTokenVerifier(clientIDs []string) *GoogleIDTokenVerifier {
	seen := map[string]struct{}{}
	normalized := make([]string, 0, len(clientIDs))
	for _, raw := range clientIDs {
		item := strings.TrimSpace(raw)
		if item == "" {
			continue
		}
		if _, ok := seen[item]; ok {
			continue
		}
		seen[item] = struct{}{}
		normalized = append(normalized, item)
	}
	return &GoogleIDTokenVerifier{audiences: normalized}
}

func (v *GoogleIDTokenVerifier) Enabled() bool {
	return len(v.audiences) > 0
}

func (v *GoogleIDTokenVerifier) Verify(ctx context.Context, presentedIDToken string) (*GoogleIdentity, error) {
	if !v.Enabled() {
		return nil, ErrGoogleAuthDisabled
	}
	token := strings.TrimSpace(presentedIDToken)
	if token == "" {
		return nil, ErrInvalidGoogleToken
	}

	var lastErr error
	for _, audience := range v.audiences {
		payload, err := idtoken.Validate(ctx, token, audience)
		if err != nil {
			lastErr = err
			continue
		}

		email, _ := payload.Claims["email"].(string)
		name, _ := payload.Claims["name"].(string)
		pictureURL, _ := payload.Claims["picture"].(string)
		hostedDomain, _ := payload.Claims["hd"].(string)

		return &GoogleIdentity{
			Subject:       strings.TrimSpace(payload.Subject),
			Email:         strings.TrimSpace(email),
			EmailVerified: claimToBool(payload.Claims["email_verified"]),
			Name:          strings.TrimSpace(name),
			PictureURL:    strings.TrimSpace(pictureURL),
			HostedDomain:  strings.TrimSpace(hostedDomain),
		}, nil
	}

	if lastErr != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidGoogleToken, lastErr)
	}
	return nil, ErrInvalidGoogleToken
}

func claimToBool(raw any) bool {
	switch value := raw.(type) {
	case bool:
		return value
	case string:
		return strings.EqualFold(strings.TrimSpace(value), "true")
	default:
		return false
	}
}
