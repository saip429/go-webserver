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

// ServeError always returns a 502 Bad Gateway.
func (c *PrefreshController) ServeError(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "502 Bad Gateway", http.StatusBadGateway)
}
