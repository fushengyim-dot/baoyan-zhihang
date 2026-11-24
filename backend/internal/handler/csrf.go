package handler

import (
	"net/http"
	"net/url"
	"strings"
)

// WithSameOrigin rejects state-changing API requests whose Origin header names
// another host. Cookie sessions rely on SameSite=Lax; the Origin check closes
// the remaining cross-site form posts that omit SameSite enforcement.
func WithSameOrigin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/api/v1/") {
			next.ServeHTTP(w, r)
			return
		}
		switch r.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			next.ServeHTTP(w, r)
			return
		}
		if origin := strings.TrimSpace(r.Header.Get("Origin")); origin != "" {
			parsed, err := url.Parse(origin)
			if err != nil || !strings.EqualFold(parsed.Host, r.Host) {
				n3JSON(w, http.StatusForbidden, "FORBIDDEN", nil)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
