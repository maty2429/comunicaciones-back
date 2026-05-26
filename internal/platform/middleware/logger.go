package middleware

import (
	"fmt"
	"net/http"
	"time"
)

const (
	reset  = "\033[0m"
	green  = "\033[32m"
	red    = "\033[31m"
	yellow = "\033[33m"
	gray   = "\033[90m"
)

type responseWriter struct {
	http.ResponseWriter
	status int
}

func (rw *responseWriter) WriteHeader(status int) {
	rw.status = status
	rw.ResponseWriter.WriteHeader(status)
}

func Logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		wrapped := &responseWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(wrapped, r)

		statusColor := green
		if wrapped.status >= 500 {
			statusColor = red
		} else if wrapped.status >= 400 {
			statusColor = yellow
		}

		reqID := GetRequestID(r.Context())
		fmt.Printf("  %s%d%s  %-7s %s  %s%dms  %s%s\n",
			statusColor, wrapped.status, reset,
			r.Method, r.URL.Path,
			gray, time.Since(start).Milliseconds(), reqID, reset,
		)
	})
}
