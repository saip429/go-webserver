package routes

import "time"

// CacheParams holds all configurable cache control parameters.
type CacheParams struct {
	// NormalCache: public, max-age=60 (for /api/aws, /api/cardinfo, /api/home)
	NormalCacheMaxAge int

	// PrefreshCache: public, max-age=100 (for /api/prefresh/test*)
	PrefreshCacheMaxAge int

	// CacheServeStale: public, max-age=100, stale-while-revalidate=60, stale-if-error=60
	// (for /api/stale/*, /api/prefresh/error)
	CacheServeStaleMaxAge          int
	CacheServeStaleWhileRevalidate int
	CacheServeStaleIfError         int

	// TimeGateTTL: total cycle duration for /api/prefresh/error timegate
	// Phase 1: 0 → TTL/2 (200 OK)
	// Phase 2: TTL/2 → TTL+ResetOffset (502 Bad Gateway)
	// After TTL+ResetOffset, timer resets
	TimeGateTTL time.Duration

	// ContentSwapTTL: total cycle duration for /api/prefresh/different.html
	// Phase 1: 0 → 90% of TTL (Version A)
	// Phase 2: 90% of TTL → TTL+ResetOffset (Version B)
	// After TTL+ResetOffset, timer resets
	ContentSwapTTL time.Duration

	// ResetOffset: duration added to TTL to determine when the timegate
	// and content-swap per-client timers reset back to Phase 1.
	// Must outlast max-age + stale-if-error for 5XX to be visible
	// through a CDN that honours stale-if-error.
	ResetOffset time.Duration

	// AdminResetPassword: X-Auth header value required to call /api/admin/reset
	AdminResetPassword string
}

// DefaultCacheParams returns the default cache configuration.
func DefaultCacheParams() *CacheParams {
	return &CacheParams{
		NormalCacheMaxAge:              60,
		PrefreshCacheMaxAge:            300,
		CacheServeStaleMaxAge:          300,
		CacheServeStaleWhileRevalidate: 60,
		CacheServeStaleIfError:         60,
		TimeGateTTL:                    300 * time.Second,
		ContentSwapTTL:                 300 * time.Second,
		ResetOffset:                    10 * time.Second,
		AdminResetPassword:             "pwd",
	}
}
