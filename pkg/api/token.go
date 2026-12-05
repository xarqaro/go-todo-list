package api

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"

	"github.com/golang-jwt/jwt/v5"
)

var SecretKey = []byte("chechnya-galnash-siskal")

func GetSecretKey(t *jwt.Token) (any, error) {
	if len(SecretKey) == 0 {
		return nil, errors.New("Secret key doesn't exist")
	}
	return SecretKey, nil
}

func HashPassword(pass string) string {
	h := hmac.New(sha256.New, SecretKey)
	h.Write([]byte(pass))
	return hex.EncodeToString(h.Sum(nil))
}
