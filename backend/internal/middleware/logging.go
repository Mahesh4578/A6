package middleware

import (
	"log"
	"net/http"
	"time"
)

// LoggingResponseWriter wraps http.ResponseWriter to capture status code
type LoggingResponseWriter struct {
	http.ResponseWriter
	statusCode int
	size       int
}

// NewLoggingResponseWriter creates a new LoggingResponseWriter
func NewLoggingResponseWriter(w http.ResponseWriter) *LoggingResponseWriter {
	return &LoggingResponseWriter{ResponseWriter: w, statusCode: http.StatusOK}
}

// WriteHeader captures the status code
func (lrw *LoggingResponseWriter) WriteHeader(code int) {
	lrw.statusCode = code
	lrw.ResponseWriter.WriteHeader(code)
}

// Write captures the response size
func (lrw *LoggingResponseWriter) Write(data []byte) (int, error) {
	size, err := lrw.ResponseWriter.Write(data)
	lrw.size += size
	return size, err
}

// LoggingMiddleware logs HTTP requests and responses
func LoggingMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		
		// Create logging response writer
		lrw := NewLoggingResponseWriter(w)
		
		// Call the next handler
		next.ServeHTTP(lrw, r)
		
		// Calculate duration
		duration := time.Since(start)
		
		// Log the request
		log.Printf(
			"[%s] %s %s - %d - %d bytes - %v - %s",
			start.Format("2006-01-02 15:04:05"),
			r.Method,
			r.RequestURI,
			lrw.statusCode,
			lrw.size,
			duration,
			r.RemoteAddr,
		)
	})
}

// ErrorLoggingMiddleware logs errors and panics
func ErrorLoggingMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("PANIC: %v - %s %s", err, r.Method, r.RequestURI)
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			}
		}()
		
		next.ServeHTTP(w, r)
	})
}

// RequestIDMiddleware adds a unique request ID to each request
func RequestIDMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Generate a simple request ID using timestamp
		requestID := time.Now().UnixNano()
		
		// Add request ID to response headers
		w.Header().Set("X-Request-ID", string(rune(requestID)))
		
		// Add request ID to context if needed
		// ctx := context.WithValue(r.Context(), "request-id", requestID)
		// r = r.WithContext(ctx)
		
		next.ServeHTTP(w, r)
	})
}