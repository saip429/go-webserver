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
	baseDir := filepath.Dir(srcFile)
	staticDir := filepath.Join(baseDir, "static")

	// Initialise request logger → writes to server.log next to the binary.
	logPath := filepath.Join(baseDir, "server.log")
	reqLogger, err := middleware.NewLogger(logPath)
	if err != nil {
		log.Fatalf("failed to open log file: %v", err)
	}
	defer reqLogger.Close()

	mux := http.NewServeMux()
	routes.Register(mux, staticDir)

	// Middleware chain (outermost first):
	//   Logger → CORS → mux (which applies per-route middleware)
	handler := reqLogger.Wrap(middleware.CORS(mux))

	// Default to port 80 for EC2 deployment; override with PORT env var.
	addr := ":80"
	if p := os.Getenv("PORT"); p != "" {
		addr = ":" + p
	}

	fmt.Printf("Server listening on %s\n", addr)
	fmt.Printf("Request log: %s\n", logPath)
	log.Fatal(http.ListenAndServe(addr, handler))
}
