package usecases

import (
	"context"
	"fmt"
	"time"

	"github.com/Olzzhas/baimir-go/internal/entities"
	"github.com/Olzzhas/baimir-go/pkg/logger"
)

// MessageUseCaseInterface defines the interface for message business logic
type MessageUseCaseInterface interface {
	// Basic CRUD operations
	CreateMessage(ctx context.Context, message *entities.Message, userID int64, userRole string) (*entities.Message, error)
	GetMessage(ctx context.Context, messageID int64, userID int64, userRole string) (*entities.Message, error)
	UpdateMessage(ctx context.Context, message *entities.Message, userID int64, userRole string) (*entities.Message, error)
	DeleteMessage(ctx context.Context, messageID int64, userID int64, userRole string) error

	// List and search operations
	ListMessages(ctx context.Context, filter entities.MessageFilter, userID int64, userRole string) ([]*entities.Message, int64, error)
	GetRequestMessages(ctx context.Context, requestID int64, userID int64, userRole string, limit, offset int64) ([]*entities.Message, error)
	GetConversation(ctx context.Context, requestID int64, userID1, userID2 int64, currentUserID int64, userRole string, limit, offset int64) ([]*entities.Message, error)

	// Read status operations
	MarkMessageAsRead(ctx context.Context, messageID int64, userID int64) error
	MarkAllMessagesAsRead(ctx context.Context, requestID int64, userID int64) error
	GetUnreadCount(ctx context.Context, requestID int64, userID int64) (int64, error)
	GetUnreadMessages(ctx context.Context, userID int64, limit, offset int64) ([]*entities.Message, error)

	// Statistics and utilities
	GetMessageStats(ctx context.Context, requestID *int64, userID int64, userRole string) (map[string]int64, error)
	CreateSystemMessage(ctx context.Context, requestID int64, content string) (*entities.Message, error)

	// Conversations
	GetMyConversations(ctx context.Context, userID int64, userRole string, limit, offset int64) ([]*entities.Conversation, error)
	GetConversationWithUser(ctx context.Context, requestID int64, interlocutorID int64, userID int64, userRole string, limit, offset int64) ([]*entities.Message, error)
}

// MessageUseCaseImpl implements MessageUseCaseInterface
type MessageUseCaseImpl struct {
	messageRepo entities.MessageRepository
	requestRepo entities.RequestRepository
	userRepo    entities.UserRepository
	offerRepo   entities.OfferRepository
	notificationUseCase NotificationUseCase
	wsHub       WebSocketHub
	logger      *logger.Logger
}

// WebSocketHub interface for broadcasting messages
type WebSocketHub interface {
	BroadcastChatMessage(message *entities.Message)
}

// NewMessageUseCase creates a new message use case
func NewMessageUseCase(
	messageRepo entities.MessageRepository,
	requestRepo entities.RequestRepository,
	userRepo entities.UserRepository,
	offerRepo entities.OfferRepository,
	notificationUseCase NotificationUseCase,
	logger *logger.Logger,
) MessageUseCaseInterface {
	return &MessageUseCaseImpl{
		messageRepo:         messageRepo,
		requestRepo:         requestRepo,
		userRepo:            userRepo,
		offerRepo:           offerRepo,
		notificationUseCase: notificationUseCase,
		wsHub:               nil, // Will be set later via SetWebSocketHub
		logger:              logger,
	}
}

// SetWebSocketHub sets the WebSocket hub for real-time messaging
func (uc *MessageUseCaseImpl) SetWebSocketHub(hub WebSocketHub) {
	uc.wsHub = hub
}

