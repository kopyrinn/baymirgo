package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/Olzzhas/baimir-go/internal/entities"
	"github.com/Olzzhas/baimir-go/internal/usecases"
	"github.com/Olzzhas/baimir-go/pkg/logger"
)

// MessageHandler handles HTTP requests for messages
type MessageHandler struct {
	messageUseCase usecases.MessageUseCase
	logger         *logger.Logger
}

// NewMessageHandler creates a new message handler
func NewMessageHandler(messageUseCase usecases.MessageUseCase, logger *logger.Logger) *MessageHandler {
	return &MessageHandler{
		messageUseCase: messageUseCase,
		logger:         logger,
	}
}

// CreateMessageRequest represents the request body for creating a message
type CreateMessageRequest struct {
	RequestID   int64                   `json:"request_id" binding:"required"`
	ReceiverID  *int64                  `json:"receiver_id,omitempty"`
	Type        entities.MessageType    `json:"type" binding:"required"`
	Content     string                  `json:"content" binding:"required"`
	Attachments []string                `json:"attachments,omitempty"`
}

// UpdateMessageRequest represents the request body for updating a message
type UpdateMessageRequest struct {
	Content     string   `json:"content" binding:"required"`
	Attachments []string `json:"attachments,omitempty"`
}

// MessageResponse represents the response structure for messages
type MessageResponse struct {
	Success bool               `json:"success"`
	Message string             `json:"message,omitempty"`
	Data    *entities.Message  `json:"data,omitempty"`
	Error   string             `json:"error,omitempty"`
}

// MessagesListResponse represents the response structure for message lists
type MessagesListResponse struct {
	Success  bool                `json:"success"`
	Messages []*entities.Message `json:"messages"`
	Count    int64               `json:"count"`
	Error    string              `json:"error,omitempty"`
}

// CreateMessage creates a new message
func (h *MessageHandler) CreateMessage(c *gin.Context) {
	var req CreateMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, MessageResponse{
			Success: false,
			Error:   "Invalid request data: " + err.Error(),
		})
		return
	}

	// Get user info from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, MessageResponse{
			Success: false,
			Error:   "User not authenticated",
		})
		return
	}

	userRole, exists := c.Get("user_role")
	if !exists {
		c.JSON(http.StatusUnauthorized, MessageResponse{
			Success: false,
			Error:   "User role not found",
		})
		return
	}

	// Create message entity
	message := &entities.Message{
		RequestID:   req.RequestID,
		ReceiverID:  req.ReceiverID,
		Type:        req.Type,
		Content:     req.Content,
		Attachments: req.Attachments,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// Create message through use case
	createdMessage, err := h.messageUseCase.CreateMessage(c.Request.Context(), message, userID.(int64), userRole.(string))
	if err != nil {
		h.logger.Errorf("Failed to create message: %v", err)
		c.JSON(http.StatusBadRequest, MessageResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, MessageResponse{
		Success: true,
		Message: "Message created successfully",
		Data:    createdMessage,
	})
}

// GetMessage retrieves a message by ID
func (h *MessageHandler) GetMessage(c *gin.Context) {
	messageID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, MessageResponse{
			Success: false,
			Error:   "Invalid message ID",
		})
		return
	}

	// Get user info from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, MessageResponse{
			Success: false,
			Error:   "User not authenticated",
		})
		return
	}

	userRole, exists := c.Get("user_role")
	if !exists {
		c.JSON(http.StatusUnauthorized, MessageResponse{
			Success: false,
			Error:   "User role not found",
		})
		return
	}

	message, err := h.messageUseCase.GetMessage(c.Request.Context(), messageID, userID.(int64), userRole.(string))
	if err != nil {
		h.logger.Errorf("Failed to get message %d: %v", messageID, err)
		c.JSON(http.StatusNotFound, MessageResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, MessageResponse{
		Success: true,
		Data:    message,
	})
}

