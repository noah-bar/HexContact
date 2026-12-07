package ratelimit

import (
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"

	"hex-tech.ch/hex-contact/internal/helpers"
)

type requestWindow struct {
	count   int
	resetAt time.Time
}

type limiter struct {
	limit     int
	window    time.Duration
	mu        sync.Mutex
	clients   map[string]requestWindow
	nextSweep time.Time
}

// retryAfter records a request and returns the wait time if the IP is over its limit.
func (l *limiter) retryAfter(ip string, now time.Time) time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()

	if !now.Before(l.nextSweep) {
		for ip, window := range l.clients {
			if !now.Before(window.resetAt) {
				delete(l.clients, ip)
			}
		}
		l.nextSweep = now.Add(l.window)
	}

	window := l.clients[ip]
	if !now.Before(window.resetAt) {
		window = requestWindow{resetAt: now.Add(l.window)}
	}
	if window.count >= l.limit {
		return window.resetAt.Sub(now)
	}

	window.count++
	l.clients[ip] = window
	return 0
}

// Wrap limits requests per remote IP over the given window.
func Wrap(next http.Handler, limit int, window time.Duration) http.Handler {
	l := &limiter{limit: limit, window: window, clients: make(map[string]requestWindow)}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			ip = r.RemoteAddr
		}

		if wait := l.retryAfter(ip, time.Now()); wait > 0 {
			seconds := int((wait + time.Second - 1) / time.Second)
			w.Header().Set("Retry-After", strconv.Itoa(seconds))
			helpers.WriteJSON(w, map[string]string{"error": "Too many requests"}, http.StatusTooManyRequests)
			return
		}

		next.ServeHTTP(w, r)
	})
}
