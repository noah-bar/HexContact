package ratelimit

import (
	"testing"
	"time"
)

func TestLimiterResetsWindow(t *testing.T) {
	const window = 30 * time.Second
	l := &limiter{limit: 2, window: window, clients: make(map[string]requestWindow)}
	now := time.Now()
	for range l.limit {
		if wait := l.retryAfter("192.0.2.1", now); wait != 0 {
			t.Fatalf("request was limited for %s", wait)
		}
	}
	if wait := l.retryAfter("192.0.2.1", now.Add(10*time.Second)); wait != 20*time.Second {
		t.Errorf("wait = %s, want 20s", wait)
	}
	if wait := l.retryAfter("192.0.2.1", now.Add(window)); wait != 0 {
		t.Errorf("request at start of new window was limited for %s", wait)
	}
}

func TestLimiterConcurrentRequests(t *testing.T) {
	l := &limiter{limit: 5, window: time.Minute, clients: make(map[string]requestWindow)}
	now := time.Now()
	requests := 2 * l.limit
	results := make(chan time.Duration, requests)

	for range requests {
		go func() {
			results <- l.retryAfter("192.0.2.1", now)
		}()
	}

	allowed := 0
	for range requests {
		if <-results == 0 {
			allowed++
		}
	}
	if allowed != l.limit {
		t.Errorf("allowed %d requests, want %d", allowed, l.limit)
	}
}