// UpdateMessage updates an existing message
func (h *MessageHandler) UpdateMessage(c *gin.Context) {
	messageID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, MessageResponse{
			Success: false,
			Error:   "Invalid message ID",
		})
		return
	}

	var req UpdateMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, MessageResponse{
			Success: false,
			Error:   "Invalid request data: " + err.Error(),
		})
		return
	}

	// Get user info from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, MessageResponse{
			Success: false,
			Error:   "User not authenticated",
		})
		return
	}

	userRole, exists := c.Get("user_role")
	if !exists {
		c.JSON(http.StatusUnauthorized, MessageResponse{
			Success: false,
			Error:   "User role not found",
		})
		return
	}

	// Create updated message entity
	message := &entities.Message{
		ID:          messageID,
		Content:     req.Content,
		Attachments: req.Attachments,
		UpdatedAt:   time.Now(),
	}

	updatedMessage, err := h.messageUseCase.UpdateMessage(c.Request.Context(), message, userID.(int64), userRole.(string))
	if err != nil {
		h.logger.Errorf("Failed to update message %d: %v", messageID, err)
		c.JSON(http.StatusBadRequest, MessageResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, MessageResponse{
		Success: true,
		Message: "Message updated successfully",
		Data:    updatedMessage,
	})
}

// DeleteMessage deletes a message
func (h *MessageHandler) DeleteMessage(c *gin.Context) {
	messageID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, MessageResponse{
			Success: false,
			Error:   "Invalid message ID",
		})
		return
	}

	// Get user info from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, MessageResponse{
			Success: false,
			Error:   "User not authenticated",
		})
		return
	}

	userRole, exists := c.Get("user_role")
	if !exists {
		c.JSON(http.StatusUnauthorized, MessageResponse{
			Success: false,
			Error:   "User role not found",
		})
		return
	}

	err = h.messageUseCase.DeleteMessage(c.Request.Context(), messageID, userID.(int64), userRole.(string))
	if err != nil {
		h.logger.Errorf("Failed to delete message %d: %v", messageID, err)
		c.JSON(http.StatusBadRequest, MessageResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, MessageResponse{
		Success: true,
		Message: "Message deleted successfully",
	})
}

// ListMessages lists messages with filtering
func (h *MessageHandler) ListMessages(c *gin.Context) {
	// Get user info from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, MessagesListResponse{
			Success: false,
			Error:   "User not authenticated",
		})
		return
	}

	userRole, exists := c.Get("user_role")
	if !exists {
		c.JSON(http.StatusUnauthorized, MessagesListResponse{
			Success: false,
			Error:   "User role not found",
		})
		return
	}

	// Parse query parameters
	filter := entities.MessageFilter{}
	
	if requestID := c.Query("request_id"); requestID != "" {
		if id, err := strconv.ParseInt(requestID, 10, 64); err == nil {
			filter.RequestID = &id
		}
	}
	
	if senderID := c.Query("sender_id"); senderID != "" {
		if id, err := strconv.ParseInt(senderID, 10, 64); err == nil {
			filter.SenderID = &id
		}
	}
	
	if receiverID := c.Query("receiver_id"); receiverID != "" {
		if id, err := strconv.ParseInt(receiverID, 10, 64); err == nil {
			filter.ReceiverID = &id
		}
	}
	
	if msgType := c.Query("type"); msgType != "" {
		messageType := entities.MessageType(msgType)
		if messageType.IsValid() {
			filter.Type = &messageType
		}
	}
	
	if isRead := c.Query("is_read"); isRead != "" {
		if read, err := strconv.ParseBool(isRead); err == nil {
			filter.IsRead = &read
		}
	}
	
	if search := c.Query("search"); search != "" {
		filter.Search = search
	}
	
	// Parse pagination
	limit := int64(20) // default
	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.ParseInt(l, 10, 64); err == nil && parsed > 0 {
			limit = parsed
		}
	}
	filter.Limit = limit
	
	offset := int64(0) // default
	if o := c.Query("offset"); o != "" {
		if parsed, err := strconv.ParseInt(o, 10, 64); err == nil && parsed >= 0 {
			offset = parsed
		}
	}
	filter.Offset = offset

	messages, count, err := h.messageUseCase.ListMessages(c.Request.Context(), filter, userID.(int64), userRole.(string))
	if err != nil {
		h.logger.Errorf("Failed to list messages: %v", err)
		c.JSON(http.StatusInternalServerError, MessagesListResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, MessagesListResponse{
		Success:  true,
		Messages: messages,
		Count:    count,
	})
}

