package session

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"strings"
)

const (
	prefix          = "rbac_sess_"
	randomByteCount = 32
)

func Generate() (string, error) {
	random := make([]byte, randomByteCount)
	if _, err := rand.Read(random); err != nil {
		return "", err
	}

	return prefix + base64.RawURLEncoding.EncodeToString(random), nil
}

func Hash(value string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(value)))
	return hex.EncodeToString(sum[:])
}
