package middleware

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// ContentSwap serves two different handlers based on a per-client timer.
//
// Per client (identified by X-Forwarded-For IP):
//
//	Phase 1:  0  →  90% of TTL   →  handlerA  (original content)
//	Phase 2:  90% of TTL  →  TTL + 10s  →  handlerB  (changed content)
//	Reset:    > TTL + resetOffset  →  client state cleared, next request starts Phase 1
type ContentSwap struct {
	mu       sync.RWMutex
	clients  map[string]time.Time
	handlerA http.Handler
	handlerB http.Handler

	swapAt  time.Duration // 90% of TTL
	resetAt time.Duration // TTL + 10s
}

// NewContentSwap creates a ContentSwap middleware.
// ttl is the cache TTL (e.g. 100s). The swap point is computed as 0.9*ttl and
// the reset point as ttl+resetOffset.
func NewContentSwap(ttl, resetOffset time.Duration, handlerA, handlerB http.Handler) *ContentSwap {
	return &ContentSwap{
		clients:  make(map[string]time.Time),
		handlerA: handlerA,
		handlerB: handlerB,
		swapAt:   time.Duration(float64(ttl) * 0.9),
		resetAt:  ttl + resetOffset,
	}
}

// ServeHTTP implements http.Handler.
func (cs *ContentSwap) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	clientIP := cs.extractIP(r)
	now := time.Now()

	cs.mu.RLock()
	start, exists := cs.clients[clientIP]
	cs.mu.RUnlock()

	elapsed := now.Sub(start)

	// New client or timer expired → start a fresh Phase 1.
	if !exists || elapsed > cs.resetAt {
		cs.mu.Lock()
		cs.clients[clientIP] = now
		cs.mu.Unlock()
		cs.handlerA.ServeHTTP(w, r)
		return
	}

	// Phase 1: within 90% of TTL → Version A.
	if elapsed < cs.swapAt {
		cs.handlerA.ServeHTTP(w, r)
		return
	}

	// Phase 2: 90% TTL to TTL+10s → Version B.
	cs.handlerB.ServeHTTP(w, r)
}

// ResetAll clears all client timers (used by /api/admin/reset).
func (cs *ContentSwap) ResetAll() {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	cs.clients = make(map[string]time.Time)
}

func (cs *ContentSwap) extractIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		ip := strings.TrimSpace(strings.SplitN(xff, ",", 2)[0])
		if ip != "" {
			return ip
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
