package handlers

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"

	"github.com/Olzzhas/baimir-go/internal/entities"
	"github.com/Olzzhas/baimir-go/internal/usecases"
	ws "github.com/Olzzhas/baimir-go/internal/websocket"
	"github.com/Olzzhas/baimir-go/pkg/logger"
)

// WebSocketHandler handles WebSocket connections for real-time chat
type WebSocketHandler struct {
	hub            *ws.Hub
	messageUseCase usecases.MessageUseCaseInterface
	requestUseCase *usecases.RequestUseCaseImpl
	upgrader       websocket.Upgrader
	logger         *logger.Logger
}

// NewWebSocketHandler creates a new WebSocket handler
func NewWebSocketHandler(
	hub *ws.Hub,
	messageUseCase usecases.MessageUseCaseInterface,
	requestUseCase *usecases.RequestUseCaseImpl,
	logger *logger.Logger,
) *WebSocketHandler {
	return &WebSocketHandler{
		hub:            hub,
		messageUseCase: messageUseCase,
		requestUseCase: requestUseCase,
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				// In production, implement proper origin checking
				return true
			},
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
		},
		logger: logger,
	}
}

// GorillWebSocketConnection wraps gorilla websocket connection
type GorillaWebSocketConnection struct {
	conn *websocket.Conn
}

func (g *GorillaWebSocketConnection) WriteJSON(v interface{}) error {
	return g.conn.WriteJSON(v)
}

func (g *GorillaWebSocketConnection) ReadJSON(v interface{}) error {
	return g.conn.ReadJSON(v)
}

func (g *GorillaWebSocketConnection) Close() error {
	return g.conn.Close()
}

// HandleWebSocket handles WebSocket connection for chat
func (h *WebSocketHandler) HandleWebSocket(c *gin.Context) {
	// Get request ID from URL parameter
	requestIDStr := c.Param("request_id")
	requestID, err := strconv.ParseInt(requestIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request ID"})
		return
	}

	// Get user info from context (set by auth middleware)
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

	// Check if user has access to this request
	request, err := h.requestUseCase.GetRequestByID(c.Request.Context(), requestID)
	if err != nil {
		h.logger.Errorf("User %d cannot access request %d: %v", userID.(int64), requestID, err)
		c.JSON(http.StatusForbidden, gin.H{"error": "Request not found"})
		return
	}

	// Check permissions based on user role
	if userRole.(string) == "customer" && request.CustomerID != userID.(int64) {
		h.logger.Errorf("Customer %d cannot access request %d (owner: %d)", userID.(int64), requestID, request.CustomerID)
		c.JSON(http.StatusForbidden, gin.H{"error": "Access denied to this request"})
		return
	}

	// Upgrade HTTP connection to WebSocket
	conn, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		h.logger.Errorf("Failed to upgrade connection to WebSocket: %v", err)
		return
	}

	// Create client
	client := &ws.Client{
		ID:        uuid.New().String(),
		UserID:    userID.(int64),
		UserRole:  userRole.(string),
		RequestID: requestID,
		Conn:      &GorillaWebSocketConnection{conn: conn},
		Send:      make(chan ws.WebSocketMessage, 1024), // Increased buffer size
		Hub:       h.hub,
	}

	// Register client with hub
	h.hub.RegisterClient(client)

	// Start goroutines for reading and writing
	go h.writePump(client)
	go h.readPump(client)

	h.logger.Infof("WebSocket connection established: UserID=%d, RequestID=%d",
		userID.(int64), requestID)
}

// readPump pumps messages from the websocket connection to the hub
func (h *WebSocketHandler) readPump(client *ws.Client) {
	defer func() {
		h.hub.UnregisterClient(client)
		client.Conn.Close()
	}()

	// Set read deadline and pong handler for keepalive
	conn := client.Conn.(*GorillaWebSocketConnection).conn
	conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	conn.SetPongHandler(func(string) error {
		conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	for {
		var message ws.WebSocketMessage
		err := client.Conn.ReadJSON(&message)
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				h.logger.Errorf("WebSocket error for client %s: %v", client.ID, err)
			}
			break
		}

		// Handle different message types
		switch message.Type {
		case ws.MessageTypeChat:
			h.handleChatMessage(client, message)
		default:
			h.logger.Warnf("Unknown message type from client %s: %s", client.ID, message.Type)
		}
	}
}

