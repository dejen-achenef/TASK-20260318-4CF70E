package auth

import (
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestHashPassword(t *testing.T) {
	hash, err := HashPassword("secure-password-123")
	if err != nil {
		t.Fatalf("hash password failed: %v", err)
	}
	if hash == "" {
		t.Fatal("hash should not be empty")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte("secure-password-123")); err != nil {
		t.Fatalf("hash verification failed: %v", err)
	}
}
