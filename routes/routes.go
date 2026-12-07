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
	// --- /api/aws (Cache-Control: max-age=3600) ---
	aws := controllers.NewAWSController(staticDir)
	mux.Handle("/api/aws/test1.html", middleware.CacheControl(http.HandlerFunc(aws.ServeTest1HTML)))
	mux.Handle("/api/aws/test2.html", middleware.CacheControl(http.HandlerFunc(aws.ServeTest2HTML)))
	mux.Handle("/api/aws/test1.txt", middleware.CacheControl(http.HandlerFunc(aws.ServeTest1TXT)))
	mux.Handle("/api/aws/test2.txt", middleware.CacheControl(http.HandlerFunc(aws.ServeTest2TXT)))

	// --- /api/cardinfo (Cache-Control: max-age=3600) ---
	card := controllers.NewCardInfoController(staticDir)
	mux.Handle("/api/cardinfo/test1", middleware.CacheControl(http.HandlerFunc(card.ServeTest1)))
	mux.Handle("/api/cardinfo/test2", middleware.CacheControl(http.HandlerFunc(card.ServeTest2)))
	mux.Handle("/api/cardinfo/test3", middleware.CacheControl(http.HandlerFunc(card.ServeTest3)))

	// --- /api/stale (Cache-Control: max-age=60, stale-while-revalidate=60, stale-if-error=60) ---
	stale := controllers.NewStaleController(staticDir)
	mux.Handle("/api/stale/test1", middleware.StaleHeaders(http.HandlerFunc(stale.ServeTest1)))
	mux.Handle("/api/stale/test2", middleware.StaleHeaders(http.HandlerFunc(stale.ServeTest2)))
	mux.Handle("/api/stale/error", middleware.StaleHeaders(http.HandlerFunc(stale.ServeError)))

	// --- /api/prefresh (Cache-Control: max-age=100) ---
	prefreshCache := middleware.CacheControlWithTTL(100)
	prefresh := controllers.NewPrefreshController(staticDir)
	mux.Handle("/api/prefresh/test1", prefreshCache(http.HandlerFunc(prefresh.ServeTest1)))
	mux.Handle("/api/prefresh/test2", prefreshCache(http.HandlerFunc(prefresh.ServeTest2)))

	// /api/prefresh/error — TimeGate: 0-30s → 200 OK, 30-110s → 502, then resets.
	timegate := middleware.NewTimeGate()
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

	// --- /api/nocache (no Cache-Control header) ---
	nocache := controllers.NewNoCacheController(staticDir)
	mux.Handle("/api/nocache/test1", middleware.NoCache(http.HandlerFunc(nocache.ServeTest1)))

	// --- /health (LB health check, no cache headers) ---
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})
}
