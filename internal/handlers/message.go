package handlers

import (
	"fmt"
	"mime/multipart"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Olzzhas/baimir-go/internal/entities"
	"github.com/Olzzhas/baimir-go/internal/usecases"
	"github.com/Olzzhas/baimir-go/pkg/logger"
	"github.com/gin-gonic/gin"
)

// MessageHandler handles HTTP requests for messages
type MessageHandler struct {
	messageUseCase usecases.MessageUseCase
	fileUseCase    usecases.FileUseCase
	logger         *logger.Logger
}

// NewMessageHandler creates a new message handler
func NewMessageHandler(messageUseCase usecases.MessageUseCase, fileUseCase usecases.FileUseCase, logger *logger.Logger) *MessageHandler {
	return &MessageHandler{
		messageUseCase: messageUseCase,
		fileUseCase:    fileUseCase,
		logger:         logger,
	}
}

// CreateMessageRequest represents the request body for creating a message
type CreateMessageRequest struct {
	RequestID   int64                `json:"request_id" binding:"required"`
	ReceiverID  *int64               `json:"receiver_id,omitempty"`
	Type        entities.MessageType `json:"type" binding:"required"`
	Content     string               `json:"content" binding:"required"`
	Attachments []string             `json:"attachments,omitempty"`
}

// UpdateMessageRequest represents the request body for updating a message
type UpdateMessageRequest struct {
	Content     string   `json:"content" binding:"required"`
	Attachments []string `json:"attachments,omitempty"`
}

// MessageResponse represents the response structure for messages
type MessageResponse struct {
	Success bool              `json:"success"`
	Message string            `json:"message,omitempty"`
	Data    *entities.Message `json:"data,omitempty"`
	Error   string            `json:"error,omitempty"`
}

// MessagesListResponse represents the response structure for message lists
type MessagesListResponse struct {
	Success  bool                `json:"success"`
	Messages []*entities.Message `json:"messages"`
	Count    int64               `json:"count"`
	Error    string              `json:"error,omitempty"`
}

