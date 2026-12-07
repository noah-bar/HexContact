package routes

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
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
		if rec := post("/api/v1/contact", "192.0.2.1", strconv.Itoa(1000+i)); rec.Code != http.StatusBadRequest {
			t.Fatalf("request %d: got status %d, want %d", i+1, rec.Code, http.StatusBadRequest)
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
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil || body["error"] != "Too many requests" {
		t.Errorf("unexpected response: %v, decode error: %v", body, err)
	}

	if rec := post("/api/contact", "192.0.2.2", "1000"); rec.Code != http.StatusBadRequest {
		t.Errorf("other IP: got status %d, want %d", rec.Code, http.StatusBadRequest)
	}
}