// CreateMessage creates a new message with business logic validation
func (uc *MessageUseCaseImpl) CreateMessage(ctx context.Context, message *entities.Message, userID int64, userRole string) (*entities.Message, error) {
	// Set sender ID and timestamps first
	// For system messages, preserve SenderID = 0, otherwise use userID
	if message.Type != entities.MessageTypeSystem {
		message.SenderID = userID
	}
	message.CreatedAt = time.Now()
	message.UpdatedAt = time.Now()
	message.IsRead = false

	// Validate input
	if err := message.Validate(); err != nil {
		return nil, fmt.Errorf("invalid message data: %w", err)
	}

	// Check if request exists and user has access
	request, err := uc.requestRepo.GetByID(ctx, message.RequestID)
	if err != nil {
		uc.logger.Errorf("Failed to get request %d: %v", message.RequestID, err)
		return nil, fmt.Errorf("failed to get request: %w", err)
	}
	if request == nil {
		return nil, fmt.Errorf("request not found")
	}

	// Check permissions - only request participants can send messages
	if !uc.canAccessRequest(request, userID, userRole) {
		return nil, fmt.Errorf("access denied: user cannot send messages to this request")
	}

	// System messages can only be created by admins, system role, or as part of business logic (like offer acceptance)
	if message.Type == entities.MessageTypeSystem && userRole != "admin" && userRole != "system" {
		return nil, fmt.Errorf("only admins or system can create system messages")
	}

	// Create the message
	createdMessage, err := uc.messageRepo.Create(ctx, message)
	if err != nil {
		uc.logger.Errorf("Failed to create message: %v", err)
		return nil, fmt.Errorf("failed to create message: %w", err)
	}

	// Broadcast message via WebSocket if hub is available
	if uc.wsHub != nil {
		uc.wsHub.BroadcastChatMessage(createdMessage)
	}

	uc.logger.Infof("Message created successfully: ID=%d, RequestID=%d, SenderID=%d",
		createdMessage.ID, createdMessage.RequestID, createdMessage.SenderID)

	if uc.notificationUseCase != nil && createdMessage.Type != entities.MessageTypeSystem {
		if err := uc.notificationUseCase.NotifyNewMessage(ctx, createdMessage); err != nil {
			uc.logger.Warnf("Failed to create notification for message %d: %v", createdMessage.ID, err)
		}
	}

	return createdMessage, nil
}

// GetMessage retrieves a message with access control
func (uc *MessageUseCaseImpl) GetMessage(ctx context.Context, messageID int64, userID int64, userRole string) (*entities.Message, error) {
	message, err := uc.messageRepo.GetByID(ctx, messageID)
	if err != nil {
		uc.logger.Errorf("Failed to get message %d: %v", messageID, err)
		return nil, fmt.Errorf("failed to get message: %w", err)
	}
	if message == nil {
		return nil, fmt.Errorf("message not found")
	}

	// Check if request exists and user has access
	request, err := uc.requestRepo.GetByID(ctx, message.RequestID)
	if err != nil {
		uc.logger.Errorf("Failed to get request %d: %v", message.RequestID, err)
		return nil, fmt.Errorf("failed to get request: %w", err)
	}
	if request == nil {
		return nil, fmt.Errorf("request not found")
	}

	// Check permissions
	if !uc.canAccessRequest(request, userID, userRole) {
		return nil, fmt.Errorf("access denied: user cannot view this message")
	}

	return message, nil
}

// UpdateMessage updates a message with business logic validation
func (uc *MessageUseCaseImpl) UpdateMessage(ctx context.Context, message *entities.Message, userID int64, userRole string) (*entities.Message, error) {
	// Get existing message
	existingMessage, err := uc.messageRepo.GetByID(ctx, message.ID)
	if err != nil {
		uc.logger.Errorf("Failed to get message %d: %v", message.ID, err)
		return nil, fmt.Errorf("failed to get message: %w", err)
	}
	if existingMessage == nil {
		return nil, fmt.Errorf("message not found")
	}

	// Check permissions - only sender or admin can update
	if existingMessage.SenderID != userID && userRole != "admin" {
		return nil, fmt.Errorf("access denied: only message sender or admin can update message")
	}

	// System messages can only be updated by admins
	if existingMessage.Type == entities.MessageTypeSystem && userRole != "admin" {
		return nil, fmt.Errorf("only admins can update system messages")
	}

	// Validate updated data
	if err := message.Validate(); err != nil {
		return nil, fmt.Errorf("invalid message data: %w", err)
	}

	// Preserve certain fields
	message.ID = existingMessage.ID
	message.RequestID = existingMessage.RequestID
	message.SenderID = existingMessage.SenderID
	message.CreatedAt = existingMessage.CreatedAt
	message.UpdatedAt = time.Now()

	// Update the message
	updatedMessage, err := uc.messageRepo.Update(ctx, message)
	if err != nil {
		uc.logger.Errorf("Failed to update message %d: %v", message.ID, err)
		return nil, fmt.Errorf("failed to update message: %w", err)
	}

	uc.logger.Infof("Message updated successfully: ID=%d", message.ID)
	return updatedMessage, nil
}

