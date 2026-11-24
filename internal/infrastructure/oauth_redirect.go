package infrastructure

import (
	"fmt"
	"net"
	"net/url"
	"strings"
)

type redirectAllowlist struct {
	origins map[string]bool
}

func newRedirectAllowlist(entries []string) (*redirectAllowlist, error) {
	a := &redirectAllowlist{origins: make(map[string]bool)}
	for _, entry := range entries {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		u, err := url.Parse(entry)
		if err != nil || u.Scheme == "" || u.Host == "" || (u.Path != "" && u.Path != "/") ||
			u.RawQuery != "" || u.Fragment != "" || u.User != nil {
			return nil, fmt.Errorf("invalid OAuth redirect allowlist entry %q: expected an origin like https://example.com", entry)
		}
		a.origins[origin(u)] = true
	}
	return a, nil
}

func (a *redirectAllowlist) allowed(rawURI string) bool {
	u, err := url.Parse(rawURI)
	if err != nil || !u.IsAbs() || u.Host == "" || u.User != nil || u.Fragment != "" {
		return false
	}
	if strings.EqualFold(u.Scheme, "http") && isLoopbackHost(u.Hostname()) {
		return true
	}
	return a.origins[origin(u)]
}

func origin(u *url.URL) string {
	return strings.ToLower(u.Scheme) + "://" + strings.ToLower(u.Host)
}

func isLoopbackHost(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func redirectHost(rawURI string) string {
	if u, err := url.Parse(rawURI); err == nil {
		return u.Host
	}
	return ""
}
