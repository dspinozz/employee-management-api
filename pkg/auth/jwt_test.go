package auth

import (
	"employee-management-api/internal/config"
	"employee-management-api/internal/models"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGenerateToken(t *testing.T) {
	cfg := &config.Config{
		JWTSecret:     "test-secret-key",
		JWTExpiration: 24,
	}

	user := &models.User{
		ID:    1,
		Email: "test@example.com",
		Role:  models.RoleEmployee,
	}

	token, err := GenerateToken(user, cfg)
	assert.NoError(t, err)
	assert.NotEmpty(t, token)
}

func TestValidateToken(t *testing.T) {
	cfg := &config.Config{
		JWTSecret:     "test-secret-key",
		JWTExpiration: 24,
	}

	user := &models.User{
		ID:    1,
		Email: "test@example.com",
		Role:  models.RoleEmployee,
	}

	// Generate token
	token, err := GenerateToken(user, cfg)
	assert.NoError(t, err)

	// Validate token
	claims, err := ValidateToken(token, cfg)
	assert.NoError(t, err)
	assert.NotNil(t, claims)
	assert.Equal(t, user.ID, claims.UserID)
	assert.Equal(t, user.Email, claims.Email)
	assert.Equal(t, user.Role, claims.Role)
}

func TestValidateToken_Invalid(t *testing.T) {
	cfg := &config.Config{
		JWTSecret:     "test-secret-key",
		JWTExpiration: 24,
	}

	// Invalid token
	_, err := ValidateToken("invalid-token", cfg)
	assert.Error(t, err)
}

func TestHashPassword(t *testing.T) {
	password := "testpassword123"
	hash, err := HashPassword(password)
	assert.NoError(t, err)
	assert.NotEmpty(t, hash)
	assert.NotEqual(t, password, hash)
}

func TestCheckPasswordHash(t *testing.T) {
	password := "testpassword123"
	hash, _ := HashPassword(password)

	// Correct password
	assert.True(t, CheckPasswordHash(password, hash))

	// Wrong password
	assert.False(t, CheckPasswordHash("wrongpassword", hash))
}

