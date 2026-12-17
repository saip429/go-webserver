package controllers

import (
	"net/http"
	"path/filepath"
	"strings"
)

// HomeController serves the home page with minor per-device differences.
// The Referer header is inspected: values containing "Android" or "iOS"
// select a device-specific variant (different colour scheme, theme, and
// card aspect-ratio). All other referers receive the default desktop layout.
//
// A Vary: Referer header is set so that intermediate caches keep separate
// entries for each variant.
type HomeController struct {
	staticDir string
}

func NewHomeController(staticDir string) *HomeController {
	return &HomeController{staticDir: filepath.Join(staticDir, "home")}
}

// ServeHome inspects the Referer header and serves the matching variant.
func (c *HomeController) ServeHome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Vary", "Referer")

	referer := r.Header.Get("Referer")
	lower := strings.ToLower(referer)

	switch {
	case strings.Contains(lower, "android"):
		serveFile(w, r, c.staticDir, "android.html")
	case strings.Contains(lower, "ios"):
		serveFile(w, r, c.staticDir, "ios.html")
	default:
		serveFile(w, r, c.staticDir, "default.html")
	}
}
