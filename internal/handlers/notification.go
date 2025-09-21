package handlers

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/Olzzhas/baimir-go/internal/entities"
	"github.com/Olzzhas/baimir-go/pkg/logger"
)

// NotificationUseCase defines the interface for notification business logic
type NotificationUseCase interface {
	// Basic operations
	CreateNotification(ctx context.Context, notification *entities.Notification, userID int64, userRole string) (*entities.Notification, error)
	GetNotification(ctx context.Context, id int64, userID int64, userRole string) (*entities.Notification, error)
	UpdateNotification(ctx context.Context, notification *entities.Notification, userID int64, userRole string) (*entities.Notification, error)
	DeleteNotification(ctx context.Context, id int64, userID int64, userRole string) error

	// List and search operations
	ListNotifications(ctx context.Context, filter entities.NotificationFilter, userID int64, userRole string) ([]*entities.Notification, int64, error)
	GetUserNotifications(ctx context.Context, targetUserID int64, userID int64, userRole string, limit, offset int64) ([]*entities.Notification, error)
	GetUnreadNotifications(ctx context.Context, targetUserID int64, userID int64, userRole string, limit, offset int64) ([]*entities.Notification, error)
	GetUnreadCount(ctx context.Context, targetUserID int64, userID int64, userRole string) (int64, error)

	// Status operations
	MarkAsRead(ctx context.Context, id int64, userID int64, userRole string) error
	MarkAsUnread(ctx context.Context, id int64, userID int64, userRole string) error
	MarkAllAsRead(ctx context.Context, targetUserID int64, userID int64, userRole string) error
	HideNotification(ctx context.Context, id int64, userID int64, userRole string) error

	// Bulk operations
	CreateBulkNotifications(ctx context.Context, notifications []*entities.Notification, userID int64, userRole string) error
	CleanupExpiredNotifications(ctx context.Context, userID int64, userRole string) (int64, error)

	// Statistics
	GetNotificationStats(ctx context.Context, targetUserID *int64, userID int64, userRole string) (map[string]interface{}, error)

	// System notifications (for internal use)
	CreateSystemNotification(ctx context.Context, userID int64, title, message string, notificationType entities.NotificationType, priority entities.NotificationPriority) (*entities.Notification, error)
	NotifyRequestCreated(ctx context.Context, request *entities.Request) error
	NotifyOfferReceived(ctx context.Context, offer *entities.Offer) error
	NotifyOfferAccepted(ctx context.Context, offer *entities.Offer) error
	NotifyRepairCompleted(ctx context.Context, repairHistory *entities.RepairHistory) error
	NotifyNewMessage(ctx context.Context, message *entities.Message) error
}

// NotificationHandler handles HTTP requests for notifications
type NotificationHandler struct {
	notificationUseCase NotificationUseCase
	logger              *logger.Logger
}

// NewNotificationHandler creates a new notification handler
func NewNotificationHandler(notificationUseCase NotificationUseCase, logger *logger.Logger) *NotificationHandler {
	return &NotificationHandler{
		notificationUseCase: notificationUseCase,
		logger:              logger,
	}
}

// CreateNotificationRequest represents the request body for creating a notification
type CreateNotificationRequest struct {
	UserID     int64                            `json:"user_id" binding:"required"`
	Type       entities.NotificationType        `json:"type" binding:"required"`
	Priority   entities.NotificationPriority    `json:"priority"`
	Title      string                           `json:"title" binding:"required"`
	Message    string                           `json:"message" binding:"required"`
	EntityType string                           `json:"entity_type" binding:"required"`
	EntityID   *int64                           `json:"entity_id,omitempty"`
	ActionURL  string                           `json:"action_url"`
	ActionText string                           `json:"action_text"`
	Metadata   string                           `json:"metadata"`
	ExpiresAt  *time.Time                       `json:"expires_at,omitempty"`
}

// UpdateNotificationRequest represents the request body for updating a notification
type UpdateNotificationRequest struct {
	Status     entities.NotificationStatus   `json:"status"`
	Priority   entities.NotificationPriority `json:"priority"`
	Title      string                        `json:"title"`
	Message    string                        `json:"message"`
	ActionURL  string                        `json:"action_url"`
	ActionText string                        `json:"action_text"`
	Metadata   string                        `json:"metadata"`
	ExpiresAt  *time.Time                    `json:"expires_at,omitempty"`
}

// NotificationResponse represents the response structure for notifications
type NotificationResponse struct {
	Notification *entities.Notification `json:"notification"`
}

