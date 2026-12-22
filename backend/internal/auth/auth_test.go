package auth

import (
	"testing"
	"time"
)

func TestHashAndVerifyPassword(t *testing.T) {
	hash, err := HashPassword("supersecret123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !VerifyPassword("supersecret123", hash) {
		t.Fatal("expected password to verify")
	}
	if VerifyPassword("wrongpassword", hash) {
		t.Fatal("expected wrong password to fail")
	}
}

func TestGenerateAndValidateToken(t *testing.T) {
	secret := "test-secret"
	tok, err := GenerateToken(secret, "u-1", "admin@deploydock.local", "Admin", "admin", time.Hour)
	if err != nil {
		t.Fatalf("failed to generate token: %v", err)
	}

	claims, err := ValidateToken(secret, tok)
	if err != nil {
		t.Fatalf("failed to validate token: %v", err)
	}
	if claims.Sub != "u-1" || claims.Role != "admin" {
		t.Fatalf("unexpected claims: %+v", claims)
	}

	if _, err := ValidateToken("wrong-secret", tok); err == nil {
		t.Fatal("expected invalid signature error")
	}

	expired, _ := GenerateToken(secret, "u-1", "a@b.c", "A", "user", -time.Minute)
	if _, err := ValidateToken(secret, expired); err == nil {
		t.Fatal("expected expired token error")
	}
}
