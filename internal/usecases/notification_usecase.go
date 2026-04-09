package usecases

import (
	"context"
	"fmt"
	"time"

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

// NotificationUseCaseImpl implements NotificationUseCase
type NotificationUseCaseImpl struct {
	notificationRepo entities.NotificationRepository
	userRepo         entities.UserRepository
	requestRepo      entities.RequestRepository
	logger           *logger.Logger
}

// NewNotificationUseCase creates a new notification use case
func NewNotificationUseCase(notificationRepo entities.NotificationRepository, userRepo entities.UserRepository, requestRepo entities.RequestRepository, logger *logger.Logger) NotificationUseCase {
	return &NotificationUseCaseImpl{
		notificationRepo: notificationRepo,
		userRepo:         userRepo,
		requestRepo:      requestRepo,
		logger:           logger,
	}
}

// canAccessNotification checks if user can access a notification
func (uc *NotificationUseCaseImpl) canAccessNotification(notification *entities.Notification, userID int64, userRole string) bool {
	// Admin can access all notifications
	if userRole == "admin" {
		return true
	}
	
	// Users can only access their own notifications
	return notification.UserID == userID
}

// canCreateNotification checks if user can create notifications
func (uc *NotificationUseCaseImpl) canCreateNotification(targetUserID int64, userID int64, userRole string) bool {
	// Admin can create notifications for anyone
	if userRole == "admin" {
		return true
	}
	
	// System can create notifications (internal use)
	if userRole == "system" {
		return true
	}
	
	// Users can only create notifications for themselves (rare case)
	return targetUserID == userID
}

// CreateNotification creates a new notification
func (uc *NotificationUseCaseImpl) CreateNotification(ctx context.Context, notification *entities.Notification, userID int64, userRole string) (*entities.Notification, error) {
	// Check permissions
	if !uc.canCreateNotification(notification.UserID, userID, userRole) {
		return nil, fmt.Errorf("access denied: user cannot create notifications for this user")
	}

	// Set default status if not provided
	if notification.Status == "" {
		notification.Status = entities.NotificationStatusUnread
	}

	// Set default priority if not provided
	if notification.Priority == "" {
		notification.Priority = entities.NotificationPriorityNormal
	}

	// Set default metadata if not provided
	if notification.Metadata == "" {
		notification.Metadata = "{}"
	}

	// Validate notification after defaults are populated
	if err := notification.Validate(); err != nil {
		return nil, fmt.Errorf("notification validation failed: %w", err)
	}

	// Set timestamps
	now := time.Now()
	notification.CreatedAt = now
	notification.UpdatedAt = now
	
	// Create notification
	createdNotification, err := uc.notificationRepo.Create(ctx, notification)
	if err != nil {
		return nil, fmt.Errorf("failed to create notification: %w", err)
	}
	
	uc.logger.Infof("Notification created successfully: ID=%d, UserID=%d, Type=%s", 
		createdNotification.ID, createdNotification.UserID, createdNotification.Type)
	
	return createdNotification, nil
}

// GetNotification retrieves a notification by ID
func (uc *NotificationUseCaseImpl) GetNotification(ctx context.Context, id int64, userID int64, userRole string) (*entities.Notification, error) {
	notification, err := uc.notificationRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get notification: %w", err)
	}
	
	if notification == nil {
		return nil, fmt.Errorf("notification not found")
	}
	
	// Check permissions
	if !uc.canAccessNotification(notification, userID, userRole) {
		return nil, fmt.Errorf("access denied: user cannot access this notification")
	}
	
	return notification, nil
}

