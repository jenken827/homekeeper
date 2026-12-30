package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOIDCRoutesExposeAPIClientPaths(t *testing.T) {
	mux := http.NewServeMux()
	oidcRoute(mux)
	for _, tc := range []struct {
		method string
		path   string
	}{
		{http.MethodPost, "/api/auth/oidc/start"},
		{http.MethodGet, "/api/auth/oidc/poll"},
		{http.MethodGet, "/auth/oidc/start"},
		{http.MethodGet, "/auth/oidc/poll"},
		{http.MethodGet, "/auth/oidc/callback"},
	} {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		_, pattern := mux.Handler(req)
		if pattern == "" {
			t.Errorf("%s %s is not registered", tc.method, tc.path)
		}
	}
}
