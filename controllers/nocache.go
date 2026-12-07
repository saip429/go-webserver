package controllers

import (
	"net/http"
	"path/filepath"
)

// NoCacheController serves static HTML files without any cache headers.
type NoCacheController struct {
	staticDir string
}

func NewNoCacheController(staticDir string) *NoCacheController {
	return &NoCacheController{staticDir: filepath.Join(staticDir, "nocache")}
}

func (c *NoCacheController) ServeTest1(w http.ResponseWriter, r *http.Request) {
	serveFile(w, r, c.staticDir, "test1.html", "text/html")
}