// GetRequestMessages gets messages for a specific request
func (h *MessageHandler) GetRequestMessages(c *gin.Context) {
	requestID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, MessagesListResponse{
			Success: false,
			Error:   "Invalid request ID",
		})
		return
	}

	// Get user info from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, MessagesListResponse{
			Success: false,
			Error:   "User not authenticated",
		})
		return
	}

	userRole, exists := c.Get("user_role")
	if !exists {
		c.JSON(http.StatusUnauthorized, MessagesListResponse{
			Success: false,
			Error:   "User role not found",
		})
		return
	}

	// Parse pagination
	limit := int64(50) // default
	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.ParseInt(l, 10, 64); err == nil && parsed > 0 {
			limit = parsed
		}
	}

	offset := int64(0) // default
	if o := c.Query("offset"); o != "" {
		if parsed, err := strconv.ParseInt(o, 10, 64); err == nil && parsed >= 0 {
			offset = parsed
		}
	}

	messages, err := h.messageUseCase.GetRequestMessages(c.Request.Context(), requestID, userID.(int64), userRole.(string), limit, offset)
	if err != nil {
		h.logger.Errorf("Failed to get messages for request %d: %v", requestID, err)
		c.JSON(http.StatusBadRequest, MessagesListResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, MessagesListResponse{
		Success:  true,
		Messages: messages,
		Count:    int64(len(messages)),
	})
}

// MarkMessageAsRead marks a message as read
func (h *MessageHandler) MarkMessageAsRead(c *gin.Context) {
	messageID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, MessageResponse{
			Success: false,
			Error:   "Invalid message ID",
		})
		return
	}

	// Get user info from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, MessageResponse{
			Success: false,
			Error:   "User not authenticated",
		})
		return
	}

	err = h.messageUseCase.MarkMessageAsRead(c.Request.Context(), messageID, userID.(int64))
	if err != nil {
		h.logger.Errorf("Failed to mark message %d as read: %v", messageID, err)
		c.JSON(http.StatusBadRequest, MessageResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, MessageResponse{
		Success: true,
		Message: "Message marked as read",
	})
}

// MarkAllMessagesAsRead marks all messages in a request as read
func (h *MessageHandler) MarkAllMessagesAsRead(c *gin.Context) {
	requestID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, MessageResponse{
			Success: false,
			Error:   "Invalid request ID",
		})
		return
	}

	// Get user info from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, MessageResponse{
			Success: false,
			Error:   "User not authenticated",
		})
		return
	}

	err = h.messageUseCase.MarkAllMessagesAsRead(c.Request.Context(), requestID, userID.(int64))
	if err != nil {
		h.logger.Errorf("Failed to mark all messages as read for request %d: %v", requestID, err)
		c.JSON(http.StatusBadRequest, MessageResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, MessageResponse{
		Success: true,
		Message: "All messages marked as read",
	})
}

// GetUnreadMessages gets unread messages for the current user
func (h *MessageHandler) GetUnreadMessages(c *gin.Context) {
	// Get user info from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, MessagesListResponse{
			Success: false,
			Error:   "User not authenticated",
		})
		return
	}

	// Parse pagination
	limit := int64(20) // default
	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.ParseInt(l, 10, 64); err == nil && parsed > 0 {
			limit = parsed
		}
	}

	offset := int64(0) // default
	if o := c.Query("offset"); o != "" {
		if parsed, err := strconv.ParseInt(o, 10, 64); err == nil && parsed >= 0 {
			offset = parsed
		}
	}

	messages, err := h.messageUseCase.GetUnreadMessages(c.Request.Context(), userID.(int64), limit, offset)
	if err != nil {
		h.logger.Errorf("Failed to get unread messages for user %d: %v", userID.(int64), err)
		c.JSON(http.StatusInternalServerError, MessagesListResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, MessagesListResponse{
		Success:  true,
		Messages: messages,
		Count:    int64(len(messages)),
	})
}

// GetMessageStats gets message statistics
func (h *MessageHandler) GetMessageStats(c *gin.Context) {
	// Get user info from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"error":   "User not authenticated",
		})
		return
	}

	userRole, exists := c.Get("user_role")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"error":   "User role not found",
		})
		return
	}

	// Parse optional request_id parameter
	var requestID *int64
	if reqID := c.Query("request_id"); reqID != "" {
		if id, err := strconv.ParseInt(reqID, 10, 64); err == nil {
			requestID = &id
		}
	}

	stats, err := h.messageUseCase.GetMessageStats(c.Request.Context(), requestID, userID.(int64), userRole.(string))
	if err != nil {
		h.logger.Errorf("Failed to get message stats: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success":    true,
		"stats":      stats,
		"request_id": requestID,
	})
}
