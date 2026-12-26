package auth

import (
	"testing"
	"time"
)

func TestPinAndTokenLifecycle(t *testing.T) {
	if !VerifyPIN("24302697", "24302697") {
		t.Fatal("expected valid PIN to pass")
	}
	if VerifyPIN("1234", "24302697") {
		t.Fatal("expected invalid PIN to fail")
	}

	tok, _, err := IssueToken("test-secret", time.Hour)
	if err != nil {
		t.Fatalf("issue token failed: %v", err)
	}
	if err := ValidateToken(tok, "test-secret"); err != nil {
		t.Fatalf("validate token failed: %v", err)
	}
	if err := ValidateToken(tok, "wrong-secret"); err == nil {
		t.Fatal("expected wrong secret validation to fail")
	}
}
