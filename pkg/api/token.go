package api

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
)

var SecretKey = []byte("chechnya-galnash-siskal")

func HashPassword(pass string) string {
	h := hmac.New(sha256.New, SecretKey)
	h.Write([]byte(pass))
	return hex.EncodeToString(h.Sum(nil))
}
