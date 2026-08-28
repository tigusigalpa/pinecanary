package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
)

func Generate() (plain, hash string, err error) {
	b := make([]byte, 32)
	if _, err = rand.Read(b); err != nil {
		return "", "", err
	}
	plain = base64.RawURLEncoding.EncodeToString(b)
	h := sha256.Sum256([]byte(plain))
	return plain, base64.RawURLEncoding.EncodeToString(h[:]), nil
}

func Matches(plain, encodedHash string) bool {
	expected, err := base64.RawURLEncoding.DecodeString(encodedHash)
	if err != nil {
		return false
	}
	actual := sha256.Sum256([]byte(plain))
	return subtle.ConstantTimeCompare(actual[:], expected) == 1
}
