package middleware

import (
	"net/http"
	"runtime/debug"

	logger "back-end/internal/infrastructure/logger"
)

// Recover catches panics and returns 500
func Recover(next http.Handler) http.Handler {
	log := logger.New()

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Error("Panic recovered: %v\n%s", rec, debug.Stack())
				http.Error(w, "Internal server error", http.StatusInternalServerError)
			}
		}()

		next.ServeHTTP(w, r)
	})
}
