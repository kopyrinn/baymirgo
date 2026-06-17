package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/Olzzhas/baimir-go/internal/entities"
	"github.com/Olzzhas/baimir-go/internal/middleware"
	"github.com/Olzzhas/baimir-go/internal/usecases"
	"github.com/Olzzhas/baimir-go/pkg/logger"
	"github.com/gin-gonic/gin"
)

// UserHandler handles user-related HTTP requests
type UserHandler struct {
	userUseCase *usecases.UserUseCaseImpl
	logger      *logger.Logger
}

// NewUserHandler creates a new user handler
func NewUserHandler(userUseCase *usecases.UserUseCaseImpl, logger *logger.Logger) *UserHandler {
	return &UserHandler{
		userUseCase: userUseCase,
		logger:      logger,
	}
}

// UserListResponse represents paginated user list response
type UserListResponse struct {
	Users      []*UserResponse `json:"users"`
	Total      int64           `json:"total"`
	Page       int             `json:"page"`
	PageSize   int             `json:"page_size"`
	TotalPages int             `json:"total_pages"`
}

// PublicEngineerProfileResponse represents a safe public engineer profile for customers
type PublicEngineerProfileResponse struct {
	ID               int64     `json:"id"`
	Name             string    `json:"name"`
	Surname          string    `json:"surname"`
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

func buildPublicEngineerProfileResponse(user *entities.User) *PublicEngineerProfileResponse {
	return &PublicEngineerProfileResponse{
		ID:               user.ID,
		Name:             user.Name,
		Surname:          user.Surname,
		Role:             user.Role,
		CompanyName:      user.CompanyName,
		ExperienceYears:  user.ExperienceYears,
		Specialization:   user.Specialization,
		PrimaryEquipment: user.PrimaryEquipment,
		WorkTypes:        user.WorkTypes,
		KnownMachines:    user.KnownMachines,
		CreatedAt:        user.CreatedAt,
		UpdatedAt:        user.UpdatedAt,
	}
}

// CreateUser handles POST /users
func (h *UserHandler) CreateUser(c *gin.Context) {
	var req usecases.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warnf("Invalid create user request: %v", err)
		c.JSON(http.StatusBadRequest, Response{Success: false,
			Error: "Invalid request data",
		})
		return
	}

	// Create user
	user, err := h.userUseCase.CreateUser(c.Request.Context(), &req)
	if err != nil {
		h.logger.Errorf("Failed to create user: %v", err)
		c.JSON(http.StatusBadRequest, Response{Success: false,
			Error:   "create_failed",
			Message: err.Error(),
		})
		return
	}

	// Return created user
	c.JSON(http.StatusCreated, gin.H{
		"user": &UserResponse{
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
		"message": "User created successfully",
	})
}

// GetUser handles GET /users/:id
func (h *UserHandler) GetUser(c *gin.Context) {
	idStr := c.Param("id")

	// Handle "me" as current user
	var userID int64
	var err error

	if idStr == "me" {
		currentUserID, exists := middleware.GetCurrentUserID(c)
		if !exists {
			c.JSON(http.StatusUnauthorized, Response{Success: false,
				Error: "Authentication required",
			})
			return
		}
		userID = currentUserID
	} else {
		userID, err = strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, Response{Success: false,
				Error: "Invalid user ID",
			})
			return
		}
	}

	// Check permissions - users can only view their own profile unless they're admin
	currentUserID, _ := middleware.GetCurrentUserID(c)
	currentUserRole, _ := middleware.GetCurrentUserRole(c)

	if currentUserID != userID && currentUserRole != "admin" {
		c.JSON(http.StatusForbidden, Response{Success: false,
			Error: "Access denied",
		})
		return
	}

	// Get user
	user, err := h.userUseCase.GetUserByID(c.Request.Context(), userID)
	if err != nil {
		h.logger.Errorf("Failed to get user %d: %v", userID, err)
		c.JSON(http.StatusNotFound, Response{Success: false,
			Error: "User not found",
		})
		return
	}

	// Return user
	c.JSON(http.StatusOK, gin.H{
		"user": &UserResponse{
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

// GetPublicEngineerProfile handles GET /engineers/:id/profile
func (h *UserHandler) GetPublicEngineerProfile(c *gin.Context) {
	engineerID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{Success: false,
			Error: "Invalid engineer ID",
		})
		return
	}

	engineer, err := h.userUseCase.GetUserByID(c.Request.Context(), engineerID)
	if err != nil || engineer == nil {
		h.logger.Errorf("Failed to get engineer %d: %v", engineerID, err)
		c.JSON(http.StatusNotFound, Response{Success: false,
			Error: "Engineer not found",
		})
		return
	}

	if engineer.Role != string(entities.RoleEngineer) {
		c.JSON(http.StatusNotFound, Response{Success: false,
			Error: "Engineer not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"engineer": buildPublicEngineerProfileResponse(engineer),
	})
}

// ListPublicEngineers handles GET /engineers and GET /users/engineers.
func (h *UserHandler) ListPublicEngineers(c *gin.Context) {
	engineers, err := h.userUseCase.GetUsersByRole(c.Request.Context(), string(entities.RoleEngineer))
	if err != nil {
		h.logger.Errorf("Failed to list public engineers: %v", err)
		c.JSON(http.StatusInternalServerError, Response{Success: false,
			Error: "Failed to retrieve engineers",
		})
		return
	}

	responses := make([]*PublicEngineerProfileResponse, 0, len(engineers))
	for _, engineer := range engineers {
		responses = append(responses, buildPublicEngineerProfileResponse(engineer))
	}

	c.JSON(http.StatusOK, gin.H{
		"engineers": responses,
		"total":     len(responses),
	})
}

// UpdateUser handles PUT /users/:id
func (h *UserHandler) UpdateUser(c *gin.Context) {
	idStr := c.Param("id")

	// Handle "me" as current user
	var userID int64
	var err error

	if idStr == "me" {
		currentUserID, exists := middleware.GetCurrentUserID(c)
		if !exists {
			c.JSON(http.StatusUnauthorized, Response{Success: false,
				Error: "Authentication required",
			})
			return
		}
		userID = currentUserID
	} else {
		userID, err = strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, Response{Success: false,
				Error: "Invalid user ID",
			})
			return
		}
	}

	// Check permissions - users can only update their own profile unless they're admin
	currentUserID, _ := middleware.GetCurrentUserID(c)
	currentUserRole, _ := middleware.GetCurrentUserRole(c)

	if currentUserID != userID && currentUserRole != "admin" {
		c.JSON(http.StatusForbidden, Response{Success: false,
			Error: "Access denied",
		})
		return
	}

	var req usecases.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warnf("Invalid update user request: %v", err)
		c.JSON(http.StatusBadRequest, Response{Success: false,
			Error: "Invalid request data",
		})
		return
	}

	// Non-admin users cannot change their role
	if currentUserRole != "admin" && req.Role != "" {
		c.JSON(http.StatusForbidden, Response{Success: false,
			Error: "Only administrators can change user roles",
		})
		return
	}

	// Update user
	user, err := h.userUseCase.UpdateUser(c.Request.Context(), userID, &req)
	if err != nil {
		h.logger.Errorf("Failed to update user %d: %v", userID, err)
		c.JSON(http.StatusBadRequest, Response{Success: false,
			Error:   "update_failed",
			Message: err.Error(),
		})
		return
	}

	// Return updated user
	c.JSON(http.StatusOK, gin.H{
		"user": &UserResponse{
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
		"message": "User updated successfully",
	})
}

