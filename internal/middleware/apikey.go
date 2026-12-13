package middleware

import (
	"net/http"
	"os"
)

// APIKeyMiddleware protege endpoints administrativos con X-API-Key o Bearer.
func APIKeyMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		expected := os.Getenv("BLOG_ADMIN_API_KEY")
		if expected == "" {
			http.Error(w, "server misconfigured: BLOG_ADMIN_API_KEY no está definida", http.StatusInternalServerError)
			return
		}

		key := r.Header.Get("X-API-Key")
		if key == "" {
			key = r.Header.Get("Authorization")
			if len(key) > 7 && key[:7] == "Bearer " {
				key = key[7:]
			}
		}
		if key != expected {
			http.Error(w, "credencial inválida", http.StatusUnauthorized)
			return
		}
		next(w, r)
	}
}