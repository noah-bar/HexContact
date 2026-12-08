package routes

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"hex-tech.ch/hex-contact/internal/clientip"
	"hex-tech.ch/hex-contact/internal/cors"
)

func TestContactRouteRateLimit(t *testing.T) {
	mux := http.NewServeMux()
	RegisterRoutes(mux, Deps{})

	post := func(path, ip, port string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader("{}"))
		req.RemoteAddr = ip + ":" + port
		req.Header.Set("X-Forwarded-For", "203.0.113.10")
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		return rec
	}

	for i := range 5 {
		if rec := post("/api/v1/contact", "192.0.2.1", strconv.Itoa(1000+i)); rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("request %d: got status %d, want %d", i+1, rec.Code, http.StatusUnprocessableEntity)
		}
	}

	rec := post("/api/contact", "192.0.2.1", "2000")
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("got status %d, want %d", rec.Code, http.StatusTooManyRequests)
	}
	retryAfter, err := strconv.Atoi(rec.Header().Get("Retry-After"))
	if err != nil || retryAfter < 1 || retryAfter > 60 {
		t.Errorf("invalid Retry-After: %q", rec.Header().Get("Retry-After"))
	}
	var body map[string]string
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil || body["code"] != "too_many_requests" || body["error"] != "Too many requests" {
		t.Errorf("unexpected response: %v, decode error: %v", body, err)
	}

	if rec := post("/api/contact", "192.0.2.2", "1000"); rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("other IP: got status %d, want %d", rec.Code, http.StatusUnprocessableEntity)
	}
}

func TestContactCORS(t *testing.T) {
	const allowedOrigin = "https://example.ch"
	mux := http.NewServeMux()
	RegisterRoutes(mux, Deps{})
	handler := cors.Wrap(mux, []string{allowedOrigin})

	request := func(method, origin, requestedHeaders string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, "/api/v1/contact", strings.NewReader("{}"))
		req.Header.Set("Origin", origin)
		if method == http.MethodOptions {
			req.Header.Set("Access-Control-Request-Method", http.MethodPost)
			req.Header.Set("Access-Control-Request-Headers", requestedHeaders)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}

	preflight := request(http.MethodOptions, allowedOrigin, "content-type, accept-language")
	if preflight.Code != http.StatusNoContent || preflight.Header().Get("Access-Control-Allow-Origin") != allowedOrigin ||
		preflight.Header().Get("Access-Control-Allow-Methods") != http.MethodPost {
		t.Fatalf("unexpected preflight response: %d %v", preflight.Code, preflight.Header())
	}

	for _, rec := range []*httptest.ResponseRecorder{
		request(http.MethodOptions, "https://other.example", "content-type"),
		request(http.MethodOptions, allowedOrigin, "authorization"),
	} {
		if rec.Code != http.StatusBadRequest || rec.Header().Get("Access-Control-Allow-Origin") != "" {
			t.Errorf("preflight should be denied: %d %v", rec.Code, rec.Header())
		}
	}

	for range 5 {
		rec := request(http.MethodPost, allowedOrigin, "")
		if rec.Code != http.StatusUnprocessableEntity || rec.Header().Get("Access-Control-Allow-Origin") != allowedOrigin {
			t.Fatalf("unexpected contact response: %d %v", rec.Code, rec.Header())
		}
	}
	rec := request(http.MethodPost, allowedOrigin, "")
	if rec.Code != http.StatusTooManyRequests || rec.Header().Get("Access-Control-Allow-Origin") != allowedOrigin {
		t.Errorf("unexpected rate limit response: %d %v", rec.Code, rec.Header())
	}
}

func TestContactRouteRateLimitBehindProxy(t *testing.T) {
	resolver, err := clientip.NewResolver([]string{"127.0.0.1"})
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	RegisterRoutes(mux, Deps{ClientIP: resolver})

	post := func(clientIP string) int {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/contact", strings.NewReader("{}"))
		req.RemoteAddr = "127.0.0.1:4000"
		req.Header.Set("X-Forwarded-For", clientIP)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		return rec.Code
	}

	for i := range 5 {
		if code := post("203.0.113.10"); code != http.StatusUnprocessableEntity {
			t.Fatalf("request %d: got status %d, want %d", i+1, code, http.StatusUnprocessableEntity)
		}
	}
	if code := post("203.0.113.10"); code != http.StatusTooManyRequests {
		t.Errorf("got status %d, want %d", code, http.StatusTooManyRequests)
	}
	if code := post("203.0.113.11"); code != http.StatusUnprocessableEntity {
		t.Errorf("other client: got status %d, want %d", code, http.StatusUnprocessableEntity)
	}
}
