// Package urlnorm normalizes HTTP URLs for storage.
package urlnorm

import (
	"fmt"
	"net/url"
	"strings"
)

// Normalize validates an HTTP(S) URL, upgrades it to HTTPS and removes tracking tags.
func Normalize(input string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(input))
	if err != nil {
		return "", fmt.Errorf("invalid URL: %w", err)
	}
	if (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil || u.Opaque != "" {
		return "", fmt.Errorf("invalid HTTP URL")
	}
	// ParseQuery reports malformed escapes instead of silently dropping parameters.
	if _, err := url.ParseQuery(u.RawQuery); err != nil {
		return "", fmt.Errorf("invalid URL query: %w", err)
	}
	u.Scheme = "https"
	u.Host = strings.ToLower(u.Host)
	u.Fragment = ""
	u.RawFragment = ""
	var kept []string
	for _, part := range strings.Split(u.RawQuery, "&") {
		key, _, _ := strings.Cut(part, "=")
		decoded, _ := url.QueryUnescape(key)
		if !strings.HasPrefix(strings.ToLower(decoded), "utm_") && part != "" {
			kept = append(kept, part)
		}
	}
	u.RawQuery = strings.Join(kept, "&")
	u.ForceQuery = false
	return u.String(), nil
}
