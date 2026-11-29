package service

import (
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestHashPassword(t *testing.T) {
	hash, err := HashPassword("SecretPass123!")
	if err != nil {
		t.Fatalf("HashPassword error: %v", err)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte("SecretPass123!")); err != nil {
		t.Fatalf("expected password to match hash: %v", err)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte("wrong")); err == nil {
		t.Fatal("expected wrong password to fail comparison")
	}
}

func TestGenerateSessionTokenUnique(t *testing.T) {
	r1, h1, err := generateSessionToken()
	if err != nil {
		t.Fatalf("generateSessionToken 1: %v", err)
	}
	r2, h2, err := generateSessionToken()
	if err != nil {
		t.Fatalf("generateSessionToken 2: %v", err)
	}
	if r1 == r2 || h1 == h2 || len(r1) != 64 || len(h1) != 64 {
		t.Fatal("expected unique 64-char hex raw and hashed tokens")
	}
}
