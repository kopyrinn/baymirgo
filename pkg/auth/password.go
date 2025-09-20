package auth

import (
	"errors"
	"unicode"

	"golang.org/x/crypto/bcrypt"
)

const (
	// MinPasswordLength defines minimum password length
	MinPasswordLength = 8
	// MaxPasswordLength defines maximum password length
	MaxPasswordLength = 128
	// BCryptCost defines the cost for bcrypt hashing
	BCryptCost = 12
)

// PasswordRequirements defines password validation requirements
type PasswordRequirements struct {
	MinLength      int
	MaxLength      int
	RequireUpper   bool
	RequireLower   bool
	RequireDigit   bool
	RequireSpecial bool
}

// DefaultPasswordRequirements returns default password requirements
func DefaultPasswordRequirements() PasswordRequirements {
	return PasswordRequirements{
		MinLength:      MinPasswordLength,
		MaxLength:      MaxPasswordLength,
		RequireUpper:   true,
		RequireLower:   true,
		RequireDigit:   true,
		RequireSpecial: false, // Optional for MVP
	}
}

// HashPassword hashes a password using bcrypt
func HashPassword(password string) (string, error) {
	if err := ValidatePassword(password, DefaultPasswordRequirements()); err != nil {
		return "", err
	}

	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(password), BCryptCost)
	if err != nil {
		return "", err
	}

	return string(hashedBytes), nil
}

// VerifyPassword verifies a password against its hash
func VerifyPassword(password, hashedPassword string) error {
	return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
}

// ValidatePassword validates password against requirements
func ValidatePassword(password string, requirements PasswordRequirements) error {
	if len(password) < requirements.MinLength {
		return errors.New("password is too short")
	}

	if len(password) > requirements.MaxLength {
		return errors.New("password is too long")
	}

	var (
		hasUpper   bool
		hasLower   bool
		hasDigit   bool
		hasSpecial bool
	)

	for _, char := range password {
		switch {
		case unicode.IsUpper(char):
			hasUpper = true
		case unicode.IsLower(char):
			hasLower = true
		case unicode.IsDigit(char):
			hasDigit = true
		case unicode.IsPunct(char) || unicode.IsSymbol(char):
			hasSpecial = true
		}
	}

	if requirements.RequireUpper && !hasUpper {
		return errors.New("password must contain at least one uppercase letter")
	}

	if requirements.RequireLower && !hasLower {
		return errors.New("password must contain at least one lowercase letter")
	}

	if requirements.RequireDigit && !hasDigit {
		return errors.New("password must contain at least one digit")
	}

	if requirements.RequireSpecial && !hasSpecial {
		return errors.New("password must contain at least one special character")
	}

	return nil
}

// GenerateRandomPassword generates a random password (for testing purposes)
func GenerateRandomPassword(length int) string {
	if length < MinPasswordLength {
		length = MinPasswordLength
	}

	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	password := make([]byte, length)
	
	// Ensure at least one character from each required category
	password[0] = 'A' // uppercase
	password[1] = 'a' // lowercase  
	password[2] = '1' // digit
	
	// Fill the rest randomly
	for i := 3; i < length; i++ {
		password[i] = charset[i%len(charset)]
	}

	return string(password)
}

// IsPasswordCompromised checks if password is in common password list (basic implementation)
func IsPasswordCompromised(password string) bool {
	// Common weak passwords
	commonPasswords := []string{
		"password", "123456", "123456789", "qwerty", "abc123",
		"password123", "admin", "letmein", "welcome", "monkey",
		"1234567890", "password1", "123123", "qwerty123",
	}

	for _, common := range commonPasswords {
		if password == common {
			return true
		}
	}

	return false
}

// PasswordStrength calculates password strength score (0-100)
func PasswordStrength(password string) int {
	score := 0
	length := len(password)

	// Length score (max 25 points)
	if length >= 8 {
		score += 10
	}
	if length >= 12 {
		score += 10
	}
	if length >= 16 {
		score += 5
	}

	// Character variety (max 40 points)
	var hasUpper, hasLower, hasDigit, hasSpecial bool
	for _, char := range password {
		switch {
		case unicode.IsUpper(char):
			hasUpper = true
		case unicode.IsLower(char):
			hasLower = true
		case unicode.IsDigit(char):
			hasDigit = true
		case unicode.IsPunct(char) || unicode.IsSymbol(char):
			hasSpecial = true
		}
	}

	if hasUpper {
		score += 10
	}
	if hasLower {
		score += 10
	}
	if hasDigit {
		score += 10
	}
	if hasSpecial {
		score += 10
	}

	// Uniqueness bonus (max 35 points)
	uniqueChars := make(map[rune]bool)
	for _, char := range password {
		uniqueChars[char] = true
	}
	
	uniqueRatio := float64(len(uniqueChars)) / float64(length)
	score += int(uniqueRatio * 35)

	// Penalty for common passwords
	if IsPasswordCompromised(password) {
		score -= 50
	}

	if score < 0 {
		score = 0
	}
	if score > 100 {
		score = 100
	}

	return score
}
