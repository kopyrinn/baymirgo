package usecases

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/Olzzhas/baimir-go/internal/entities"
	"github.com/Olzzhas/baimir-go/pkg/auth"
	"github.com/Olzzhas/baimir-go/pkg/logger"
)

// CreateUserRequest represents request to create a user
type CreateUserRequest struct {
	Name             string `json:"name" validate:"required,min=2,max=100"`
	Surname          string `json:"surname" validate:"required,min=2,max=100"`
	Email            string `json:"email" validate:"required,email"`
	Phone            string `json:"phone" validate:"required,min=10,max=20"`
	Role             string `json:"role" validate:"required,oneof=customer engineer admin"`
	Password         string `json:"password,omitempty" validate:"omitempty,min=8"`
	CompanyName      string `json:"company_name,omitempty"`
	ExperienceYears  int    `json:"experience_years,omitempty"`
	Specialization   string `json:"specialization,omitempty"`
	PrimaryEquipment string `json:"primary_equipment,omitempty"`
	WorkTypes        string `json:"work_types,omitempty"`
	KnownMachines    string `json:"known_machines,omitempty"`
}

// Validate validates create user request
func (r *CreateUserRequest) Validate() error {
	if strings.TrimSpace(r.Name) == "" {
		return fmt.Errorf("name is required")
	}
	if strings.TrimSpace(r.Surname) == "" {
		return fmt.Errorf("surname is required")
	}
	if strings.TrimSpace(r.Email) == "" {
		return fmt.Errorf("email is required")
	}
	if strings.TrimSpace(r.Phone) == "" {
		return fmt.Errorf("phone is required")
	}
	if r.Role != "customer" && r.Role != "engineer" && r.Role != "admin" {
		return fmt.Errorf("invalid role: %s", r.Role)
	}
	return nil
}

// UpdateUserRequest represents request to update a user
type UpdateUserRequest struct {
	Name             string `json:"name,omitempty" validate:"omitempty,min=2,max=100"`
	Surname          string `json:"surname,omitempty" validate:"omitempty,min=2,max=100"`
	Email            string `json:"email,omitempty" validate:"omitempty,email"`
	Phone            string `json:"phone,omitempty" validate:"omitempty,min=10,max=20"`
	Role             string `json:"role,omitempty" validate:"omitempty,oneof=customer engineer admin"`
	Password         string `json:"password,omitempty" validate:"omitempty,min=8"`
	CompanyName      *string `json:"company_name,omitempty"`
	ExperienceYears  *int    `json:"experience_years,omitempty"`
	Specialization   *string `json:"specialization,omitempty"`
	PrimaryEquipment *string `json:"primary_equipment,omitempty"`
	WorkTypes        *string `json:"work_types,omitempty"`
	KnownMachines    *string `json:"known_machines,omitempty"`
}

// Validate validates update user request
func (r *UpdateUserRequest) Validate() error {
	if r.Role != "" && r.Role != "customer" && r.Role != "engineer" && r.Role != "admin" {
		return fmt.Errorf("invalid role: %s", r.Role)
	}
	return nil
}

// UserUseCaseImpl implements user business logic
type UserUseCaseImpl struct {
	userRepository entities.UserRepository
	logger         *logger.Logger
}

// NewUserUseCase creates a new user use case
func NewUserUseCase(userRepo entities.UserRepository, logger *logger.Logger) *UserUseCaseImpl {
	return &UserUseCaseImpl{
		userRepository: userRepo,
		logger:         logger,
	}
}

// CreateUser creates a new user with validation
func (uc *UserUseCaseImpl) CreateUser(ctx context.Context, req *CreateUserRequest) (*entities.User, error) {
	// Validate request
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("validation error: %w", err)
	}

	// Normalize email
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))

	// Check if user already exists
	existingUser, err := uc.userRepository.GetByEmail(ctx, req.Email)
	if err != nil {
		return nil, fmt.Errorf("failed to check existing user: %w", err)
	}
	if existingUser != nil {
		return nil, fmt.Errorf("user with email %s already exists", req.Email)
	}

	// Hash password if provided
	var hashedPassword string
	if req.Password != "" {
		hashedPassword, err = auth.HashPassword(req.Password)
		if err != nil {
			return nil, fmt.Errorf("failed to hash password: %w", err)
		}
	}

	// Create user entity
	user := &entities.User{
		Name:             req.Name,
		Surname:          req.Surname,
		Email:            req.Email,
		Phone:            req.Phone,
		Role:             req.Role,
		CompanyName:      req.CompanyName,
		ExperienceYears:  req.ExperienceYears,
		Specialization:   req.Specialization,
		PrimaryEquipment: req.PrimaryEquipment,
		WorkTypes:        req.WorkTypes,
		KnownMachines:    req.KnownMachines,
		PasswordHash:     hashedPassword,
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}

	// Validate user entity
	if err := user.Validate(); err != nil {
		return nil, fmt.Errorf("user validation error: %w", err)
	}

	// Create user in repository
	createdUser, err := uc.userRepository.Create(ctx, user)
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	uc.logger.Infof("User created successfully: ID=%d, Email=%s, Role=%s", 
		createdUser.ID, createdUser.Email, createdUser.Role)

	return createdUser, nil
}

// GetUserByID retrieves user by ID
func (uc *UserUseCaseImpl) GetUserByID(ctx context.Context, id int64) (*entities.User, error) {
	if id <= 0 {
		return nil, fmt.Errorf("invalid user ID: %d", id)
	}

	user, err := uc.userRepository.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get user by ID: %w", err)
	}

	if user == nil {
		return nil, fmt.Errorf("user with ID %d not found", id)
	}

	return user, nil
}

