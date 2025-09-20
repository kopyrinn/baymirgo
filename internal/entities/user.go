package entities

import (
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
	ID        int64     `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	Surname   string    `json:"surname" db:"surname"`
	Email     string    `json:"email" db:"email"`
	Phone     string    `json:"phone" db:"phone"`
	Role      UserRole  `json:"role" db:"role"`
	Password  string    `json:"-" db:"password_hash"` // Never expose password in JSON
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// IsCustomer checks if user is a customer
func (u *User) IsCustomer() bool {
	return u.Role == RoleCustomer
}

// IsEngineer checks if user is an engineer
func (u *User) IsEngineer() bool {
	return u.Role == RoleEngineer
}

// IsAdmin checks if user is an admin
func (u *User) IsAdmin() bool {
	return u.Role == RoleAdmin
}

// FullName returns user's full name
func (u *User) FullName() string {
	return u.Name + " " + u.Surname
}
