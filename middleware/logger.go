package middleware

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"time"
)

// responseRecorder wraps http.ResponseWriter to capture the status code.
type responseRecorder struct {
	http.ResponseWriter
	statusCode int
}

func (rr *responseRecorder) WriteHeader(code int) {
	rr.statusCode = code
	rr.ResponseWriter.WriteHeader(code)
}

// Logger is a middleware that writes one line per request to a log file.
//
// Format: 2024-01-15T10:30:00Z | 192.168.1.1 | GET /api/prefresh/test1 | 200
type Logger struct {
	logger *log.Logger
	file   *os.File
}

// NewLogger creates a Logger that appends to the given file path.
// Call Close() when the server shuts down to flush the file.
func NewLogger(path string) (*Logger, error) {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return nil, fmt.Errorf("open log file: %w", err)
	}
	return &Logger{
		logger: log.New(f, "", 0), // no prefix; we format our own timestamps
		file:   f,
	}, nil
}

// Close flushes and closes the underlying log file.
func (l *Logger) Close() error {
	return l.file.Close()
}

// Wrap returns an http.Handler that logs every request then delegates to next.
func (l *Logger) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec := &responseRecorder{ResponseWriter: w, statusCode: http.StatusOK}
		next.ServeHTTP(rec, r)

		clientIP := clientIPFromRequest(r)
		l.logger.Printf("%s | %s | %s %s | %d",
			time.Now().UTC().Format(time.RFC3339),
			clientIP,
			r.Method,
			r.URL.Path,
			rec.statusCode,
		)
	})
}

// clientIPFromRequest extracts the client IP from X-Forwarded-For (first
// entry), falling back to RemoteAddr.
func clientIPFromRequest(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		ip := strings.TrimSpace(strings.SplitN(xff, ",", 2)[0])
		if ip != "" {
			return ip
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