// NotificationListResponse represents the response structure for notification lists
type NotificationListResponse struct {
	Notifications []*entities.Notification `json:"notifications"`
	Total         int64                    `json:"total"`
	Limit         int64                    `json:"limit"`
	Offset        int64                    `json:"offset"`
}

// CreateNotification creates a new notification
func (h *NotificationHandler) CreateNotification(c *gin.Context) {
	var req CreateNotificationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body", "details": err.Error()})
		return
	}

	// Get user info from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userRole, exists := c.Get("user_role")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User role not found"})
		return
	}

	// Create notification entity
	notification := &entities.Notification{
		UserID:     req.UserID,
		Type:       req.Type,
		Status:     entities.NotificationStatusUnread, // Set default status
		Priority:   req.Priority,
		Title:      req.Title,
		Message:    req.Message,
		EntityType: req.EntityType,
		EntityID:   req.EntityID,
		ActionURL:  req.ActionURL,
		ActionText: req.ActionText,
		Metadata:   req.Metadata,
		ExpiresAt:  req.ExpiresAt,
	}

	// Set default priority if not provided
	if notification.Priority == "" {
		notification.Priority = entities.NotificationPriorityNormal
	}

	// Set default metadata if not provided
	if notification.Metadata == "" {
		notification.Metadata = "{}"
	}

	// Create notification
	createdNotification, err := h.notificationUseCase.CreateNotification(
		c.Request.Context(),
		notification,
		userID.(int64),
		userRole.(string),
	)
	if err != nil {
		h.logger.Errorf("Failed to create notification: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create notification", "details": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, NotificationResponse{Notification: createdNotification})
}

// GetNotification retrieves a notification by ID
func (h *NotificationHandler) GetNotification(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid notification ID"})
		return
	}

	// Get user info from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userRole, exists := c.Get("user_role")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User role not found"})
		return
	}

	// Get notification
	notification, err := h.notificationUseCase.GetNotification(
		c.Request.Context(),
		id,
		userID.(int64),
		userRole.(string),
	)
	if err != nil {
		h.logger.Errorf("Failed to get notification %d: %v", id, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get notification", "details": err.Error()})
		return
	}

	if notification == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Notification not found"})
		return
	}

	c.JSON(http.StatusOK, NotificationResponse{Notification: notification})
}

// UpdateNotification updates an existing notification
func (h *NotificationHandler) UpdateNotification(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid notification ID"})
		return
	}

	var req UpdateNotificationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body", "details": err.Error()})
		return
	}

	// Get user info from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userRole, exists := c.Get("user_role")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User role not found"})
		return
	}

	// Create notification entity with updated fields
	notification := &entities.Notification{
		ID:         id,
		Status:     req.Status,
		Priority:   req.Priority,
		Title:      req.Title,
		Message:    req.Message,
		ActionURL:  req.ActionURL,
		ActionText: req.ActionText,
		Metadata:   req.Metadata,
		ExpiresAt:  req.ExpiresAt,
	}

	// Update notification
	updatedNotification, err := h.notificationUseCase.UpdateNotification(
		c.Request.Context(),
		notification,
		userID.(int64),
		userRole.(string),
	)
	if err != nil {
		h.logger.Errorf("Failed to update notification %d: %v", id, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update notification", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, NotificationResponse{Notification: updatedNotification})
}

// DeleteNotification deletes a notification
func (h *NotificationHandler) DeleteNotification(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid notification ID"})
		return
	}

	// Get user info from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userRole, exists := c.Get("user_role")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User role not found"})
		return
	}

	// Delete notification
	err = h.notificationUseCase.DeleteNotification(
		c.Request.Context(),
		id,
		userID.(int64),
		userRole.(string),
	)
	if err != nil {
		h.logger.Errorf("Failed to delete notification %d: %v", id, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete notification", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Notification deleted successfully"})
}

