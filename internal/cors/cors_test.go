package cors_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"hex-tech.ch/hex-contact/internal/cors"
)

const (
	allowedOrigin = "https://example.ch"
	otherOrigin   = "https://other.example"
)

func TestWrapForwardsRequests(t *testing.T) {
	tests := []struct {
		name          string
		method        string
		origin        string
		requestMethod string
		origins       []string
		wantOrigin    string
	}{
		{name: "no origin", method: http.MethodPost, origins: []string{"*"}},
		{name: "allowed origin", method: http.MethodPost, origin: allowedOrigin, origins: []string{otherOrigin, allowedOrigin}, wantOrigin: allowedOrigin},
		{name: "unlisted origin", method: http.MethodPost, origin: otherOrigin, origins: []string{allowedOrigin}},
		{name: "empty allowlist", method: http.MethodPost, origin: allowedOrigin},
		{name: "wildcard", method: http.MethodPost, origin: otherOrigin, origins: []string{"*"}, wantOrigin: "*"},
		{name: "options without requested method", method: http.MethodOptions, origin: allowedOrigin, origins: []string{allowedOrigin}, wantOrigin: allowedOrigin},
		{name: "options without origin", method: http.MethodOptions, requestMethod: http.MethodPost, origins: []string{"*"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, "/", nil)
			req.Header.Set("Origin", tt.origin)
			req.Header.Set("Access-Control-Request-Method", tt.requestMethod)
			rec := httptest.NewRecorder()
			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusAccepted)
			})

			cors.Wrap(next, tt.origins).ServeHTTP(rec, req)

			if rec.Code != http.StatusAccepted {
				t.Errorf("status = %d, want downstream status %d", rec.Code, http.StatusAccepted)
			}
			if got := rec.Header().Get("Access-Control-Allow-Origin"); got != tt.wantOrigin {
				t.Errorf("Access-Control-Allow-Origin = %q, want %q", got, tt.wantOrigin)
			}
			if got := strings.Join(rec.Header().Values("Vary"), ", "); got != "Origin" {
				t.Errorf("Vary = %q, want Origin", got)
			}
		})
	}
}

func TestWrapHandlesPreflight(t *testing.T) {
	tests := []struct {
		name       string
		origin     string
		method     string
		headers    []string
		origins    []string
		wantStatus int
		wantOrigin string
	}{
		{
			name: "allowed headers across multiple lines", origin: allowedOrigin, method: http.MethodPost,
			headers: []string{"content-type, ACCEPT-language", "Content-Language, accept"},
			origins: []string{allowedOrigin}, wantStatus: http.StatusNoContent, wantOrigin: allowedOrigin,
		},
		{
			name: "wildcard without requested headers", origin: otherOrigin, method: http.MethodPost,
			origins: []string{"*"}, wantStatus: http.StatusNoContent, wantOrigin: "*",
		},
		{
			name: "unlisted origin", origin: otherOrigin, method: http.MethodPost,
			origins: []string{allowedOrigin}, wantStatus: http.StatusBadRequest,
		},
		{
			name: "unsupported method", origin: allowedOrigin, method: http.MethodGet,
			origins: []string{allowedOrigin}, wantStatus: http.StatusBadRequest,
		},
		{
			name: "unsupported header on second line", origin: allowedOrigin, method: http.MethodPost,
			headers: []string{"content-type", "authorization"},
			origins: []string{allowedOrigin}, wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodOptions, "/", nil)
			req.Header.Set("Origin", tt.origin)
			req.Header.Set("Access-Control-Request-Method", tt.method)
			for _, header := range tt.headers {
				req.Header.Add("Access-Control-Request-Headers", header)
			}
			rec := httptest.NewRecorder()
			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				t.Fatal("preflight reached downstream handler")
			})

			cors.Wrap(next, tt.origins).ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if got := rec.Header().Get("Access-Control-Allow-Origin"); got != tt.wantOrigin {
				t.Errorf("Access-Control-Allow-Origin = %q, want %q", got, tt.wantOrigin)
			}
			const wantVary = "Origin, Access-Control-Request-Method, Access-Control-Request-Headers"
			if got := strings.Join(rec.Header().Values("Vary"), ", "); got != wantVary {
				t.Errorf("Vary = %q, want %q", got, wantVary)
			}

			wantMethod, wantHeaders := "", ""
			if tt.wantStatus == http.StatusNoContent {
				wantMethod = http.MethodPost
				wantHeaders = "Accept, Accept-Language, Content-Language, Content-Type"
				if rec.Body.Len() != 0 {
					t.Errorf("expected an empty preflight response, got %q", rec.Body.String())
				}
			}
			if got := rec.Header().Get("Access-Control-Allow-Methods"); got != wantMethod {
				t.Errorf("Access-Control-Allow-Methods = %q, want %q", got, wantMethod)
			}
			if got := rec.Header().Get("Access-Control-Allow-Headers"); got != wantHeaders {
				t.Errorf("Access-Control-Allow-Headers = %q, want %q", got, wantHeaders)
			}
		})
	}
}
