package controllers

import (
	"net/http"
	"path/filepath"
)

// StaleController serves HTML files and exposes an error endpoint for
// testing stale-while-revalidate / stale-if-error behaviour.
type StaleController struct {
	staticDir string
}

func NewStaleController(staticDir string) *StaleController {
	return &StaleController{staticDir: filepath.Join(staticDir, "stale")}
}

func (c *StaleController) ServeTest1(w http.ResponseWriter, r *http.Request) {
	serveFile(w, r, c.staticDir, "test1.html", "text/html")
}

func (c *StaleController) ServeTest2(w http.ResponseWriter, r *http.Request) {
	serveFile(w, r, c.staticDir, "test2.html", "text/html")
}

// ServeError always returns a 500 Internal Server Error.
func (c *StaleController) ServeError(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
}
