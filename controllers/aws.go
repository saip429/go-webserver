package controllers

import (
	"net/http"
	"path/filepath"
)

// AWSController serves static HTML and TXT files under /api/aws.
type AWSController struct {
	staticDir string
}

func NewAWSController(staticDir string) *AWSController {
	return &AWSController{staticDir: filepath.Join(staticDir, "aws")}
}

func (c *AWSController) ServeTest1HTML(w http.ResponseWriter, r *http.Request) {
	serveFile(w, r, c.staticDir, "test1.html")
}

func (c *AWSController) ServeTest2HTML(w http.ResponseWriter, r *http.Request) {
	serveFile(w, r, c.staticDir, "test2.html")
}

func (c *AWSController) ServeTest1TXT(w http.ResponseWriter, r *http.Request) {
	serveFile(w, r, c.staticDir, "test1.txt")
}

func (c *AWSController) ServeTest2TXT(w http.ResponseWriter, r *http.Request) {
	serveFile(w, r, c.staticDir, "test2.txt")
}

// serveFile is a small helper shared across controllers.
// It delegates to http.ServeFile which automatically sets Last-Modified,
// handles If-Modified-Since (→ 304 Not Modified), and detects Content-Type.
func serveFile(w http.ResponseWriter, r *http.Request, dir, name string) {
	http.ServeFile(w, r, filepath.Join(dir, name))
}