// DeleteMessage deletes a message with business logic validation
func (uc *MessageUseCaseImpl) DeleteMessage(ctx context.Context, messageID int64, userID int64, userRole string) error {
	// Get existing message
	message, err := uc.messageRepo.GetByID(ctx, messageID)
	if err != nil {
		uc.logger.Errorf("Failed to get message %d: %v", messageID, err)
		return fmt.Errorf("failed to get message: %w", err)
	}
	if message == nil {
		return fmt.Errorf("message not found")
	}

	// Check permissions - only sender or admin can delete
	if message.SenderID != userID && userRole != "admin" {
		return fmt.Errorf("access denied: only message sender or admin can delete message")
	}

	// Delete the message
	err = uc.messageRepo.Delete(ctx, messageID)
	if err != nil {
		uc.logger.Errorf("Failed to delete message %d: %v", messageID, err)
		return fmt.Errorf("failed to delete message: %w", err)
	}

	uc.logger.Infof("Message deleted successfully: ID=%d", messageID)
	return nil
}

// canAccessRequest checks if user can access a request's messages
func (uc *MessageUseCaseImpl) canAccessRequest(request *entities.Request, userID int64, userRole string) bool {
	// System can always access all requests for creating system messages
	if userRole == "system" || userID == 0 {
		return true
	}

	// Admins can access all requests
	if userRole == "admin" {
		return true
	}

	// Request owner can access
	if request.CustomerID == userID {
		return true
	}

	// Engineers can access if they have an accepted offer for this request
	if userRole == "engineer" {
		offers, err := uc.offerRepo.GetByRequestID(context.Background(), request.ID, 100, 0)
		if err != nil {
			uc.logger.Warnf("Failed to get offers for request %d during message access check: %v", request.ID, err)
			return false
		}

		for _, offer := range offers {
			if offer.EngineerID == userID {
				return true
			}
		}
	}

	return false
}

// ListMessages lists messages with filtering and access control
func (uc *MessageUseCaseImpl) ListMessages(ctx context.Context, filter entities.MessageFilter, userID int64, userRole string) ([]*entities.Message, int64, error) {
	// Apply role-based filtering
	if userRole != "admin" {
		// Non-admins can only see messages from requests they have access to
		// For now, we'll filter by sender or receiver
		if filter.SenderID == nil && filter.ReceiverID == nil {
			filter.SenderID = &userID
		}
	}

	messages, err := uc.messageRepo.List(ctx, filter)
	if err != nil {
		uc.logger.Errorf("Failed to list messages: %v", err)
		return nil, 0, fmt.Errorf("failed to list messages: %w", err)
	}

	count, err := uc.messageRepo.Count(ctx, filter)
	if err != nil {
		uc.logger.Errorf("Failed to count messages: %v", err)
		return nil, 0, fmt.Errorf("failed to count messages: %w", err)
	}

	return messages, count, nil
}

// GetRequestMessages gets messages for a specific request
func (uc *MessageUseCaseImpl) GetRequestMessages(ctx context.Context, requestID int64, userID int64, userRole string, limit, offset int64) ([]*entities.Message, error) {
	// Check if request exists and user has access
	request, err := uc.requestRepo.GetByID(ctx, requestID)
	if err != nil {
		uc.logger.Errorf("Failed to get request %d: %v", requestID, err)
		return nil, fmt.Errorf("failed to get request: %w", err)
	}
	if request == nil {
		return nil, fmt.Errorf("request not found")
	}

	// Check permissions
	if !uc.canAccessRequest(request, userID, userRole) {
		return nil, fmt.Errorf("access denied: user cannot view messages for this request")
	}

	messages, err := uc.messageRepo.GetByRequestID(ctx, requestID, limit, offset)
	if err != nil {
		uc.logger.Errorf("Failed to get messages for request %d: %v", requestID, err)
		return nil, fmt.Errorf("failed to get request messages: %w", err)
	}

	return messages, nil
}

