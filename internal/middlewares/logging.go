// package middlewares provides http middlewares
package middlewares

import (
	"log/slog"
	"net/http"
	"time"
)

// NewRequestLogger creates middleware that logs incoming
// HTTP requests and their processing duration
func NewRequestLogger(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(h http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			start := time.Now() // start the timer

			logger.Info(
				"received http request",
				"method", r.Method,
				"path", r.URL.Path,
			)

			h.ServeHTTP(w, r)

			logger.Info(
				"http request completed",
				"method", r.Method,
				"path", r.URL.Path,
				"duration", time.Since(start),
			)
		})
	}
}