// DeleteUser handles DELETE /users/:id
func (h *UserHandler) DeleteUser(c *gin.Context) {
	idStr := c.Param("id")
	userID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{Success: false,
			Error: "Invalid user ID",
		})
		return
	}

	// Only admins can delete users
	if !middleware.IsAdmin(c) {
		c.JSON(http.StatusForbidden, Response{Success: false,
			Error: "Only administrators can delete users",
		})
		return
	}

	// Prevent self-deletion
	currentUserID, _ := middleware.GetCurrentUserID(c)
	if currentUserID == userID {
		c.JSON(http.StatusBadRequest, Response{Success: false,
			Error: "Cannot delete your own account",
		})
		return
	}

	// Delete user
	if err := h.userUseCase.DeleteUser(c.Request.Context(), userID); err != nil {
		h.logger.Errorf("Failed to delete user %d: %v", userID, err)
		c.JSON(http.StatusBadRequest, Response{Success: false,
			Error:   "delete_failed",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "User deleted successfully",
	})
}

// ListUsers handles GET /users
func (h *UserHandler) ListUsers(c *gin.Context) {
	// Only admins can list all users
	if !middleware.IsAdmin(c) {
		c.JSON(http.StatusForbidden, Response{Success: false,
			Error: "Only administrators can list users",
		})
		return
	}

	// Parse query parameters
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	role := c.Query("role")
	email := c.Query("email")
	name := c.Query("name")

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	// Create filter
	filter := entities.UserFilter{
		Role:   role,
		Email:  email,
		Name:   name,
		Limit:  int64(pageSize),
		Offset: int64((page - 1) * pageSize),
	}

	// Get users
	users, total, err := h.userUseCase.ListUsers(c.Request.Context(), filter)
	if err != nil {
		h.logger.Errorf("Failed to list users: %v", err)
		c.JSON(http.StatusInternalServerError, Response{Success: false,
			Error: "Failed to retrieve users",
		})
		return
	}

	// Convert to response format
	userResponses := make([]*UserResponse, len(users))
	for i, user := range users {
		userResponses[i] = &UserResponse{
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
		}
	}

	totalPages := int((total + int64(pageSize) - 1) / int64(pageSize))

	c.JSON(http.StatusOK, UserListResponse{
		Users:      userResponses,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	})
}

// ChangePasswordRequest represents password change request
type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required,min=8"`
}

// ChangePassword handles POST /users/:id/change-password
func (h *UserHandler) ChangePassword(c *gin.Context) {
	idStr := c.Param("id")

	// Handle "me" as current user
	var userID int64
	var err error

	if idStr == "me" {
		currentUserID, exists := middleware.GetCurrentUserID(c)
		if !exists {
			c.JSON(http.StatusUnauthorized, Response{Success: false,
				Error: "Authentication required",
			})
			return
		}
		userID = currentUserID
	} else {
		userID, err = strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, Response{Success: false,
				Error: "Invalid user ID",
			})
			return
		}
	}

	// Check permissions - users can only change their own password
	currentUserID, _ := middleware.GetCurrentUserID(c)
	if currentUserID != userID {
		c.JSON(http.StatusForbidden, Response{Success: false,
			Error: "You can only change your own password",
		})
		return
	}

	var req ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warnf("Invalid change password request: %v", err)
		c.JSON(http.StatusBadRequest, Response{Success: false,
			Error: "Invalid request data",
		})
		return
	}

	// Change password
	if err := h.userUseCase.ChangePassword(c.Request.Context(), userID, req.CurrentPassword, req.NewPassword); err != nil {
		h.logger.Errorf("Failed to change password for user %d: %v", userID, err)
		c.JSON(http.StatusBadRequest, Response{Success: false,
			Error:   "password_change_failed",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Password changed successfully",
	})
}
