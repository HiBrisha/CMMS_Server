package middleware

import (
	"net/http"
	"time"

	"back-end/internal/infrastructure/logger"
)

// Logger wraps incoming HTTP requests with logging
func Logger(next http.Handler) http.Handler {
	// Here we fetch the global logger instead of injecting
	log := logger.New()

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		next.ServeHTTP(w, r)

		log.Info("%s %s | %s", r.Method, r.URL.Path, time.Since(start))
	})
}