// GetConversation gets conversation between two users for a request
func (uc *MessageUseCaseImpl) GetConversation(ctx context.Context, requestID int64, userID1, userID2 int64, currentUserID int64, userRole string, limit, offset int64) ([]*entities.Message, error) {
	// Check if request exists and user has access
	request, err := uc.requestRepo.GetByID(ctx, requestID)
	if err != nil {
		uc.logger.Errorf("Failed to get request %d: %v", requestID, err)
		return nil, fmt.Errorf("failed to get request: %w", err)
	}
	if request == nil {
		return nil, fmt.Errorf("request not found")
	}

	// Check permissions
	if !uc.canAccessRequest(request, currentUserID, userRole) {
		return nil, fmt.Errorf("access denied: user cannot view this conversation")
	}

	// User can only view conversations they are part of (unless admin)
	if userRole != "admin" && currentUserID != userID1 && currentUserID != userID2 {
		return nil, fmt.Errorf("access denied: user can only view their own conversations")
	}

	messages, err := uc.messageRepo.GetConversation(ctx, requestID, userID1, userID2, limit, offset)
	if err != nil {
		uc.logger.Errorf("Failed to get conversation for request %d between users %d and %d: %v", requestID, userID1, userID2, err)
		return nil, fmt.Errorf("failed to get conversation: %w", err)
	}

	return messages, nil
}

// MarkMessageAsRead marks a message as read
func (uc *MessageUseCaseImpl) MarkMessageAsRead(ctx context.Context, messageID int64, userID int64) error {
	err := uc.messageRepo.MarkAsRead(ctx, messageID, userID)
	if err != nil {
		uc.logger.Errorf("Failed to mark message %d as read by user %d: %v", messageID, userID, err)
		return fmt.Errorf("failed to mark message as read: %w", err)
	}

	return nil
}

// MarkAllMessagesAsRead marks all messages in a request as read
func (uc *MessageUseCaseImpl) MarkAllMessagesAsRead(ctx context.Context, requestID int64, userID int64) error {
	// Check if request exists and user has access
	request, err := uc.requestRepo.GetByID(ctx, requestID)
	if err != nil {
		uc.logger.Errorf("Failed to get request %d: %v", requestID, err)
		return fmt.Errorf("failed to get request: %w", err)
	}
	if request == nil {
		return fmt.Errorf("request not found")
	}

	err = uc.messageRepo.MarkAllAsRead(ctx, requestID, userID)
	if err != nil {
		uc.logger.Errorf("Failed to mark all messages as read for request %d by user %d: %v", requestID, userID, err)
		return fmt.Errorf("failed to mark all messages as read: %w", err)
	}

	return nil
}

// GetUnreadCount gets count of unread messages for a user in a request
func (uc *MessageUseCaseImpl) GetUnreadCount(ctx context.Context, requestID int64, userID int64) (int64, error) {
	count, err := uc.messageRepo.GetUnreadCount(ctx, requestID, userID)
	if err != nil {
		uc.logger.Errorf("Failed to get unread count for request %d by user %d: %v", requestID, userID, err)
		return 0, fmt.Errorf("failed to get unread count: %w", err)
	}

	return count, nil
}

// GetUnreadMessages gets unread messages for a user
func (uc *MessageUseCaseImpl) GetUnreadMessages(ctx context.Context, userID int64, limit, offset int64) ([]*entities.Message, error) {
	messages, err := uc.messageRepo.GetUnreadMessages(ctx, userID, limit, offset)
	if err != nil {
		uc.logger.Errorf("Failed to get unread messages for user %d: %v", userID, err)
		return nil, fmt.Errorf("failed to get unread messages: %w", err)
	}

	return messages, nil
}

