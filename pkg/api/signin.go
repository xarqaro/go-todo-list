package api

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type loginRequest struct {
	Password string `json:"password"`
}

func generateToken(pass string) (string, error) {
	hash := HashPassword(pass)
	claims := jwt.MapClaims{
		"pwd": hash,
		"exp": jwt.NewNumericDate(time.Now().Add(8 * time.Hour)),
	}

	jwtToken := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := jwtToken.SignedString(SecretKey)
	if err != nil {
		return "", err
	}

	return signedToken, nil
}

func signIn(w http.ResponseWriter, r *http.Request) {
	var req loginRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if req.Password == "" {
		writeError(w, http.StatusBadRequest, errors.New("password is required"))
		return
	}
	pass := os.Getenv("TODO_PASSWORD")
	if pass == "" {
		writeError(w, http.StatusInternalServerError, errors.New("authentication is not configured"))
		return
	}
	if subtle.ConstantTimeCompare([]byte(req.Password), []byte(pass)) != 1 {
		writeError(w, http.StatusUnauthorized, errors.New("wrong password"))
		return
	}

	token, err := generateToken(req.Password)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	writeJSON(w, http.StatusOK, TokenResponse{
		Token: token,
	})
}
