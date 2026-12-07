package controllers

import (
	"net/http"
	"path/filepath"
)

// PrefreshController serves static HTML files and exposes an error endpoint.
type PrefreshController struct {
	staticDir string
}

func NewPrefreshController(staticDir string) *PrefreshController {
	return &PrefreshController{staticDir: filepath.Join(staticDir, "prefresh")}
}

func (c *PrefreshController) ServeTest1(w http.ResponseWriter, r *http.Request) {
	serveFile(w, r, c.staticDir, "test1.html", "text/html")
}

func (c *PrefreshController) ServeTest2(w http.ResponseWriter, r *http.Request) {
	serveFile(w, r, c.staticDir, "test2.html", "text/html")
}

// ServeErrorOK is the Phase 1 handler — returns 200 OK with HTML content.
// The TimeGate middleware decides whether this handler is called (Phase 1) or
// a 502 is returned directly (Phase 2).
func (c *PrefreshController) ServeErrorOK(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(`<!DOCTYPE html>
<html><head><title>Prefresh Status</title></head>
<body><h1>Prefresh Error Endpoint</h1><p>Status: OK (Phase 1 — service healthy)</p></body>
</html>`))
}

// ServeDifferentA serves Version A (original) of the content-swap page.
func (c *PrefreshController) ServeDifferentA(w http.ResponseWriter, r *http.Request) {
	serveFile(w, r, c.staticDir, "different_a.html", "text/html")
}

// ServeDifferentB serves Version B (refreshed) of the content-swap page.
func (c *PrefreshController) ServeDifferentB(w http.ResponseWriter, r *http.Request) {
	serveFile(w, r, c.staticDir, "different_b.html", "text/html")
}
