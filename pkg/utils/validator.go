package utils

import (
	"regexp"
	"strings"
)

// IsValidEmail validates email format
func IsValidEmail(email string) bool {
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	return emailRegex.MatchString(email)
}

// IsValidPhone validates phone number format (basic validation)
func IsValidPhone(phone string) bool {
	// Remove all non-digit characters
	cleaned := regexp.MustCompile(`\D`).ReplaceAllString(phone, "")
	// Check if it has 10-15 digits
	return len(cleaned) >= 10 && len(cleaned) <= 15
}

// IsValidPassword validates password strength
func IsValidPassword(password string) bool {
	// At least 8 characters, contains at least one letter and one number
	if len(password) < 8 {
		return false
	}
	
	hasLetter := regexp.MustCompile(`[a-zA-Z]`).MatchString(password)
	hasNumber := regexp.MustCompile(`\d`).MatchString(password)
	
	return hasLetter && hasNumber
}

// SanitizeString removes leading/trailing whitespace and converts to lowercase
func SanitizeString(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

// IsEmptyOrWhitespace checks if string is empty or contains only whitespace
func IsEmptyOrWhitespace(s string) bool {
	return strings.TrimSpace(s) == ""
}

// GetValidationErrors extracts validation errors from gin binding error
func GetValidationErrors(err error) map[string]string {
	errors := make(map[string]string)

	// Simple error handling for now - in production you might want to use validator package
	errors["general"] = err.Error()

	return errors
}