// ListNotifications lists notifications with filtering and pagination
func (h *NotificationHandler) ListNotifications(c *gin.Context) {
	// Get user info from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userRole, exists := c.Get("user_role")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User role not found"})
		return
	}

	// Parse query parameters
	filter := entities.NotificationFilter{}

	if targetUserIDStr := c.Query("user_id"); targetUserIDStr != "" {
		if targetUserID, err := strconv.ParseInt(targetUserIDStr, 10, 64); err == nil {
			filter.UserID = &targetUserID
		}
	}

	if typeStr := c.Query("type"); typeStr != "" {
		notificationType := entities.NotificationType(typeStr)
		filter.Type = &notificationType
	}

	if statusStr := c.Query("status"); statusStr != "" {
		status := entities.NotificationStatus(statusStr)
		filter.Status = &status
	}

	if priorityStr := c.Query("priority"); priorityStr != "" {
		priority := entities.NotificationPriority(priorityStr)
		filter.Priority = &priority
	}

	if entityType := c.Query("entity_type"); entityType != "" {
		filter.EntityType = &entityType
	}

	if entityIDStr := c.Query("entity_id"); entityIDStr != "" {
		if entityID, err := strconv.ParseInt(entityIDStr, 10, 64); err == nil {
			filter.EntityID = &entityID
		}
	}

	if search := c.Query("search"); search != "" {
		filter.Search = search
	}

	// Parse pagination
	limit := int64(20) // default
	if limitStr := c.Query("limit"); limitStr != "" {
		if parsedLimit, err := strconv.ParseInt(limitStr, 10, 64); err == nil && parsedLimit > 0 {
			limit = parsedLimit
		}
	}

	offset := int64(0) // default
	if offsetStr := c.Query("offset"); offsetStr != "" {
		if parsedOffset, err := strconv.ParseInt(offsetStr, 10, 64); err == nil && parsedOffset >= 0 {
			offset = parsedOffset
		}
	}

	filter.Limit = limit
	filter.Offset = offset

	// Get notifications
	notifications, total, err := h.notificationUseCase.ListNotifications(
		c.Request.Context(),
		filter,
		userID.(int64),
		userRole.(string),
	)
	if err != nil {
		h.logger.Errorf("Failed to list notifications: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list notifications", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, NotificationListResponse{
		Notifications: notifications,
		Total:         total,
		Limit:         limit,
		Offset:        offset,
	})
}

// GetUserNotifications gets notifications for a specific user
func (h *NotificationHandler) GetUserNotifications(c *gin.Context) {
	targetUserIDStr := c.Param("user_id")
	targetUserID, err := strconv.ParseInt(targetUserIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	// Get user info from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userRole, exists := c.Get("user_role")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User role not found"})
		return
	}

	// Parse pagination
	limit := int64(20) // default
	if limitStr := c.Query("limit"); limitStr != "" {
		if parsedLimit, err := strconv.ParseInt(limitStr, 10, 64); err == nil && parsedLimit > 0 {
			limit = parsedLimit
		}
	}

	offset := int64(0) // default
	if offsetStr := c.Query("offset"); offsetStr != "" {
		if parsedOffset, err := strconv.ParseInt(offsetStr, 10, 64); err == nil && parsedOffset >= 0 {
			offset = parsedOffset
		}
	}

	// Get user notifications
	notifications, err := h.notificationUseCase.GetUserNotifications(
		c.Request.Context(),
		targetUserID,
		userID.(int64),
		userRole.(string),
		limit,
		offset,
	)
	if err != nil {
		h.logger.Errorf("Failed to get user notifications for user %d: %v", targetUserID, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get user notifications", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"notifications": notifications,
		"limit":         limit,
		"offset":        offset,
	})
}

// GetUnreadNotifications gets unread notifications for a specific user
func (h *NotificationHandler) GetUnreadNotifications(c *gin.Context) {
	targetUserIDStr := c.Param("user_id")
	targetUserID, err := strconv.ParseInt(targetUserIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	// Get user info from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userRole, exists := c.Get("user_role")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User role not found"})
		return
	}

	// Parse pagination
	limit := int64(20) // default
	if limitStr := c.Query("limit"); limitStr != "" {
		if parsedLimit, err := strconv.ParseInt(limitStr, 10, 64); err == nil && parsedLimit > 0 {
			limit = parsedLimit
		}
	}

	offset := int64(0) // default
	if offsetStr := c.Query("offset"); offsetStr != "" {
		if parsedOffset, err := strconv.ParseInt(offsetStr, 10, 64); err == nil && parsedOffset >= 0 {
			offset = parsedOffset
		}
	}

	// Get unread notifications
	notifications, err := h.notificationUseCase.GetUnreadNotifications(
		c.Request.Context(),
		targetUserID,
		userID.(int64),
		userRole.(string),
		limit,
		offset,
	)
	if err != nil {
		h.logger.Errorf("Failed to get unread notifications for user %d: %v", targetUserID, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get unread notifications", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"notifications": notifications,
		"limit":         limit,
		"offset":        offset,
	})
}