// ConversationsListResponse represents the response structure for conversations list
type ConversationsListResponse struct {
	Success       bool                     `json:"success"`
	Conversations []*entities.Conversation `json:"conversations"`
	Count         int64                    `json:"count"`
	Error         string                   `json:"error,omitempty"`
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

// CreateMessageWithFiles creates a new message with file attachments
func (h *MessageHandler) CreateMessageWithFiles(c *gin.Context) {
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

	// Parse form data
	requestIDStr := c.PostForm("request_id")
	if requestIDStr == "" {
		c.JSON(http.StatusBadRequest, MessageResponse{
			Success: false,
			Error:   "request_id is required",
		})
		return
	}

	requestID, err := strconv.ParseInt(requestIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, MessageResponse{
			Success: false,
			Error:   "Invalid request_id format",
		})
		return
	}

	// Parse optional receiver_id
	var receiverID *int64
	if receiverIDStr := c.PostForm("receiver_id"); receiverIDStr != "" {
		if parsed, err := strconv.ParseInt(receiverIDStr, 10, 64); err == nil {
			receiverID = &parsed
		}
	}

	// Get message type (default to file if files are uploaded)
	messageType := entities.MessageTypeFile
	if typeStr := c.PostForm("type"); typeStr != "" {
		messageType = entities.MessageType(typeStr)
		if !messageType.IsValid() {
			c.JSON(http.StatusBadRequest, MessageResponse{
				Success: false,
				Error:   "Invalid message type",
			})
			return
		}
	}

	// Get content
	content := c.PostForm("content")
	if strings.TrimSpace(content) == "" {
		content = "📎 File attachment" // Default content for file messages
	}

	// Create message entity first
	message := &entities.Message{
		RequestID:   requestID,
		ReceiverID:  receiverID,
		Type:        messageType,
		Content:     content,
		Attachments: []string{}, // Will be updated after file uploads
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

	// Handle file uploads if any
	var uploadedFiles []*entities.File
	var attachmentPaths []string
	form := c.Request.MultipartForm
	if form != nil && form.File != nil {
		files := form.File["files"]
		for _, fileHeader := range files {
			// Upload each file
			file, err := h.uploadFileForMessage(c, fileHeader, createdMessage.ID, userID.(int64), userRole.(string))
			if err != nil {
				h.logger.Warnf("Failed to upload file %s: %v", fileHeader.Filename, err)
				// Continue with other files, don't fail the whole message
				continue
			}
			uploadedFiles = append(uploadedFiles, file)
			// Add file path to attachments
			attachmentPaths = append(attachmentPaths, file.StoragePath)
		}
	}

	// Update message with attachment paths if any files were uploaded
	if len(attachmentPaths) > 0 {
		updatedMessageEntity := &entities.Message{
			ID:          createdMessage.ID,
			Attachments: attachmentPaths,
			UpdatedAt:   time.Now(),
		}

		updatedMessage, err := h.messageUseCase.UpdateMessage(c.Request.Context(), updatedMessageEntity, userID.(int64), userRole.(string))
		if err != nil {
			h.logger.Warnf("Failed to update message with attachments: %v", err)
			// Don't fail the request, message was created successfully
		} else {
			createdMessage = updatedMessage
		}
	}

	c.JSON(http.StatusCreated, gin.H{
		"success":            true,
		"message":            "Message created successfully",
		"files_count":        len(uploadedFiles),
		"data":               createdMessage,
		"uploaded_files":     uploadedFiles,
		"action":             "message_created",
		"should_close_modal": true,
		"show_notification":  true,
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

// uploadFileForMessage uploads a file and associates it with a message
func (h *MessageHandler) uploadFileForMessage(c *gin.Context, fileHeader *multipart.FileHeader, messageID int64, userID int64, userRole string) (*entities.File, error) {
	if h.fileUseCase == nil {
		return nil, fmt.Errorf("file upload not supported")
	}

	// Validate file size (100MB limit)
	if fileHeader.Size > 100*1024*1024 {
		return nil, fmt.Errorf("file size exceeds 100MB limit")
	}

	if fileHeader.Size <= 0 {
		return nil, fmt.Errorf("file is empty")
	}

	// Check allowed file types
	allowedTypes := map[string]bool{
		"image/jpeg":         true,
		"image/png":          true,
		"image/gif":          true,
		"image/webp":         true,
		"application/pdf":    true,
		"text/plain":         true,
		"application/msword": true,
		"application/vnd.openxmlformats-officedocument.wordprocessingml.document": true,
		"application/vnd.ms-excel": true,
		"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet": true,
		"application/zip":              true,
		"application/x-rar-compressed": true,
		"video/mp4":                    true,
		"video/avi":                    true,
		"video/quicktime":              true,
		"audio/mpeg":                   true,
		"audio/wav":                    true,
		"audio/ogg":                    true,
	}

	// Open file to check content type
	file, err := fileHeader.Open()
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	// Read first 512 bytes to detect content type
	buffer := make([]byte, 512)
	_, err = file.Read(buffer)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	mimeType := http.DetectContentType(buffer)
	if !allowedTypes[mimeType] {
		return nil, fmt.Errorf("file type not allowed: %s", mimeType)
	}

	// Upload file
	uploadedFile, err := h.fileUseCase.UploadFile(
		c.Request.Context(),
		fileHeader,
		"message",
		&messageID,
		"Message attachment",
		[]string{"message", "attachment"},
		userID,
		userRole,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to upload file: %w", err)
	}

	return uploadedFile, nil
}

// GetMyConversations gets all conversations for the current user
func (h *MessageHandler) GetMyConversations(c *gin.Context) {
	// Get user info from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, ConversationsListResponse{
			Success: false,
			Error:   "User not authenticated",
		})
		return
	}

	userRole, exists := c.Get("user_role")
	if !exists {
		c.JSON(http.StatusUnauthorized, ConversationsListResponse{
			Success: false,
			Error:   "User role not found",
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

	conversations, err := h.messageUseCase.GetMyConversations(c.Request.Context(), userID.(int64), userRole.(string), limit, offset)
	if err != nil {
		h.logger.Errorf("Failed to get conversations for user %d: %v", userID.(int64), err)
		c.JSON(http.StatusInternalServerError, ConversationsListResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, ConversationsListResponse{
		Success:       true,
		Conversations: conversations,
		Count:         int64(len(conversations)),
	})
}

// GetConversationWithUser gets messages in conversation with specific user
func (h *MessageHandler) GetConversationWithUser(c *gin.Context) {
	// Parse request ID
	requestID, err := strconv.ParseInt(c.Param("request_id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, MessagesListResponse{
			Success: false,
			Error:   "Invalid request ID",
		})
		return
	}

	// Parse interlocutor ID
	interlocutorID, err := strconv.ParseInt(c.Param("interlocutor_id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, MessagesListResponse{
			Success: false,
			Error:   "Invalid interlocutor ID",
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

	messages, err := h.messageUseCase.GetConversationWithUser(c.Request.Context(), requestID, interlocutorID, userID.(int64), userRole.(string), limit, offset)
	if err != nil {
		h.logger.Errorf("Failed to get conversation messages: %v", err)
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
