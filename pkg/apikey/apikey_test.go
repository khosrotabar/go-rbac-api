package apikey

import (
	"strings"
	"testing"
)

func TestGenerateValidateAndPrefix(t *testing.T) {
	plainKey, prefix, hash, err := Generate()
	if err != nil {
		t.Fatalf("generate api key: %v", err)
	}
	if !strings.HasPrefix(plainKey, "rbac_sk_") {
		t.Fatalf("expected rbac_sk_ prefix, got %q", plainKey)
	}
	if prefix == "" {
		t.Fatal("expected non-empty prefix")
	}
	if hash == "" {
		t.Fatal("expected non-empty hash")
	}
	if !Validate(plainKey, hash) {
		t.Fatal("expected generated key to validate")
	}
	if Validate("rbac_sk_wrong", hash) {
		t.Fatal("expected wrong key to fail validation")
	}

	gotPrefix, err := Prefix(plainKey)
	if err != nil {
		t.Fatalf("prefix generated key: %v", err)
	}
	if gotPrefix != prefix {
		t.Fatalf("expected prefix %q, got %q", prefix, gotPrefix)
	}
}

func TestPrefixRejectsInvalidKey(t *testing.T) {
	if _, err := Prefix("invalid"); err == nil {
		t.Fatal("expected invalid key error")
	}
}