// UpdateNotification updates an existing notification
func (uc *NotificationUseCaseImpl) UpdateNotification(ctx context.Context, notification *entities.Notification, userID int64, userRole string) (*entities.Notification, error) {
	// Get existing notification
	existingNotification, err := uc.notificationRepo.GetByID(ctx, notification.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get existing notification: %w", err)
	}
	
	if existingNotification == nil {
		return nil, fmt.Errorf("notification not found")
	}
	
	// Check permissions
	if !uc.canAccessNotification(existingNotification, userID, userRole) {
		return nil, fmt.Errorf("access denied: user cannot update this notification")
	}
	
	// Update allowed fields
	existingNotification.Status = notification.Status
	existingNotification.Priority = notification.Priority
	existingNotification.Title = notification.Title
	existingNotification.Message = notification.Message
	existingNotification.ActionURL = notification.ActionURL
	existingNotification.ActionText = notification.ActionText
	existingNotification.Metadata = notification.Metadata
	existingNotification.ExpiresAt = notification.ExpiresAt
	existingNotification.UpdatedAt = time.Now()
	
	// Validate updated notification
	if err := existingNotification.Validate(); err != nil {
		return nil, fmt.Errorf("notification validation failed: %w", err)
	}
	
	// Update notification
	updatedNotification, err := uc.notificationRepo.Update(ctx, existingNotification)
	if err != nil {
		return nil, fmt.Errorf("failed to update notification: %w", err)
	}
	
	uc.logger.Infof("Notification updated successfully: ID=%d", updatedNotification.ID)
	return updatedNotification, nil
}

// DeleteNotification deletes a notification
func (uc *NotificationUseCaseImpl) DeleteNotification(ctx context.Context, id int64, userID int64, userRole string) error {
	// Get existing notification
	notification, err := uc.notificationRepo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get notification: %w", err)
	}
	
	if notification == nil {
		return fmt.Errorf("notification not found")
	}
	
	// Check permissions
	if !uc.canAccessNotification(notification, userID, userRole) {
		return fmt.Errorf("access denied: user cannot delete this notification")
	}
	
	// Delete notification
	err = uc.notificationRepo.Delete(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to delete notification: %w", err)
	}
	
	uc.logger.Infof("Notification deleted successfully: ID=%d", id)
	return nil
}

// ListNotifications lists notifications with filtering and pagination
func (uc *NotificationUseCaseImpl) ListNotifications(ctx context.Context, filter entities.NotificationFilter, userID int64, userRole string) ([]*entities.Notification, int64, error) {
	// Apply role-based filtering
	if userRole != "admin" {
		// Non-admin users can only see their own notifications
		if filter.UserID == nil {
			filter.UserID = &userID
		} else if *filter.UserID != userID {
			return nil, 0, fmt.Errorf("access denied: user cannot list other users' notifications")
		}
	}

	// Get notifications
	notifications, err := uc.notificationRepo.List(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list notifications: %w", err)
	}

	// Get total count
	total, err := uc.notificationRepo.Count(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count notifications: %w", err)
	}

	return notifications, total, nil
}

// GetUserNotifications gets notifications for a specific user
func (uc *NotificationUseCaseImpl) GetUserNotifications(ctx context.Context, targetUserID int64, userID int64, userRole string, limit, offset int64) ([]*entities.Notification, error) {
	// Check permissions
	if userRole != "admin" && targetUserID != userID {
		return nil, fmt.Errorf("access denied: user cannot access other users' notifications")
	}

	notifications, err := uc.notificationRepo.GetByUser(ctx, targetUserID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get user notifications: %w", err)
	}

	return notifications, nil
}

// GetUnreadNotifications gets unread notifications for a specific user
func (uc *NotificationUseCaseImpl) GetUnreadNotifications(ctx context.Context, targetUserID int64, userID int64, userRole string, limit, offset int64) ([]*entities.Notification, error) {
	// Check permissions
	if userRole != "admin" && targetUserID != userID {
		return nil, fmt.Errorf("access denied: user cannot access other users' notifications")
	}

	notifications, err := uc.notificationRepo.GetUnreadByUser(ctx, targetUserID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get unread notifications: %w", err)
	}

	return notifications, nil
}

// GetUnreadCount gets the count of unread notifications for a user
func (uc *NotificationUseCaseImpl) GetUnreadCount(ctx context.Context, targetUserID int64, userID int64, userRole string) (int64, error) {
	// Check permissions
	if userRole != "admin" && targetUserID != userID {
		return 0, fmt.Errorf("access denied: user cannot access other users' notification count")
	}

	count, err := uc.notificationRepo.GetUnreadCount(ctx, targetUserID)
	if err != nil {
		return 0, fmt.Errorf("failed to get unread count: %w", err)
	}

	return count, nil
}

