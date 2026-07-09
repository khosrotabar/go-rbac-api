package session

import (
	"strings"
	"testing"
)

func TestGenerate(t *testing.T) {
	first, err := Generate()
	if err != nil {
		t.Fatalf("generate session: %v", err)
	}
	second, err := Generate()
	if err != nil {
		t.Fatalf("generate second session: %v", err)
	}

	if first == "" {
		t.Fatal("expected non-empty session")
	}
	if !strings.HasPrefix(first, "rbac_sess_") {
		t.Fatalf("expected rbac_sess_ prefix, got %q", first)
	}
	if first == second {
		t.Fatal("expected generated sessions to differ")
	}
}

func TestHash(t *testing.T) {
	session := "rbac_sess_test"
	first := Hash(session)
	second := Hash(" " + session + " ")

	if first == "" {
		t.Fatal("expected non-empty hash")
	}
	if first != second {
		t.Fatal("expected deterministic trimmed hash")
	}
	if first == session {
		t.Fatal("expected hash to differ from plain session")
	}
}
