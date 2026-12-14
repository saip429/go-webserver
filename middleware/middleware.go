package middleware

import (
	"fmt"
	"net/http"
)

// CORS sets permissive cross-origin headers on every response and handles
// preflight OPTIONS requests.
func CORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Forwarded-For")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// CacheControl returns middleware that sets a Cache-Control header.
// maxAge is required (seconds). staleWhileRevalidate and staleIfError are
// optional — pass 0 to omit either directive.
//
// The header value is computed once when the middleware is created, not on
// every request.
//
// Examples:
//
//	CacheControl(60, 0, 0)       → "public, max-age=60"
//	CacheControl(60, 60, 60)     → "public, max-age=60, stale-while-revalidate=60, stale-if-error=60"
//	CacheControl(30, 60, 40)     → "public, max-age=30, stale-while-revalidate=60, stale-if-error=40"
func CacheControl(maxAge, staleWhileRevalidate, staleIfError int) func(http.Handler) http.Handler {
	value := fmt.Sprintf("public, max-age=%d", maxAge)
	if staleWhileRevalidate > 0 {
		value += fmt.Sprintf(", stale-while-revalidate=%d", staleWhileRevalidate)
	}
	if staleIfError > 0 {
		value += fmt.Sprintf(", stale-if-error=%d", staleIfError)
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", value)
			next.ServeHTTP(w, r)
		})
	}
}

// NoCache ensures no Cache-Control header is set (removes any that may have
// been added upstream).
func NoCache(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Del("Cache-Control")
		next.ServeHTTP(w, r)
	})
}
