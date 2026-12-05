package handler

import (
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAccountCookieSecureFollowsRequestScheme(t *testing.T) {
	proxyHTTPS := httptest.NewRequest(http.MethodPost, "/api/v1/sessions", nil)
	proxyHTTPS.Header.Set("X-Forwarded-Proto", "https")
	directTLS := httptest.NewRequest(http.MethodPost, "/api/v1/sessions", nil)
	directTLS.TLS = &tls.ConnectionState{}

	cases := []struct {
		name   string
		req    *http.Request
		secure bool
	}{
		{"plain http keeps secure off for local work", httptest.NewRequest(http.MethodPost, "/api/v1/sessions", nil), false},
		{"reverse proxy reports https", proxyHTTPS, true},
		{"direct tls", directTLS, true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			setAccountCookie(rec, tc.req, "token-value", 1800)
			cookies := rec.Result().Cookies()
			if len(cookies) != 1 {
				t.Fatalf("cookies=%d, want 1", len(cookies))
			}
			cookie := cookies[0]
			if cookie.Name != "n3_session" || cookie.Value != "token-value" {
				t.Fatalf("cookie=%q/%q, want n3_session/token-value", cookie.Name, cookie.Value)
			}
			if cookie.Secure != tc.secure {
				t.Fatalf("Secure=%v, want %v", cookie.Secure, tc.secure)
			}
			if !cookie.HttpOnly || cookie.Path != "/api/v1" || cookie.SameSite != http.SameSiteStrictMode {
				t.Fatalf("hardening changed: %+v", cookie)
			}
		})
	}
}

func TestClearAccountCookieCarriesSecureOverHTTPS(t *testing.T) {
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/sessions/current", nil)
	req.Header.Set("X-Forwarded-Proto", "https")
	rec := httptest.NewRecorder()
	clearAccountCookie(rec, req)
	cookies := rec.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("cookies=%d, want 1", len(cookies))
	}
	if cookies[0].Value != "" || cookies[0].MaxAge >= 0 || !cookies[0].Secure {
		t.Fatalf("clear cookie should be empty, expired and Secure: %+v", cookies[0])
	}
}
