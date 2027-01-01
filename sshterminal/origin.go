package sshterminal

import (
	"net/http"
	"net/url"
	"strings"
)

// CheckOrigin enforces strict same-origin matching for WebSocket upgrades.
// It rejects missing, malformed, or cross-origin Origin headers.
func CheckOrigin(r *http.Request, appURL string) bool {
	originHeader := strings.TrimSpace(r.Header.Get("Origin"))
	if originHeader == "" || strings.EqualFold(originHeader, "null") {
		return false
	}
	origin, err := url.Parse(originHeader)
	if err != nil || origin.Scheme == "" || origin.Host == "" {
		return false
	}

	if appURL != "" {
		if parsedApp, err := url.Parse(appURL); err == nil && parsedApp.Scheme != "" && parsedApp.Host != "" {
			if sameOrigin(origin, parsedApp.Scheme, parsedApp.Host) {
				return true
			}
		}
	}

	if r.Host != "" {
		reqScheme := requestScheme(r)
		if sameOrigin(origin, reqScheme, r.Host) {
			return true
		}
	}

	return false
}

func requestScheme(r *http.Request) string {
	if proto := strings.TrimSpace(r.Header.Get("X-Forwarded-Proto")); proto != "" {
		if i := strings.IndexByte(proto, ','); i >= 0 {
			proto = strings.TrimSpace(proto[:i])
		}
		return strings.ToLower(proto)
	}
	if r.TLS != nil {
		return "https"
	}
	return "http"
}

func sameOrigin(origin *url.URL, scheme, host string) bool {
	return strings.EqualFold(origin.Scheme, scheme) && strings.EqualFold(origin.Host, host)
}
