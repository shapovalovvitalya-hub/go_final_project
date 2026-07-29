package api

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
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

//passwordHash returns the SHA-256 hash of the given password as a hex string.
func passwordHash(pass string) string {
	hash := sha256.Sum256([]byte(pass))
	return hex.EncodeToString(hash[:])
}

// signinHandler handles the /signin endpoint, which authenticates a user and returns a JWT token.
func signinHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req SigninRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, SigninResponse{
			Error: err.Error(),
		})
		return
	}

	pass := os.Getenv("TODO_PASSWORD")

	if req.Password != pass {
		writeJSON(w, SigninResponse{
			Error: "Неверный пароль",
		})
		return
	}

	claims := jwt.MapClaims{
		"hash": passwordHash(pass),
		"exp":  time.Now().Add(8 * time.Hour).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenString, err := token.SignedString(jwtKey)
	if err != nil {
		writeJSON(w, SigninResponse{
			Error: err.Error(),
		})
		return
	}

	writeJSON(w, SigninResponse{
		Token: tokenString,
	})
}
