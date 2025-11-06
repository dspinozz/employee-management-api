package auth

import (
	"testing"
)

func TestGenerateToken(t *testing.T) {
	SetJWTSecret("test-secret-key-for-testing-purposes-only")
	companyID := uint(1)
	token, err := GenerateToken(1, "test@example.com", "admin", &companyID)
	if err != nil {
		t.Fatalf("Failed to generate token: %v", err)
	}
	if token == "" {
		t.Fatal("Token is empty")
	}
}

func TestValidateToken(t *testing.T) {
	SetJWTSecret("test-secret-key-for-testing-purposes-only")
	companyID := uint(1)
	token, _ := GenerateToken(1, "test@example.com", "admin", &companyID)

	claims, err := ValidateToken(token)
	if err != nil {
		t.Fatalf("Failed to validate token: %v", err)
	}
	if claims.UserID != 1 {
		t.Errorf("Expected UserID 1, got %d", claims.UserID)
	}
	if claims.Email != "test@example.com" {
		t.Errorf("Expected email test@example.com, got %s", claims.Email)
	}
}

func TestHashPassword(t *testing.T) {
	password := "TestPassword123"
	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("Failed to hash password: %v", err)
	}
	if hash == password {
		t.Fatal("Hash should not equal password")
	}
	if !CheckPasswordHash(password, hash) {
		t.Fatal("Password check failed")
	}
}
