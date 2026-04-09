package handlers

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/Olzzhas/baimir-go/internal/entities"
	"github.com/Olzzhas/baimir-go/pkg/auth"
	"github.com/Olzzhas/baimir-go/pkg/logger"
)

// AuthHandler handles authentication-related requests
type AuthHandler struct {
	userRepository entities.UserRepository
	jwtManager     *auth.JWTManager
	logger         *logger.Logger
}

// NewAuthHandler creates a new auth handler
func NewAuthHandler(userRepo entities.UserRepository, jwtManager *auth.JWTManager, logger *logger.Logger) *AuthHandler {
	return &AuthHandler{
		userRepository: userRepo,
		jwtManager:     jwtManager,
		logger:         logger,
	}
}

// RegisterRequest represents user registration request
type RegisterRequest struct {
	Name             string `json:"name" binding:"required,min=2,max=100"`
	Surname          string `json:"surname" binding:"required,min=2,max=100"`
	Email            string `json:"email" binding:"required,email"`
	Phone            string `json:"phone" binding:"required,min=10,max=20"`
	Password         string `json:"password" binding:"required,min=8"`
	Role             string `json:"role" binding:"required,oneof=customer engineer admin"`
	CompanyName      string `json:"company_name"`
	ExperienceYears  int    `json:"experience_years"`
	Specialization   string `json:"specialization"`
	PrimaryEquipment string `json:"primary_equipment"`
	WorkTypes        string `json:"work_types"`
	KnownMachines    string `json:"known_machines"`
}

// LoginRequest represents user login request
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// AuthResponse represents authentication response
type AuthResponse struct {
	User         *UserResponse    `json:"user"`
	TokenPair    *auth.TokenPair  `json:"tokens"`
	Message      string           `json:"message"`
}