// GetUnreadCount gets the count of unread notifications for a user
func (h *NotificationHandler) GetUnreadCount(c *gin.Context) {
	targetUserIDStr := c.Param("user_id")
	targetUserID, err := strconv.ParseInt(targetUserIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	// Get user info from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userRole, exists := c.Get("user_role")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User role not found"})
		return
	}

	// Get unread count
	count, err := h.notificationUseCase.GetUnreadCount(
		c.Request.Context(),
		targetUserID,
		userID.(int64),
		userRole.(string),
	)
	if err != nil {
		h.logger.Errorf("Failed to get unread count for user %d: %v", targetUserID, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get unread count", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"unread_count": count})
}

// MarkAsRead marks a notification as read
func (h *NotificationHandler) MarkAsRead(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid notification ID"})
		return
	}

	// Get user info from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userRole, exists := c.Get("user_role")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User role not found"})
		return
	}

	// Mark as read
	err = h.notificationUseCase.MarkAsRead(
		c.Request.Context(),
		id,
		userID.(int64),
		userRole.(string),
	)
	if err != nil {
		h.logger.Errorf("Failed to mark notification as read %d: %v", id, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to mark notification as read", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Notification marked as read"})
}

// MarkAsUnread marks a notification as unread
func (h *NotificationHandler) MarkAsUnread(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid notification ID"})
		return
	}

	// Get user info from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userRole, exists := c.Get("user_role")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User role not found"})
		return
	}

	// Mark as unread
	err = h.notificationUseCase.MarkAsUnread(
		c.Request.Context(),
		id,
		userID.(int64),
		userRole.(string),
	)
	if err != nil {
		h.logger.Errorf("Failed to mark notification as unread %d: %v", id, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to mark notification as unread", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Notification marked as unread"})
}

// MarkAllAsRead marks all notifications as read for a user
func (h *NotificationHandler) MarkAllAsRead(c *gin.Context) {
	targetUserIDStr := c.Param("user_id")
	targetUserID, err := strconv.ParseInt(targetUserIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	// Get user info from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userRole, exists := c.Get("user_role")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User role not found"})
		return
	}

	// Mark all as read
	err = h.notificationUseCase.MarkAllAsRead(
		c.Request.Context(),
		targetUserID,
		userID.(int64),
		userRole.(string),
	)
	if err != nil {
		h.logger.Errorf("Failed to mark all notifications as read for user %d: %v", targetUserID, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to mark all notifications as read", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "All notifications marked as read"})
}

// HideNotification hides a notification
func (h *NotificationHandler) HideNotification(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid notification ID"})
		return
	}

	// Get user info from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userRole, exists := c.Get("user_role")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User role not found"})
		return
	}

	// Hide notification
	err = h.notificationUseCase.HideNotification(
		c.Request.Context(),
		id,
		userID.(int64),
		userRole.(string),
	)
	if err != nil {
		h.logger.Errorf("Failed to hide notification %d: %v", id, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hide notification", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Notification hidden"})
}

// GetNotificationStats gets notification statistics
func (h *NotificationHandler) GetNotificationStats(c *gin.Context) {
	// Get user info from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userRole, exists := c.Get("user_role")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User role not found"})
		return
	}

	// Parse target user ID (optional for admin)
	var targetUserID *int64
	if targetUserIDStr := c.Query("user_id"); targetUserIDStr != "" {
		if parsedUserID, err := strconv.ParseInt(targetUserIDStr, 10, 64); err == nil {
			targetUserID = &parsedUserID
		}
	}

	// Get notification stats
	stats, err := h.notificationUseCase.GetNotificationStats(
		c.Request.Context(),
		targetUserID,
		userID.(int64),
		userRole.(string),
	)
	if err != nil {
		h.logger.Errorf("Failed to get notification stats: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get notification stats", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"stats": stats})
}

// CleanupExpiredNotifications removes expired notifications (admin only)
func (h *NotificationHandler) CleanupExpiredNotifications(c *gin.Context) {
	// Get user info from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userRole, exists := c.Get("user_role")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User role not found"})
		return
	}

	// Cleanup expired notifications
	deletedCount, err := h.notificationUseCase.CleanupExpiredNotifications(
		c.Request.Context(),
		userID.(int64),
		userRole.(string),
	)
	if err != nil {
		h.logger.Errorf("Failed to cleanup expired notifications: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to cleanup expired notifications", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":       "Expired notifications cleaned up successfully",
		"deleted_count": deletedCount,
	})
}