// MarkAsRead marks a notification as read
func (uc *NotificationUseCaseImpl) MarkAsRead(ctx context.Context, id int64, userID int64, userRole string) error {
	// Get notification to check permissions
	notification, err := uc.notificationRepo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get notification: %w", err)
	}

	if notification == nil {
		return fmt.Errorf("notification not found")
	}

	// Check permissions
	if !uc.canAccessNotification(notification, userID, userRole) {
		return fmt.Errorf("access denied: user cannot mark this notification as read")
	}

	err = uc.notificationRepo.MarkAsRead(ctx, id, notification.UserID)
	if err != nil {
		return fmt.Errorf("failed to mark notification as read: %w", err)
	}

	uc.logger.Infof("Notification marked as read: ID=%d, UserID=%d", id, notification.UserID)
	return nil
}

// MarkAsUnread marks a notification as unread
func (uc *NotificationUseCaseImpl) MarkAsUnread(ctx context.Context, id int64, userID int64, userRole string) error {
	// Get notification to check permissions
	notification, err := uc.notificationRepo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get notification: %w", err)
	}

	if notification == nil {
		return fmt.Errorf("notification not found")
	}

	// Check permissions
	if !uc.canAccessNotification(notification, userID, userRole) {
		return fmt.Errorf("access denied: user cannot mark this notification as unread")
	}

	err = uc.notificationRepo.MarkAsUnread(ctx, id, notification.UserID)
	if err != nil {
		return fmt.Errorf("failed to mark notification as unread: %w", err)
	}

	uc.logger.Infof("Notification marked as unread: ID=%d, UserID=%d", id, notification.UserID)
	return nil
}

// MarkAllAsRead marks all notifications as read for a user
func (uc *NotificationUseCaseImpl) MarkAllAsRead(ctx context.Context, targetUserID int64, userID int64, userRole string) error {
	// Check permissions
	if userRole != "admin" && targetUserID != userID {
		return fmt.Errorf("access denied: user cannot mark other users' notifications as read")
	}

	err := uc.notificationRepo.MarkAllAsRead(ctx, targetUserID)
	if err != nil {
		return fmt.Errorf("failed to mark all notifications as read: %w", err)
	}

	uc.logger.Infof("All notifications marked as read for user: %d", targetUserID)
	return nil
}

// HideNotification hides a notification
func (uc *NotificationUseCaseImpl) HideNotification(ctx context.Context, id int64, userID int64, userRole string) error {
	// Get notification to check permissions
	notification, err := uc.notificationRepo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get notification: %w", err)
	}

	if notification == nil {
		return fmt.Errorf("notification not found")
	}

	// Check permissions
	if !uc.canAccessNotification(notification, userID, userRole) {
		return fmt.Errorf("access denied: user cannot hide this notification")
	}

	err = uc.notificationRepo.Hide(ctx, id, notification.UserID)
	if err != nil {
		return fmt.Errorf("failed to hide notification: %w", err)
	}

	uc.logger.Infof("Notification hidden: ID=%d, UserID=%d", id, notification.UserID)
	return nil
}

// CreateBulkNotifications creates multiple notifications
func (uc *NotificationUseCaseImpl) CreateBulkNotifications(ctx context.Context, notifications []*entities.Notification, userID int64, userRole string) error {
	if len(notifications) == 0 {
		return nil
	}

	// Check permissions for all notifications
	for _, notification := range notifications {
		if !uc.canCreateNotification(notification.UserID, userID, userRole) {
			return fmt.Errorf("access denied: user cannot create notifications for user %d", notification.UserID)
		}

		if notification.Status == "" {
			notification.Status = entities.NotificationStatusUnread
		}

		if notification.Priority == "" {
			notification.Priority = entities.NotificationPriorityNormal
		}

		if notification.Metadata == "" {
			notification.Metadata = "{}"
		}

		// Validate notification after defaults are populated
		if err := notification.Validate(); err != nil {
			return fmt.Errorf("notification validation failed: %w", err)
		}

		now := time.Now()
		notification.CreatedAt = now
		notification.UpdatedAt = now
	}

	// Create notifications in bulk
	err := uc.notificationRepo.CreateBulk(ctx, notifications)
	if err != nil {
		return fmt.Errorf("failed to create bulk notifications: %w", err)
	}

	uc.logger.Infof("Created %d notifications in bulk", len(notifications))
	return nil
}

