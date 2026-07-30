package api

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"time"

	"net/http"

	"github.com/golang-jwt/jwt/v5"
)

type SigninRequest struct {
	Password string `json:"password"`
}

type SigninResponse struct {
	Token string `json:"token,omitempty"`
	Error string `json:"error,omitempty"`
}

var jwtKey = []byte("todo-secret-key")

// passwordHash returns the SHA-256 hash of the given password as a hex string.
func passwordHash(pass string) string {
	hash := sha256.Sum256([]byte(pass))
	return hex.EncodeToString(hash[:])
}

// auth is a middleware that checks for a valid JWT token in the request cookies.
func signinHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req SigninRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, SigninResponse{
			Error: err.Error(),
		})
		return
	}

	if req.Password != appPassword {
		writeJSON(w, http.StatusUnauthorized, SigninResponse{
			Error: "неверный пароль",
		})
		return
	}

	claims := jwt.MapClaims{
		"hash": passwordHash(appPassword),
		"exp":  time.Now().Add(8 * time.Hour).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenString, err := token.SignedString(jwtKey)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, SigninResponse{
			Error: err.Error(),
		})
		return
	}

	writeJSON(w, http.StatusOK, SigninResponse{
		Token: tokenString,
	})
}