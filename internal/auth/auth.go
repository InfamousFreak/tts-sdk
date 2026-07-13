package auth

import (
	"crypto/subtle"
	"net/http"

	"voicevideo/internal/config"
)

func Middleware(cfg *config.Config) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Skip auth for read-only GET requests (internal frontend access)
			if r.Method == http.MethodGet {
				next.ServeHTTP(w, r)
				return
			}

			key := r.Header.Get("x-api-key")
			secret := r.Header.Get("x-api-secret")

			if subtle.ConstantTimeCompare([]byte(key), []byte(cfg.VoiceVideoAPIKey)) != 1 ||
				subtle.ConstantTimeCompare([]byte(secret), []byte(cfg.VoiceVideoAPISecret)) != 1 {
				http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
