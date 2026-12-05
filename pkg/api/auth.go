package api

import (
	"crypto/subtle"
	"net/http"
	"os"

	"github.com/golang-jwt/jwt/v5"
)

func Auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pass := os.Getenv("TODO_PASSWORD")
		if len(pass) == 0 {
			next.ServeHTTP(w, r)
			return
		}

		cookie, err := r.Cookie("token")
		if err != nil {
			http.Error(w, "Authentification required", http.StatusUnauthorized)
			return
		}

		token, err := jwt.Parse(cookie.Value, GetSecretKey, jwt.WithValidMethods([]string{"HS256"}))
		if err != nil {
			http.Error(w, "Authentification required", http.StatusUnauthorized)
			return
		}

		if !token.Valid {
			http.Error(w, "Authentification required", http.StatusUnauthorized)
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			http.Error(w, "Authentification required", http.StatusUnauthorized)
			return
		}

		tokenHash, ok := claims["pwd"].(string)
		if !ok {
			http.Error(w, "Authentification required", http.StatusUnauthorized)
			return
		}

		hash := HashPassword(pass)
		if subtle.ConstantTimeCompare([]byte(tokenHash), []byte(hash)) != 1 {
			http.Error(w, "Authentification required", http.StatusUnauthorized)
			return
		}

		next.ServeHTTP(w, r)
	})
}
