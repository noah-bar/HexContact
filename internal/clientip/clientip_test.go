package clientip

import (
	"net/http/httptest"
	"testing"
)

func TestResolverIP(t *testing.T) {
	r, err := NewResolver([]string{"127.0.0.1", "172.16.0.0/12"})
	if err != nil {
		t.Fatalf("NewResolver: %v", err)
	}

	tests := []struct {
		name   string
		remote string
		xff    []string
		want   string
	}{
		{"direct client ignores header", "203.0.113.5:1234", []string{"198.51.100.1"}, "203.0.113.5"},
		{"trusted proxy without header", "127.0.0.1:1234", nil, "127.0.0.1"},
		{"trusted proxy uses header", "127.0.0.1:1234", []string{"198.51.100.1"}, "198.51.100.1"},
		{"spoofed left entries are ignored", "127.0.0.1:1234", []string{"1.2.3.4, 198.51.100.1"}, "198.51.100.1"},
		{"chained trusted proxies are skipped", "172.17.0.1:1234", []string{"198.51.100.1, 172.18.0.2"}, "198.51.100.1"},
		{"multiple header lines", "127.0.0.1:1234", []string{"1.2.3.4", "198.51.100.1"}, "198.51.100.1"},
		{"malformed header stops at last trusted hop", "127.0.0.1:1234", []string{"garbage"}, "127.0.0.1"},
		{"ipv4-mapped ipv6 remote", "[::ffff:127.0.0.1]:1234", []string{"198.51.100.1"}, "198.51.100.1"},
		{"ipv6 client", "127.0.0.1:1234", []string{"2001:db8::1"}, "2001:db8::1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("POST", "/", nil)
			req.RemoteAddr = tt.remote
			for _, v := range tt.xff {
				req.Header.Add("X-Forwarded-For", v)
			}
			if got := r.IP(req); got != tt.want {
				t.Errorf("IP = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestResolverWithoutTrustedProxies(t *testing.T) {
	r, err := NewResolver(nil)
	if err != nil {
		t.Fatalf("NewResolver: %v", err)
	}
	req := httptest.NewRequest("POST", "/", nil)
	req.RemoteAddr = "127.0.0.1:1234"
	req.Header.Set("X-Forwarded-For", "198.51.100.1")
	if got := r.IP(req); got != "127.0.0.1" {
		t.Errorf("IP = %q, want 127.0.0.1", got)
	}
}

func TestNewResolverInvalid(t *testing.T) {
	for _, value := range []string{"not-an-ip", "10.0.0.0/99"} {
		if _, err := NewResolver([]string{value}); err == nil {
			t.Errorf("NewResolver(%q): want error", value)
		}
	}
}
