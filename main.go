package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"runtime"

	"webserver/middleware"
	"webserver/routes"
)

func main() {
	// Resolve the static directory relative to the binary source location so
	// it works when running with `go run .` from the project root.
	_, srcFile, _, _ := runtime.Caller(0)
	staticDir := filepath.Join(filepath.Dir(srcFile), "static")

	mux := http.NewServeMux()
	routes.Register(mux, staticDir)

	// Wrap the entire mux with CORS middleware so every response gets the
	// cross-origin headers and OPTIONS preflight is handled globally.
	handler := middleware.CORS(mux)

	// Default to port 80 for EC2 deployment; override with PORT env var.
	addr := ":80"
	if p := os.Getenv("PORT"); p != "" {
		addr = ":" + p
	}

	fmt.Printf("Server listening on %s\n", addr)
	log.Fatal(http.ListenAndServe(addr, handler))
}
