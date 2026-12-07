package controllers

import (
	"net/http"
	"os"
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
	serveFile(w, r, c.staticDir, "test1.html", "text/html")
}

func (c *AWSController) ServeTest2HTML(w http.ResponseWriter, r *http.Request) {
	serveFile(w, r, c.staticDir, "test2.html", "text/html")
}

func (c *AWSController) ServeTest1TXT(w http.ResponseWriter, r *http.Request) {
	serveFile(w, r, c.staticDir, "test1.txt", "text/plain")
}

func (c *AWSController) ServeTest2TXT(w http.ResponseWriter, r *http.Request) {
	serveFile(w, r, c.staticDir, "test2.txt", "text/plain")
}

// serveFile is a small helper shared across controllers.
func serveFile(w http.ResponseWriter, _ *http.Request, dir, name, contentType string) {
	data, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		http.Error(w, "file not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.Write(data)
}
