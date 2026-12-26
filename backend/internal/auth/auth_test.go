package auth

import (
	"testing"
	"time"
)

func TestBcryptAndTokenLifecycle(t *testing.T) {
	if _, err := HashPassword("12345"); err == nil {
		t.Fatal("expected short password (<6 chars) to be rejected")
	}

	hash, err := HashPassword("Brexitrade!2026#Admin")
	if err != nil {
		t.Fatalf("hash password failed: %v", err)
	}
	if !CheckPassword("Brexitrade!2026#Admin", hash) {
		t.Fatal("expected valid password to match bcrypt hash")
	}
	if CheckPassword("WrongPassword123", hash) {
		t.Fatal("expected wrong password to fail bcrypt check")
	}

	tok, _, err := IssueToken("usr-owner", "admin", "test-secret-key", time.Hour)
	if err != nil {
		t.Fatalf("issue token failed: %v", err)
	}
	claims, err := ValidateToken(tok, "test-secret-key")
	if err != nil {
		t.Fatalf("validate token failed: %v", err)
	}
	if claims.UserID != "usr-owner" || claims.Username != "admin" {
		t.Fatalf("unexpected claims: %+v", claims)
	}
	if _, err := ValidateToken(tok, "wrong-secret"); err == nil {
		t.Fatal("expected wrong secret validation to fail")
	}
}

func TestLoginRateLimiter(t *testing.T) {
	lim := NewLoginRateLimiter(5, 15*time.Minute, 15*time.Minute)
	ip := "192.168.1.50"

	for i := 1; i <= 4; i++ {
		left, blockedFor := lim.RecordFailure(ip)
		if blockedFor > 0 || left != 5-i {
			t.Fatalf("attempt %d: expected left=%d, blockedFor=0; got left=%d, blockedFor=%v", i, 5-i, left, blockedFor)
		}
	}

	// 5th failure triggers 15-minute lockout
	left, blockedFor := lim.RecordFailure(ip)
	if left != 0 || blockedFor <= 0 {
		t.Fatalf("expected lockout on 5th failure, got left=%d, blockedFor=%v", left, blockedFor)
	}

	blocked, rem := lim.CheckBlocked(ip)
	if !blocked || rem <= 0 {
		t.Fatalf("expected IP to be blocked, got blocked=%v, rem=%v", blocked, rem)
	}

	lim.RecordSuccess(ip)
	if blocked, _ := lim.CheckBlocked(ip); blocked {
		t.Fatal("expected RecordSuccess to clear block")
	}
}
