package apikey

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strings"
)

const (
	keyPrefix       = "rbac_sk_"
	randomByteCount = 32
	prefixLength    = 16
)

func Generate() (plainKey string, prefix string, hash string, err error) {
	random := make([]byte, randomByteCount)
	if _, err := rand.Read(random); err != nil {
		return "", "", "", err
	}

	plainKey = keyPrefix + base64.RawURLEncoding.EncodeToString(random)
	prefix, err = Prefix(plainKey)
	if err != nil {
		return "", "", "", err
	}

	return plainKey, prefix, Hash(plainKey), nil
}

func Validate(plainKey string, hash string) bool {
	if plainKey == "" || hash == "" {
		return false
	}

	calculated := Hash(plainKey)
	return subtle.ConstantTimeCompare([]byte(calculated), []byte(hash)) == 1
}

func Prefix(plainKey string) (string, error) {
	plainKey = strings.TrimSpace(plainKey)
	if !strings.HasPrefix(plainKey, keyPrefix) {
		return "", fmt.Errorf("api key is invalid")
	}
	if len(plainKey) < prefixLength {
		return "", fmt.Errorf("api key is invalid")
	}

	return plainKey[:prefixLength], nil
}

func Hash(plainKey string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(plainKey)))
	return hex.EncodeToString(sum[:])
}
