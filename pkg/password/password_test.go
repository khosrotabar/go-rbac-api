package password

import "testing"

func TestHashAndVerify(t *testing.T) {
	hash, err := Hash("Password123")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	if hash == "" {
		t.Fatal("expected non-empty hash")
	}
	if !Verify(hash, "Password123") {
		t.Fatal("expected correct password to verify")
	}
	if Verify(hash, "WrongPassword123") {
		t.Fatal("expected wrong password to fail")
	}
}

func TestVerifyEmptyInput(t *testing.T) {
	if Verify("", "Password123") {
		t.Fatal("expected empty hash to fail")
	}
	if Verify("hash", "") {
		t.Fatal("expected empty password to fail")
	}
}
