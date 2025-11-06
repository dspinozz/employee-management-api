package validator

import "testing"

func TestValidateEmail(t *testing.T) {
	tests := []struct {
		email    string
		expected bool
	}{
		{"test@example.com", true},
		{"invalid-email", false},
		{"test@", false},
		{"@example.com", false},
	}

	for _, tt := range tests {
		result := ValidateEmail(tt.email)
		if result != tt.expected {
			t.Errorf("ValidateEmail(%s) = %v, want %v", tt.email, result, tt.expected)
		}
	}
}

func TestValidatePassword(t *testing.T) {
	tests := []struct {
		password string
		expected bool
	}{
		{"TestPass123", true},
		{"short", false},
		{"nouppercase123", false},
		{"NOLOWERCASE123", false},
		{"NoNumbers", false},
	}

	for _, tt := range tests {
		result := ValidatePassword(tt.password)
		if result != tt.expected {
			t.Errorf("ValidatePassword(%s) = %v, want %v", tt.password, result, tt.expected)
		}
	}
}
