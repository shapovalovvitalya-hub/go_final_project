package api

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"os"

	"github.com/golang-jwt/jwt/v5"
)

func auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		pass := os.Getenv("TODO_PASSWORD")

		// If no password is set, skip authentication
		if pass == "" {
			next(w, r)
			return
		}

		cookie, err := r.Cookie("token")
		if err != nil {
			http.Error(w, "требуется аутентификация", http.StatusUnauthorized)
			return
		}

		token, err := jwt.Parse(cookie.Value, func(token *jwt.Token) (interface{}, error) {
			return jwtKey, nil
		})

		if err != nil || !token.Valid {
			http.Error(w, "требуется аутентификация", http.StatusUnauthorized)
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			http.Error(w, "требуется аутентификация", http.StatusUnauthorized)
			return
		}

		hash := sha256.Sum256([]byte(pass))

		if claims["hash"] != hex.EncodeToString(hash[:]) {
			http.Error(w, "требуется аутентификация", http.StatusUnauthorized)
			return
		}

		next(w, r)
	}
}