// CleanupExpiredNotifications removes expired notifications
func (uc *NotificationUseCaseImpl) CleanupExpiredNotifications(ctx context.Context, userID int64, userRole string) (int64, error) {
	// Only admin can cleanup expired notifications
	if userRole != "admin" {
		return 0, fmt.Errorf("access denied: only admin can cleanup expired notifications")
	}

	deletedCount, err := uc.notificationRepo.DeleteExpired(ctx)
	if err != nil {
		return 0, fmt.Errorf("failed to cleanup expired notifications: %w", err)
	}

	uc.logger.Infof("Cleaned up %d expired notifications", deletedCount)
	return deletedCount, nil
}

// GetNotificationStats gets notification statistics
func (uc *NotificationUseCaseImpl) GetNotificationStats(ctx context.Context, targetUserID *int64, userID int64, userRole string) (map[string]interface{}, error) {
	// Check permissions
	if userRole != "admin" {
		if targetUserID == nil {
			return nil, fmt.Errorf("access denied: non-admin users must specify target user ID")
		}
		if *targetUserID != userID {
			return nil, fmt.Errorf("access denied: user cannot access other users' statistics")
		}
	}

	stats, err := uc.notificationRepo.GetNotificationStats(ctx, targetUserID)
	if err != nil {
		return nil, fmt.Errorf("failed to get notification stats: %w", err)
	}

	return stats, nil
}

