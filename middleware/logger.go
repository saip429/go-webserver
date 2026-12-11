package middleware

import (
	"io"
	"log"
	"net"
	"net/http"
	"strings"
	"sync/atomic"
	"time"

	"gopkg.in/lumberjack.v2"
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
// Health check requests (/health) are sampled at 1-in-5 to reduce noise.
//
// Log files are automatically rotated by lumberjack when they exceed MaxSize.
// Old rotated files are compressed and pruned according to MaxBackups / MaxAge.
//
// Format: 2024-01-15T10:30:00Z | 192.168.1.1 | GET /api/prefresh/test1 | 200
type Logger struct {
	logger      *log.Logger
	writer      io.WriteCloser
	healthCount atomic.Uint64 // counter for /health sampling
}

// NewLogger creates a Logger that appends to the given file path with
// automatic log rotation. Logs are rotated when a file reaches 50 MB,
// up to 5 compressed backups are kept, and backups older than 30 days
// are removed.
// Call Close() when the server shuts down to flush the file.
func NewLogger(path string) (*Logger, error) {
	lj := &lumberjack.Logger{
		Filename:   path,
		MaxSize:    50, // megabytes
		MaxBackups: 5,
		MaxAge:     30, // days
		Compress:   true,
	}
	return &Logger{
		logger: log.New(lj, "", 0), // no prefix; we format our own timestamps
		writer: lj,
	}, nil
}

// Close flushes and closes the underlying log file.
func (l *Logger) Close() error {
	return l.writer.Close()
}

// Wrap returns an http.Handler that logs every request then delegates to next.
// Health check requests are sampled: only 1 out of every 5 is logged.
func (l *Logger) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec := &responseRecorder{ResponseWriter: w, statusCode: http.StatusOK}
		next.ServeHTTP(rec, r)

		// Sample /health logs: log only every 5th request.
		if r.URL.Path == "/health" {
			n := l.healthCount.Add(1)
			if n%5 != 0 {
				return
			}
		}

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
