package service

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"strings"
	"time"
)

func sanitizeOutboundURL(raw string, allowHTTP bool) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", fmt.Errorf("url is required")
	}

	parsed, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("parse url: %w", err)
	}
	if !parsed.IsAbs() {
		return "", fmt.Errorf("url must be absolute")
	}

	scheme := strings.ToLower(strings.TrimSpace(parsed.Scheme))
	if scheme != "https" && (!allowHTTP || scheme != "http") {
		return "", fmt.Errorf("unsupported scheme %q", scheme)
	}

	host := strings.ToLower(strings.TrimSpace(parsed.Hostname()))
	if host == "" {
		return "", fmt.Errorf("missing hostname")
	}
	if host == "localhost" || strings.HasSuffix(host, ".localhost") || strings.HasSuffix(host, ".local") {
		return "", fmt.Errorf("private hostnames are not allowed")
	}

	if ip := net.ParseIP(host); ip != nil {
		if !isPublicIP(ip) {
			return "", fmt.Errorf("private IP is not allowed")
		}
		return parsed.String(), nil
	}

	// Resolve hostname and reject private/link-local address targets.
	lookupCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	ips, err := net.DefaultResolver.LookupIPAddr(lookupCtx, host)
	if err == nil {
		for _, resolved := range ips {
			if !isPublicIP(resolved.IP) {
				return "", fmt.Errorf("hostname resolves to private IP")
			}
		}
	}

	return parsed.String(), nil
}

func isPublicIP(ip net.IP) bool {
	if ip == nil {
		return false
	}
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsMulticast() || ip.IsUnspecified() {
		return false
	}
	if ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() {
		return false
	}
	return true
}