// GetMessageStats gets message statistics
func (uc *MessageUseCaseImpl) GetMessageStats(ctx context.Context, requestID *int64, userID int64, userRole string) (map[string]int64, error) {
	// For non-admins, only show stats for their own messages
	var statsUserID *int64
	if userRole != "admin" {
		statsUserID = &userID
	}

	stats, err := uc.messageRepo.GetMessageStats(ctx, requestID, statsUserID)
	if err != nil {
		uc.logger.Errorf("Failed to get message stats: %v", err)
		return nil, fmt.Errorf("failed to get message stats: %w", err)
	}

	return stats, nil
}

// CreateSystemMessage creates a system message
func (uc *MessageUseCaseImpl) CreateSystemMessage(ctx context.Context, requestID int64, content string) (*entities.Message, error) {
	message := entities.CreateSystemMessage(requestID, content)

	createdMessage, err := uc.messageRepo.Create(ctx, message)
	if err != nil {
		uc.logger.Errorf("Failed to create system message: %v", err)
		return nil, fmt.Errorf("failed to create system message: %w", err)
	}

	// Broadcast system message via WebSocket if hub is available
	if uc.wsHub != nil {
		uc.wsHub.BroadcastChatMessage(createdMessage)
	}

	uc.logger.Infof("System message created successfully: ID=%d, RequestID=%d",
		createdMessage.ID, createdMessage.RequestID)
	return createdMessage, nil
}

// GetMyConversations gets all conversations for the current user
func (uc *MessageUseCaseImpl) GetMyConversations(ctx context.Context, userID int64, userRole string, limit, offset int64) ([]*entities.Conversation, error) {
	conversations, err := uc.messageRepo.GetUserConversations(ctx, userID, limit, offset)
	if err != nil {
		uc.logger.Errorf("Failed to get conversations for user %d: %v", userID, err)
		return nil, fmt.Errorf("failed to get conversations: %w", err)
	}

	// Filter conversations based on user role and access permissions
	var filteredConversations []*entities.Conversation
	for _, conv := range conversations {
		// Check if user has access to this request
		request, err := uc.requestRepo.GetByID(ctx, conv.RequestID)
		if err != nil {
			uc.logger.Warnf("Failed to get request %d for conversation filtering: %v", conv.RequestID, err)
			continue
		}
		if request == nil {
			continue
		}

		if uc.canAccessRequest(request, userID, userRole) {
			filteredConversations = append(filteredConversations, conv)
		}
	}

	uc.logger.Infof("Retrieved %d conversations for user %d", len(filteredConversations), userID)
	return filteredConversations, nil
}

// GetConversationWithUser gets messages in conversation with specific user for a request
func (uc *MessageUseCaseImpl) GetConversationWithUser(ctx context.Context, requestID int64, interlocutorID int64, userID int64, userRole string, limit, offset int64) ([]*entities.Message, error) {
	// Check if request exists and user has access
	request, err := uc.requestRepo.GetByID(ctx, requestID)
	if err != nil {
		uc.logger.Errorf("Failed to get request %d: %v", requestID, err)
		return nil, fmt.Errorf("failed to get request: %w", err)
	}
	if request == nil {
		return nil, fmt.Errorf("request not found")
	}

	// Check permissions
	if !uc.canAccessRequest(request, userID, userRole) {
		return nil, fmt.Errorf("access denied: user cannot view this conversation")
	}

	// Verify that interlocutor exists
	interlocutor, err := uc.userRepo.GetByID(ctx, interlocutorID)
	if err != nil {
		uc.logger.Errorf("Failed to get interlocutor %d: %v", interlocutorID, err)
		return nil, fmt.Errorf("failed to get interlocutor: %w", err)
	}
	if interlocutor == nil {
		return nil, fmt.Errorf("interlocutor not found")
	}

	// Get conversation messages
	messages, err := uc.messageRepo.GetConversationMessages(ctx, requestID, userID, interlocutorID, limit, offset)
	if err != nil {
		uc.logger.Errorf("Failed to get conversation messages for request %d between users %d and %d: %v", requestID, userID, interlocutorID, err)
		return nil, fmt.Errorf("failed to get conversation messages: %w", err)
	}

	uc.logger.Infof("Retrieved %d messages for conversation between users %d and %d in request %d", len(messages), userID, interlocutorID, requestID)
	return messages, nil
}
