package handler

import "testing"

func TestRouteTemplateKeepsReadableRouteNames(t *testing.T) {
	cases := map[string]string{
		"/api/v1/teacher/volunteer-overview":                "/api/v1/teacher/volunteer-overview",
		"/api/v1/teacher/audit-events":                      "/api/v1/teacher/audit-events",
		"/api/v1/student-volunteer-system/me":               "/api/v1/student-volunteer-system/me",
		"/api/v1/teacher/volunteer-overview/a1f88909d0a1e6049a5a1afba9c4b68b":   "/api/v1/teacher/volunteer-overview/{id}",
		"/api/v1/accounts/a2c1005a131fa3aadd2335ab41ebbe4c": "/api/v1/accounts/{id}",
		"/api/v1/synthetic-accounts/acct-demo01":            "/api/v1/synthetic-accounts/{id}",
	}
	for input, want := range cases {
		if got := routeTemplate(input); got != want {
			t.Fatalf("routeTemplate(%q) = %q, want %q", input, got, want)
		}
	}
}