// CreateSystemNotification creates a system notification
func (uc *NotificationUseCaseImpl) CreateSystemNotification(ctx context.Context, userID int64, title, message string, notificationType entities.NotificationType, priority entities.NotificationPriority) (*entities.Notification, error) {
	notification := &entities.Notification{
		UserID:     userID,
		Type:       notificationType,
		Status:     entities.NotificationStatusUnread,
		Priority:   priority,
		Title:      title,
		Message:    message,
		EntityType: "system",
		EntityID:   nil,
		ActionURL:  "",
		ActionText: "",
		Metadata:   "{}",
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	// Create with system role
	return uc.CreateNotification(ctx, notification, 0, "system")
}

// NotifyRequestCreated notifies about a new repair request
func (uc *NotificationUseCaseImpl) NotifyRequestCreated(ctx context.Context, request *entities.Request) error {
	// Notify the customer
	customerNotification := &entities.Notification{
		UserID:     request.CustomerID,
		Type:       entities.NotificationTypeRequest,
		Status:     entities.NotificationStatusUnread,
		Priority:   entities.NotificationPriorityNormal,
		Title:      "Repair Request Created",
		Message:    fmt.Sprintf("Your repair request for %s has been created and is waiting for offers from engineers.", request.Title),
		EntityType: "request",
		EntityID:   &request.ID,
		ActionURL:  fmt.Sprintf("/requests/%d", request.ID),
		ActionText: "View Request",
		Metadata:   fmt.Sprintf(`{"request_id": %d, "machine_id": %d}`, request.ID, request.MachineID),
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	_, err := uc.CreateNotification(ctx, customerNotification, 0, "system")
	if err != nil {
		uc.logger.Errorf("Failed to create request notification for customer %d: %v", request.CustomerID, err)
		return err
	}

	// TODO: Notify relevant engineers based on location, specialization, etc.
	// This would require additional business logic to find matching engineers

	return nil
}

// NotifyOfferReceived notifies about a new offer
func (uc *NotificationUseCaseImpl) NotifyOfferReceived(ctx context.Context, offer *entities.Offer) error {
	request, err := uc.requestRepo.GetByID(ctx, offer.RequestID)
	if err != nil {
		uc.logger.Errorf("Failed to get request %d for offer notification: %v", offer.RequestID, err)
		return err
	}
	if request == nil {
		return fmt.Errorf("request %d not found for offer notification", offer.RequestID)
	}

	customerNotification := &entities.Notification{
		UserID:     request.CustomerID,
		Type:       entities.NotificationTypeOffer,
		Status:     entities.NotificationStatusUnread,
		Priority:   entities.NotificationPriorityHigh,
		Title:      "New Offer Received",
		Message:    fmt.Sprintf("A new engineer offer for %.2f has been submitted for your request \"%s\".", offer.Price, request.Title),
		EntityType: "offer",
		EntityID:   &offer.ID,
		ActionURL:  fmt.Sprintf("/offers/%d", offer.ID),
		ActionText: "Review Offer",
		Metadata:   fmt.Sprintf(`{"offer_id": %d, "request_id": %d, "engineer_id": %d}`, offer.ID, offer.RequestID, offer.EngineerID),
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	_, err = uc.CreateNotification(ctx, customerNotification, 0, "system")
	if err != nil {
		uc.logger.Errorf("Failed to create offer received notification for customer %d: %v", request.CustomerID, err)
		return err
	}

	return nil
}

// NotifyOfferAccepted notifies about an accepted offer
func (uc *NotificationUseCaseImpl) NotifyOfferAccepted(ctx context.Context, offer *entities.Offer) error {
	// Notify the engineer
	engineerNotification := &entities.Notification{
		UserID:     offer.EngineerID,
		Type:       entities.NotificationTypeOffer,
		Status:     entities.NotificationStatusUnread,
		Priority:   entities.NotificationPriorityCritical,
		Title:      "Your Offer Was Accepted!",
		Message:    "Congratulations! Your repair offer has been accepted. You can now start working on the repair.",
		EntityType: "offer",
		EntityID:   &offer.ID,
		ActionURL:  fmt.Sprintf("/offers/%d", offer.ID),
		ActionText: "Start Repair",
		Metadata:   fmt.Sprintf(`{"offer_id": %d, "request_id": %d, "price": %.2f}`, offer.ID, offer.RequestID, offer.Price),
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	_, err := uc.CreateNotification(ctx, engineerNotification, 0, "system")
	if err != nil {
		uc.logger.Errorf("Failed to create offer accepted notification for engineer %d: %v", offer.EngineerID, err)
		return err
	}

	return nil
}

// NotifyRepairCompleted notifies about a completed repair
func (uc *NotificationUseCaseImpl) NotifyRepairCompleted(ctx context.Context, repairHistory *entities.RepairHistory) error {
	// Notify the customer
	customerNotification := &entities.Notification{
		UserID:     repairHistory.CustomerID,
		Type:       entities.NotificationTypeRepair,
		Status:     entities.NotificationStatusUnread,
		Priority:   entities.NotificationPriorityHigh,
		Title:      "Repair Completed",
		Message:    fmt.Sprintf("Your repair has been completed successfully. Please review the work and provide feedback."),
		EntityType: "repair_history",
		EntityID:   &repairHistory.ID,
		ActionURL:  fmt.Sprintf("/repair-histories/%d", repairHistory.ID),
		ActionText: "Review Repair",
		Metadata:   fmt.Sprintf(`{"repair_id": %d, "request_id": %d, "engineer_id": %d}`, repairHistory.ID, repairHistory.RequestID, repairHistory.EngineerID),
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	_, err := uc.CreateNotification(ctx, customerNotification, 0, "system")
	if err != nil {
		uc.logger.Errorf("Failed to create repair completed notification for customer %d: %v", repairHistory.CustomerID, err)
		return err
	}

	return nil
}

// NotifyNewMessage notifies about a new message
func (uc *NotificationUseCaseImpl) NotifyNewMessage(ctx context.Context, message *entities.Message) error {
	// Determine recipient - if ReceiverID is set, use it, otherwise skip notification
	if message.ReceiverID == nil {
		uc.logger.Infof("Message notification skipped - no specific receiver for message %d", message.ID)
		return nil
	}

	recipientID := *message.ReceiverID
	title := "New Message"
	messageText := "You have received a new message regarding your repair request."

	notification := &entities.Notification{
		UserID:     recipientID,
		Type:       entities.NotificationTypeMessage,
		Status:     entities.NotificationStatusUnread,
		Priority:   entities.NotificationPriorityNormal,
		Title:      title,
		Message:    messageText,
		EntityType: "message",
		EntityID:   &message.ID,
		ActionURL:  fmt.Sprintf("/requests/%d/messages", message.RequestID),
		ActionText: "View Message",
		Metadata:   fmt.Sprintf(`{"message_id": %d, "request_id": %d, "sender_id": %d}`, message.ID, message.RequestID, message.SenderID),
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	_, err := uc.CreateNotification(ctx, notification, 0, "system")
	if err != nil {
		uc.logger.Errorf("Failed to create message notification for user %d: %v", recipientID, err)
		return err
	}

	return nil
}