// UserResponse represents user data in response
type UserResponse struct {
	ID               int64     `json:"id"`
	Name             string    `json:"name"`
	Surname          string    `json:"surname"`
	Email            string    `json:"email"`
	Phone            string    `json:"phone"`
	Role             string    `json:"role"`
	CompanyName      string    `json:"company_name"`
	ExperienceYears  int       `json:"experience_years"`
	Specialization   string    `json:"specialization"`
	PrimaryEquipment string    `json:"primary_equipment"`
	WorkTypes        string    `json:"work_types"`
	KnownMachines    string    `json:"known_machines"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// Register handles user registration
func (h *AuthHandler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warnf("Invalid registration request: %v", err)
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error: "Invalid request data: " + err.Error(),
		})
		return
	}

	// Normalize email
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))

	// Validate password strength
	if auth.IsPasswordCompromised(req.Password) {
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "Password is too common and easily guessable",
		})
		return
	}

	strength := auth.PasswordStrength(req.Password)
	if strength < 50 {
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "Password is too weak. Please use a stronger password",
		})
		return
	}

	// Check if user already exists
	existingUser, err := h.userRepository.GetByEmail(c.Request.Context(), req.Email)
	if err == nil && existingUser != nil {
		h.logger.Warnf("Registration attempt with existing email: %s", req.Email)
		c.JSON(http.StatusConflict, Response{Success: false,
			Error: "User with this email already exists",
		})
		return
	}

	// Hash password
	hashedPassword, err := auth.HashPassword(req.Password)
	if err != nil {
		h.logger.Errorf("Failed to hash password: %v", err)
		c.JSON(http.StatusInternalServerError, Response{Success: false,
			Error: "Failed to process password",
		})
		return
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
		h.logger.Warnf("User validation failed: %v", err)
		c.JSON(http.StatusBadRequest, Response{Success: false,
			Error: "validation_error",
			Message: err.Error(),
		})
		return
	}

	// Save user to database
	createdUser, err := h.userRepository.Create(c.Request.Context(), user)
	if err != nil {
		h.logger.Errorf("Failed to create user: %v", err)
		c.JSON(http.StatusInternalServerError, Response{Success: false,
			Error: "Failed to create user account",
		})
		return
	}

	// Generate JWT tokens
	tokenPair, err := h.jwtManager.GenerateTokenPair(createdUser.ID, createdUser.Email, createdUser.Role)
	if err != nil {
		h.logger.Errorf("Failed to generate tokens: %v", err)
		c.JSON(http.StatusInternalServerError, Response{Success: false,
			Error: "Failed to generate authentication tokens",
		})
		return
	}

	h.logger.Infof("User registered successfully: ID=%d, Email=%s, Role=%s", 
		createdUser.ID, createdUser.Email, createdUser.Role)

	// Return success response
	c.JSON(http.StatusCreated, AuthResponse{
		User: &UserResponse{
			ID:               createdUser.ID,
			Name:             createdUser.Name,
			Surname:          createdUser.Surname,
			Email:            createdUser.Email,
			Phone:            createdUser.Phone,
			Role:             createdUser.Role,
			CompanyName:      createdUser.CompanyName,
			ExperienceYears:  createdUser.ExperienceYears,
			Specialization:   createdUser.Specialization,
			PrimaryEquipment: createdUser.PrimaryEquipment,
			WorkTypes:        createdUser.WorkTypes,
			KnownMachines:    createdUser.KnownMachines,
			CreatedAt:        createdUser.CreatedAt,
			UpdatedAt:        createdUser.UpdatedAt,
		},
		TokenPair: tokenPair,
		Message:   "User registered successfully",
	})
}

// Login handles user authentication
func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warnf("Invalid login request: %v", err)
		c.JSON(http.StatusBadRequest, Response{Success: false,
			Error: "Invalid request data",
		})
		return
	}

	// Normalize email
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))

	// Get user by email
	user, err := h.userRepository.GetByEmail(c.Request.Context(), req.Email)
	if err != nil || user == nil {
		h.logger.Warnf("Login attempt with non-existent email: %s", req.Email)
		c.JSON(http.StatusUnauthorized, Response{Success: false,
			Error: "Invalid email or password",
		})
		return
	}

	// Verify password
	if err := auth.VerifyPassword(req.Password, user.PasswordHash); err != nil {
		h.logger.Warnf("Invalid password for user: %s", req.Email)
		c.JSON(http.StatusUnauthorized, Response{Success: false,
			Error: "Invalid email or password",
		})
		return
	}

	// Generate JWT tokens
	tokenPair, err := h.jwtManager.GenerateTokenPair(user.ID, user.Email, user.Role)
	if err != nil {
		h.logger.Errorf("Failed to generate tokens for user %s: %v", req.Email, err)
		c.JSON(http.StatusInternalServerError, Response{Success: false,
			Error: "Failed to generate authentication tokens",
		})
		return
	}

	h.logger.Infof("User logged in successfully: ID=%d, Email=%s, Role=%s", 
		user.ID, user.Email, user.Role)

	// Return success response
	c.JSON(http.StatusOK, AuthResponse{
		User: &UserResponse{
			ID:               user.ID,
			Name:             user.Name,
			Surname:          user.Surname,
			Email:            user.Email,
			Phone:            user.Phone,
			Role:             user.Role,
			CompanyName:      user.CompanyName,
			ExperienceYears:  user.ExperienceYears,
			Specialization:   user.Specialization,
			PrimaryEquipment: user.PrimaryEquipment,
			WorkTypes:        user.WorkTypes,
			KnownMachines:    user.KnownMachines,
			CreatedAt:        user.CreatedAt,
			UpdatedAt:        user.UpdatedAt,
		},
		TokenPair: tokenPair,
		Message:   "Login successful",
	})
}

// RefreshTokenRequest represents refresh token request
type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// RefreshToken handles token refresh
func (h *AuthHandler) RefreshToken(c *gin.Context) {
	var req RefreshTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warnf("Invalid refresh token request: %v", err)
		c.JSON(http.StatusBadRequest, Response{Success: false,
			Error: "Invalid request data",
		})
		return
	}

	// Refresh access token using refresh token
	tokenPair, err := h.jwtManager.RefreshAccessToken(req.RefreshToken)
	if err != nil {
		h.logger.Warnf("Failed to refresh token: %v", err)
		c.JSON(http.StatusUnauthorized, Response{Success: false,
			Error: "Invalid or expired refresh token",
		})
		return
	}

	h.logger.Debugf("Token refreshed successfully")

	// Return new token pair
	c.JSON(http.StatusOK, gin.H{
		"tokens":  tokenPair,
		"message": "Token refreshed successfully",
	})
}

// Logout handles user logout (token invalidation)
func (h *AuthHandler) Logout(c *gin.Context) {
	// In a production system, you might want to:
	// 1. Add token to blacklist
	// 2. Store blacklisted tokens in Redis with expiration
	// 3. Check blacklist in JWT validation middleware

	// For now, we'll just return success
	// The client should remove the tokens from storage

	h.logger.Debugf("User logged out")

	c.JSON(http.StatusOK, gin.H{
		"message": "Logout successful",
	})
}

// GetProfile returns current user profile
func (h *AuthHandler) GetProfile(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, Response{Success: false,
			Error: "User not authenticated",
		})
		return
	}

	userIDInt64, ok := userID.(int64)
	if !ok {
		c.JSON(http.StatusInternalServerError, Response{Success: false,
			Error: "Invalid user ID type",
		})
		return
	}

	// Get user from database
	user, err := h.userRepository.GetByID(c.Request.Context(), userIDInt64)
	if err != nil || user == nil {
		h.logger.Errorf("Failed to get user profile: %v", err)
		c.JSON(http.StatusNotFound, Response{Success: false,
			Error: "User not found",
		})
		return
	}

	// Return user profile
	c.JSON(http.StatusOK, gin.H{
		"user": UserResponse{
			ID:               user.ID,
			Name:             user.Name,
			Surname:          user.Surname,
			Email:            user.Email,
			Phone:            user.Phone,
			Role:             user.Role,
			CompanyName:      user.CompanyName,
			ExperienceYears:  user.ExperienceYears,
			Specialization:   user.Specialization,
			PrimaryEquipment: user.PrimaryEquipment,
			WorkTypes:        user.WorkTypes,
			KnownMachines:    user.KnownMachines,
			CreatedAt:        user.CreatedAt,
			UpdatedAt:        user.UpdatedAt,
		},
	})
}
