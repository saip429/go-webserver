package middleware

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// TimeGate tracks per-client timers using the X-Forwarded-For header.
//
// Phase 1 (0–30s from first request): passes through to the wrapped handler (200).
// Phase 2 (TTL/2 – TTL+resetOffset): returns 502 Bad Gateway directly.
// After TTL+resetOffset the timer resets and the next request starts Phase 1 again.
type TimeGate struct {
	mu      sync.RWMutex
	clients map[string]time.Time

	okWindow    time.Duration // Phase 1 length
	errorWindow time.Duration // Phase 2 length (measured from start, not from okWindow end)
}

// NewTimeGate returns a TimeGate with a TTL/2 OK window.
// The error window extends from TTL/2 to TTL+resetOffset, after which
// the per-client timer resets and the next request starts Phase 1 again.
func NewTimeGate(TTL, resetOffset time.Duration) *TimeGate {
	return &TimeGate{
		clients:     make(map[string]time.Time),
		okWindow:    TTL / 2,
		errorWindow: TTL + resetOffset,
	}
}

// Wrap returns an http.Handler that applies the time-gate logic before next.
func (tg *TimeGate) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		clientIP := tg.clientIP(r)
		now := time.Now()

		tg.mu.RLock()
		start, exists := tg.clients[clientIP]
		tg.mu.RUnlock()

		elapsed := now.Sub(start)

		// New client, or timer expired (>TTL + resetOffset) → start a fresh Phase 1.
		if !exists || elapsed > tg.errorWindow {
			tg.mu.Lock()
			tg.clients[clientIP] = now
			tg.mu.Unlock()
			// Phase 1 → pass through to handler (200 OK content).
			next.ServeHTTP(w, r)
			return
		}

		// Phase 1: within the first TTL/2s → 200 OK.
		if elapsed <= tg.okWindow {
			next.ServeHTTP(w, r)
			return
		}

		// Phase 2: TTL/2 – (TTL + resetOffset) → 502.
		http.Error(w, "502 Bad Gateway", http.StatusBadGateway)
	})
}

// ResetAll clears all client timers (used by /api/admin/reset).
func (tg *TimeGate) ResetAll() {
	tg.mu.Lock()
	defer tg.mu.Unlock()
	tg.clients = make(map[string]time.Time)
}

// clientIP extracts the client IP from X-Forwarded-For (first entry),
// falling back to RemoteAddr.
func (tg *TimeGate) clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		// X-Forwarded-For can be "client, proxy1, proxy2" – take the first.
		ip := strings.TrimSpace(strings.SplitN(xff, ",", 2)[0])
		if ip != "" {
			return ip
		}
	}
	// Strip port from RemoteAddr.
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
