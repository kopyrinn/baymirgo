package entities

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"
)

// UserRole represents user roles in the system
type UserRole string

const (
	RoleCustomer UserRole = "customer"
	RoleEngineer UserRole = "engineer"
	RoleAdmin    UserRole = "admin"
)

// User represents a user in the system
type User struct {
	ID           int64     `json:"id" db:"id"`
	Name         string    `json:"name" db:"name"`
	Surname      string    `json:"surname" db:"surname"`
	Email        string    `json:"email" db:"email"`
	Phone        string    `json:"phone" db:"phone"`
	Role         string    `json:"role" db:"role"`
	PasswordHash string    `json:"-" db:"password_hash"` // Never expose password in JSON
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

// IsCustomer checks if user is a customer
func (u *User) IsCustomer() bool {
	return u.Role == "customer"
}

// IsEngineer checks if user is an engineer
func (u *User) IsEngineer() bool {
	return u.Role == "engineer"
}

// IsAdmin checks if user is an admin
func (u *User) IsAdmin() bool {
	return u.Role == "admin"
}

// FullName returns user's full name
func (u *User) FullName() string {
	return u.Name + " " + u.Surname
}

// Validate validates user data
func (u *User) Validate() error {
	if strings.TrimSpace(u.Name) == "" {
		return errors.New("name is required")
	}
	if len(u.Name) < 2 || len(u.Name) > 100 {
		return errors.New("name must be between 2 and 100 characters")
	}

	if strings.TrimSpace(u.Surname) == "" {
		return errors.New("surname is required")
	}
	if len(u.Surname) < 2 || len(u.Surname) > 100 {
		return errors.New("surname must be between 2 and 100 characters")
	}

	if strings.TrimSpace(u.Email) == "" {
		return errors.New("email is required")
	}
	if !isValidEmail(u.Email) {
		return errors.New("invalid email format")
	}

	if strings.TrimSpace(u.Phone) == "" {
		return errors.New("phone is required")
	}
	if !isValidPhone(u.Phone) {
		return errors.New("invalid phone format")
	}

	if u.Role != "customer" && u.Role != "engineer" && u.Role != "admin" {
		return errors.New("invalid role")
	}

	return nil
}

// isValidEmail validates email format
func isValidEmail(email string) bool {
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	return emailRegex.MatchString(email)
}

// isValidPhone validates phone format (basic validation)
func isValidPhone(phone string) bool {
	// Remove common phone number characters
	cleaned := regexp.MustCompile(`[^\d]`).ReplaceAllString(phone, "")
	// Check if it's between 10 and 15 digits
	return len(cleaned) >= 10 && len(cleaned) <= 15
}

// UserFilter represents filtering options for user queries
type UserFilter struct {
	Role   string `json:"role,omitempty"`
	Email  string `json:"email,omitempty"`
	Name   string `json:"name,omitempty"`
	Limit  int64  `json:"limit,omitempty"`
	Offset int64  `json:"offset,omitempty"`
}

// UserRepository defines the interface for user data operations
type UserRepository interface {
	Create(ctx context.Context, user *User) (*User, error)
	GetByID(ctx context.Context, id int64) (*User, error)
	GetByEmail(ctx context.Context, email string) (*User, error)
	Update(ctx context.Context, user *User) (*User, error)
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context, filter UserFilter) ([]*User, error)
	Count(ctx context.Context, filter UserFilter) (int64, error)
	GetByRole(ctx context.Context, role string) ([]*User, error)
}