// GetUserByEmail retrieves user by email
func (uc *UserUseCaseImpl) GetUserByEmail(ctx context.Context, email string) (*entities.User, error) {
	if email == "" {
		return nil, fmt.Errorf("email is required")
	}

	email = strings.ToLower(strings.TrimSpace(email))

	user, err := uc.userRepository.GetByEmail(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("failed to get user by email: %w", err)
	}

	if user == nil {
		return nil, fmt.Errorf("user with email %s not found", email)
	}

	return user, nil
}

// UpdateUser updates an existing user
func (uc *UserUseCaseImpl) UpdateUser(ctx context.Context, id int64, req *UpdateUserRequest) (*entities.User, error) {
	// Get existing user
	user, err := uc.GetUserByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Validate request
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("validation error: %w", err)
	}

	// Update fields if provided
	if req.Name != "" {
		user.Name = req.Name
	}
	if req.Surname != "" {
		user.Surname = req.Surname
	}
	if req.Email != "" {
		newEmail := strings.ToLower(strings.TrimSpace(req.Email))
		if newEmail != user.Email {
			// Check if new email is already taken
			existingUser, err := uc.userRepository.GetByEmail(ctx, newEmail)
			if err != nil {
				return nil, fmt.Errorf("failed to check existing email: %w", err)
			}
			if existingUser != nil && existingUser.ID != user.ID {
				return nil, fmt.Errorf("email %s is already taken", newEmail)
			}
			user.Email = newEmail
		}
	}
	if req.Phone != "" {
		user.Phone = req.Phone
	}
	if req.Role != "" {
		user.Role = req.Role
	}
	if req.CompanyName != nil {
		user.CompanyName = *req.CompanyName
	}
	if req.ExperienceYears != nil {
		user.ExperienceYears = *req.ExperienceYears
	}
	if req.Specialization != nil {
		user.Specialization = *req.Specialization
	}
	if req.PrimaryEquipment != nil {
		user.PrimaryEquipment = *req.PrimaryEquipment
	}
	if req.WorkTypes != nil {
		user.WorkTypes = *req.WorkTypes
	}
	if req.KnownMachines != nil {
		user.KnownMachines = *req.KnownMachines
	}

	// Update password if provided
	if req.Password != "" {
		hashedPassword, err := auth.HashPassword(req.Password)
		if err != nil {
			return nil, fmt.Errorf("failed to hash password: %w", err)
		}
		user.PasswordHash = hashedPassword
	}

	user.UpdatedAt = time.Now()

	// Validate updated user
	if err := user.Validate(); err != nil {
		return nil, fmt.Errorf("user validation error: %w", err)
	}

	// Update in repository
	updatedUser, err := uc.userRepository.Update(ctx, user)
	if err != nil {
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	uc.logger.Infof("User updated successfully: ID=%d", updatedUser.ID)

	return updatedUser, nil
}

// DeleteUser deletes a user by ID
func (uc *UserUseCaseImpl) DeleteUser(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("invalid user ID: %d", id)
	}

	// Check if user exists
	user, err := uc.userRepository.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get user: %w", err)
	}
	if user == nil {
		return fmt.Errorf("user with ID %d not found", id)
	}

	// Delete user
	if err := uc.userRepository.Delete(ctx, id); err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	uc.logger.Infof("User deleted successfully: ID=%d", id)

	return nil
}

// ListUsers retrieves users with filtering and pagination
func (uc *UserUseCaseImpl) ListUsers(ctx context.Context, filter entities.UserFilter) ([]*entities.User, int64, error) {
	// Validate filter
	if filter.Limit < 0 || filter.Offset < 0 {
		return nil, 0, fmt.Errorf("invalid pagination parameters")
	}

	// Set default limit if not provided
	if filter.Limit == 0 {
		filter.Limit = 20 // Default page size
	}

	// Maximum limit to prevent abuse
	if filter.Limit > 100 {
		filter.Limit = 100
	}

	// Get users
	users, err := uc.userRepository.List(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list users: %w", err)
	}

	// Get total count
	total, err := uc.userRepository.Count(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count users: %w", err)
	}

	return users, total, nil
}

// GetUsersByRole retrieves users by role
func (uc *UserUseCaseImpl) GetUsersByRole(ctx context.Context, role string) ([]*entities.User, error) {
	if role == "" {
		return nil, fmt.Errorf("role is required")
	}

	// Validate role
	validRoles := []string{"customer", "engineer", "admin"}
	isValidRole := false
	for _, validRole := range validRoles {
		if role == validRole {
			isValidRole = true
			break
		}
	}
	if !isValidRole {
		return nil, fmt.Errorf("invalid role: %s", role)
	}

	users, err := uc.userRepository.GetByRole(ctx, role)
	if err != nil {
		return nil, fmt.Errorf("failed to get users by role: %w", err)
	}

	return users, nil
}

// ChangePassword changes user password
func (uc *UserUseCaseImpl) ChangePassword(ctx context.Context, userID int64, oldPassword, newPassword string) error {
	// Get user
	user, err := uc.GetUserByID(ctx, userID)
	if err != nil {
		return err
	}

	// Verify old password
	if err := auth.VerifyPassword(oldPassword, user.PasswordHash); err != nil {
		return fmt.Errorf("invalid current password")
	}

	// Hash new password
	hashedPassword, err := auth.HashPassword(newPassword)
	if err != nil {
		return fmt.Errorf("failed to hash new password: %w", err)
	}

	// Update password
	user.PasswordHash = hashedPassword
	user.UpdatedAt = time.Now()

	_, err = uc.userRepository.Update(ctx, user)
	if err != nil {
		return fmt.Errorf("failed to update password: %w", err)
	}

	uc.logger.Infof("Password changed successfully for user ID=%d", userID)

	return nil
}
