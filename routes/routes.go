package routes

import (
	"net/http"
	"time"

	"webserver/controllers"
	"webserver/middleware"
)

// Register wires up all API groups onto the provided mux.
// staticDir is the path to the top-level static/ directory.
// logger is the request logger middleware (wraps the entire mux in main.go).
func Register(mux *http.ServeMux, staticDir string) {
	// --- /api/aws (Cache-Control: public, max-age=60) ---
	NormalCache := middleware.CacheControl(60, 0, 0)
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
	CacheServeStale := middleware.CacheControl(100, 60, 60)
	stale := controllers.NewStaleController(staticDir)
	mux.Handle("/api/stale/test1", CacheServeStale(http.HandlerFunc(stale.ServeTest1)))
	mux.Handle("/api/stale/test2", CacheServeStale(http.HandlerFunc(stale.ServeTest2)))
	mux.Handle("/api/stale/error", CacheServeStale(http.HandlerFunc(stale.ServeError)))

	// --- /api/prefresh (Cache-Control: public, max-age=100) ---
	prefreshCache := middleware.CacheControl(100, 0, 0)
	prefresh := controllers.NewPrefreshController(staticDir)
	mux.Handle("/api/prefresh/test1", prefreshCache(http.HandlerFunc(prefresh.ServeTest1)))
	mux.Handle("/api/prefresh/test2", prefreshCache(http.HandlerFunc(prefresh.ServeTest2)))

	// /api/prefresh/error — TimeGate: 0-TTL/2s → 200 OK, TTL/2-> TTL +10s → 502, then resets.
	timegate := middleware.NewTimeGate(200 * time.Second)
	mux.Handle("/api/prefresh/error", prefreshCache(timegate.Wrap(http.HandlerFunc(prefresh.ServeErrorOK))))

	// /api/prefresh/different.html — ContentSwap (TTL=100s):
	//   Phase 1 (0–90s):   Version A (original)
	//   Phase 2 (90–110s): Version B (refreshed)
	//   > 110s:            Reset → back to Version A
	swap := middleware.NewContentSwap(
		100*time.Second,
		http.HandlerFunc(prefresh.ServeDifferentA),
		http.HandlerFunc(prefresh.ServeDifferentB),
	)
	mux.Handle("/api/prefresh/different.html", prefreshCache(swap))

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

	// --- /health (LB health check, no cache headers) ---
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})
}
