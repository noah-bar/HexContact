package cors

import (
	"net/http"
	"slices"
	"strings"
)

const allowedHeaders = "Accept, Accept-Language, Content-Language, Content-Type"

// Wrap applies the configured origin policy and handles contact form preflights.
func Wrap(next http.Handler, origins []string) http.Handler {
	allowAll := slices.Contains(origins, "*")
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Vary", "Origin")

		origin := r.Header.Get("Origin")
		if origin == "" {
			next.ServeHTTP(w, r)
			return
		}

		allowedOrigin := ""
		if allowAll {
			allowedOrigin = "*"
		} else if slices.Contains(origins, origin) {
			allowedOrigin = origin
		}

		method := r.Header.Get("Access-Control-Request-Method")
		if r.Method == http.MethodOptions && method != "" {
			w.Header().Add("Vary", "Access-Control-Request-Method, Access-Control-Request-Headers")
			if allowedOrigin == "" || method != http.MethodPost || !headersAllowed(r.Header.Values("Access-Control-Request-Headers")) {
				http.Error(w, "CORS preflight denied", http.StatusBadRequest)
				return
			}
			w.Header().Set("Access-Control-Allow-Origin", allowedOrigin)
			w.Header().Set("Access-Control-Allow-Methods", http.MethodPost)
			w.Header().Set("Access-Control-Allow-Headers", allowedHeaders)
			w.WriteHeader(http.StatusNoContent)
			return
		}

		if allowedOrigin != "" {
			w.Header().Set("Access-Control-Allow-Origin", allowedOrigin)
		}
		next.ServeHTTP(w, r)
	})
}

func headersAllowed(values []string) bool {
	for _, value := range values {
		for _, header := range strings.Split(value, ",") {
			switch http.CanonicalHeaderKey(strings.TrimSpace(header)) {
			case "Accept", "Accept-Language", "Content-Language", "Content-Type", "":
			default:
				return false
			}
		}
	}
	return true
}