// writePump pumps messages from the hub to the websocket connection
func (h *WebSocketHandler) writePump(client *ws.Client) {
	ticker := time.NewTicker(54 * time.Second)
	defer func() {
		ticker.Stop()
		client.Conn.Close()
	}()

	conn := client.Conn.(*GorillaWebSocketConnection).conn

	for {
		select {
		case message, ok := <-client.Send:
			conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				// The hub closed the channel
				conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			if err := client.Conn.WriteJSON(message); err != nil {
				h.logger.Errorf("Failed to write message to client %s: %v", client.ID, err)
				return
			}

		case <-ticker.C:
			conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// handleChatMessage handles incoming chat messages
func (h *WebSocketHandler) handleChatMessage(client *ws.Client, wsMessage ws.WebSocketMessage) {
	// Extract message data
	messageData, ok := wsMessage.Data.(map[string]interface{})
	if !ok {
		h.sendErrorToClient(client, "Invalid message format")
		return
	}

	content, ok := messageData["content"].(string)
	if !ok || content == "" {
		h.sendErrorToClient(client, "Message content is required")
		return
	}

	// Get receiver ID if specified
	var receiverID *int64
	if receiverIDFloat, exists := messageData["receiver_id"]; exists && receiverIDFloat != nil {
		if receiverIDVal, ok := receiverIDFloat.(float64); ok {
			receiverIDInt := int64(receiverIDVal)
			receiverID = &receiverIDInt
		}
	}

	// Get attachments if specified
	var attachments []string
	if attachmentsInterface, exists := messageData["attachments"]; exists {
		if attachmentsSlice, ok := attachmentsInterface.([]interface{}); ok {
			for _, attachment := range attachmentsSlice {
				if attachmentStr, ok := attachment.(string); ok {
					attachments = append(attachments, attachmentStr)
				}
			}
		}
	}

	// Create message entity
	message := &entities.Message{
		RequestID:   client.RequestID,
		SenderID:    client.UserID,
		ReceiverID:  receiverID,
		Type:        entities.MessageTypeText,
		Content:     content,
		Attachments: attachments,
		IsRead:      false,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// Save message to database
	createdMessage, err := h.messageUseCase.CreateMessage(
		context.Background(),
		message,
		client.UserID,
		client.UserRole,
	)
	if err != nil {
		h.logger.Errorf("Failed to create message from WebSocket: %v", err)
		h.sendErrorToClient(client, "Failed to send message")
		return
	}

	// Broadcast message to all clients in the request
	h.hub.BroadcastChatMessage(createdMessage)

	h.logger.Infof("Chat message sent via WebSocket: ID=%d, RequestID=%d, SenderID=%d",
		createdMessage.ID, createdMessage.RequestID, createdMessage.SenderID)
}

// sendErrorToClient sends an error message to a specific client
func (h *WebSocketHandler) sendErrorToClient(client *ws.Client, errorMessage string) {
	errorMsg := ws.WebSocketMessage{
		Type: ws.MessageTypeError,
		Data: map[string]interface{}{
			"error": errorMessage,
		},
		Timestamp: time.Now().UnixNano() / int64(1000000),
	}

	select {
	case client.Send <- errorMsg:
	default:
		h.logger.Warnf("Failed to send error message to client %s", client.ID)
	}
}

// GetChatStats returns WebSocket connection statistics
func (h *WebSocketHandler) GetChatStats(c *gin.Context) {
	requestIDStr := c.Query("request_id")

	stats := map[string]interface{}{
		"total_connections": h.hub.GetAllConnectedClients(),
	}

	if requestIDStr != "" {
		if requestID, err := strconv.ParseInt(requestIDStr, 10, 64); err == nil {
			stats["request_connections"] = h.hub.GetConnectedClients(requestID)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"stats":   stats,
	})
}
