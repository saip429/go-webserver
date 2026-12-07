package controllers

import (
	"net/http"
	"path/filepath"
)

// CardInfoController serves static HTML files that contain unmasked
// sensitive information (SSN, credit card numbers) for testing purposes.
type CardInfoController struct {
	staticDir string
}

func NewCardInfoController(staticDir string) *CardInfoController {
	return &CardInfoController{staticDir: filepath.Join(staticDir, "cardinfo")}
}

func (c *CardInfoController) ServeTest1(w http.ResponseWriter, r *http.Request) {
	serveFile(w, r, c.staticDir, "test1.html", "text/html")
}

func (c *CardInfoController) ServeTest2(w http.ResponseWriter, r *http.Request) {
	serveFile(w, r, c.staticDir, "test2.html", "text/html")
}

func (c *CardInfoController) ServeTest3(w http.ResponseWriter, r *http.Request) {
	serveFile(w, r, c.staticDir, "test3.html", "text/html")
}
