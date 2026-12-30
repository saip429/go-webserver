package routes

import (
	"net/http"

	"webserver/controllers"
	"webserver/middleware"
)

// Global references to timegate and contentswap for /api/admin/reset access.
var (
	globalTimeGate   *middleware.TimeGate
	globalContentSwap *middleware.ContentSwap
)

// Register wires up all API groups onto the provided mux.
// staticDir is the path to the top-level static/ directory.
// logger is the request logger middleware (wraps the entire mux in main.go).
func Register(mux *http.ServeMux, staticDir string) {
	params := DefaultCacheParams()

	// --- /api/aws (Cache-Control: public, max-age=60) ---
	NormalCache := middleware.CacheControl(params.NormalCacheMaxAge, 0, 0)
	aws := controllers.NewAWSController(staticDir)
	mux.Handle("/api/aws/test1.html", NormalCache(http.HandlerFunc(aws.ServeTest1HTML)))
	mux.Handle("/api/aws/test2.html", NormalCache(http.HandlerFunc(aws.ServeTest2HTML)))
	mux.Handle("/api/aws/test1.txt", NormalCache(http.HandlerFunc(aws.ServeTest1TXT)))
	mux.Handle("/api/aws/test2.txt", NormalCache(http.HandlerFunc(aws.ServeTest2TXT)))

	// --- /api/cardinfo (Cache-Control: public, max-age=60) ---
	card := controllers.NewCardInfoController(staticDir)
	mux.Handle("/api/cardinfo/test1", NormalCache(http.HandlerFunc(card.ServeTest1)))
	mux.Handle("/api/cardinfo/test2", NormalCache(http.HandlerFunc(card.ServeTest2)))
	mux.Handle("/api/cardinfo/test3", NormalCache(http.HandlerFunc(card.ServeTest3)))

	// --- /api/stale (Cache-Control: public, max-age=100, stale-while-revalidate=60, stale-if-error=60) ---
	CacheServeStale := middleware.CacheControl(
		params.CacheServeStaleMaxAge,
		params.CacheServeStaleWhileRevalidate,
		params.CacheServeStaleIfError,
	)
	stale := controllers.NewStaleController(staticDir)
	mux.Handle("/api/stale/test1", CacheServeStale(http.HandlerFunc(stale.ServeTest1)))
	mux.Handle("/api/stale/test2", CacheServeStale(http.HandlerFunc(stale.ServeTest2)))
	mux.Handle("/api/stale/error", CacheServeStale(http.HandlerFunc(stale.ServeError)))

	// --- /api/prefresh (Cache-Control: public, max-age=100) ---
	prefreshCache := middleware.CacheControl(params.PrefreshCacheMaxAge, 0, 0)
	prefresh := controllers.NewPrefreshController(staticDir)
	mux.Handle("/api/prefresh/test1", prefreshCache(http.HandlerFunc(prefresh.ServeTest1)))
	mux.Handle("/api/prefresh/test2", prefreshCache(http.HandlerFunc(prefresh.ServeTest2)))

	// /api/prefresh/error — TimeGate: 0-TTL/2s → 200 OK, TTL/2-> TTL +10s → 502, then resets.
	// Also applies CacheServeStale middleware.
	globalTimeGate = middleware.NewTimeGate(params.TimeGateTTL, params.ResetOffset)
	mux.Handle("/api/prefresh/error", CacheServeStale(globalTimeGate.Wrap(http.HandlerFunc(prefresh.ServeErrorOK))))

	// /api/prefresh/different.html — ContentSwap (TTL=100s):
	//   Phase 1 (0–90s):   Version A (original)
	//   Phase 2 (90–110s): Version B (refreshed)
	//   > 110s:            Reset → back to Version A
	globalContentSwap = middleware.NewContentSwap(
		params.ContentSwapTTL,
		params.ResetOffset,
		http.HandlerFunc(prefresh.ServeDifferentA),
		http.HandlerFunc(prefresh.ServeDifferentB),
	)
	mux.Handle("/api/prefresh/different.html", prefreshCache(globalContentSwap))

	// --- /api/home (Cache-Control: public, max-age=60) ---
	// Serves the same home page content with minor per-device differences
	// (colour scheme, theme, card aspect-ratio) based on the Referer header.
	// Recognised referer values: "Android", "iOS"; everything else gets the
	// default desktop layout.
	home := controllers.NewHomeController(staticDir)
	mux.Handle("/api/home", NormalCache(http.HandlerFunc(home.ServeHome)))

	// --- /api/nocache (no Cache-Control header) ---
	nocache := controllers.NewNoCacheController(staticDir)
	mux.Handle("/api/nocache/test1", middleware.NoCache(http.HandlerFunc(nocache.ServeTest1)))

	// --- /api/admin/reset — Reset all timegates and content swap timers ---
	// Requires X-Auth: pwd header
	mux.Handle("/api/admin/reset", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handleAdminReset(w, r, params)
	}))

	// --- /health (LB health check, no cache headers) ---
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})
}

// handleAdminReset processes the /api/admin/reset endpoint.
// It requires X-Auth header with the correct password and resets all timegates.
func handleAdminReset(w http.ResponseWriter, r *http.Request, params *CacheParams) {
	// Only allow POST requests
	if r.Method != http.MethodPost {
		http.Error(w, "405 Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	// Check X-Auth header
	authHeader := r.Header.Get("X-Auth")
	if authHeader != params.AdminResetPassword {
		http.Error(w, "401 Unauthorized", http.StatusUnauthorized)
		return
	}

	// Reset all timegates and content swap
	if globalTimeGate != nil {
		globalTimeGate.ResetAll()
	}
	if globalContentSwap != nil {
		globalContentSwap.ResetAll()
	}

	// Return success response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"ok","message":"All timegates and content swap have been reset"}`))
}
