package websocket

import (
	"sync"
	"time"

	"github.com/Olzzhas/baimir-go/internal/entities"
	"github.com/Olzzhas/baimir-go/pkg/logger"
)

// MessageType represents different types of WebSocket messages
type MessageType string

const (
	MessageTypeChat         MessageType = "chat"
	MessageTypeNotification MessageType = "notification"
	MessageTypeStatus       MessageType = "status"
	MessageTypeError        MessageType = "error"
)

// WebSocketMessage represents a message sent over WebSocket
type WebSocketMessage struct {
	Type      MessageType `json:"type"`
	RequestID int64       `json:"request_id,omitempty"`
	Data      interface{} `json:"data"`
	Timestamp int64       `json:"timestamp"`
}

// Client represents a WebSocket client
type Client struct {
	ID        string
	UserID    int64
	UserRole  string
	RequestID int64 // The request this client is connected to
	Conn      WebSocketConnection
	Send      chan WebSocketMessage
	Hub       *Hub
}

// WebSocketConnection interface for testability
type WebSocketConnection interface {
	WriteJSON(v interface{}) error
	ReadJSON(v interface{}) error
	Close() error
}

// Hub maintains the set of active clients and broadcasts messages to them
type Hub struct {
	// Registered clients by request ID
	clients map[int64]map[*Client]bool

	// Register requests from clients
	register chan *Client

	// Unregister requests from clients
	unregister chan *Client

	// Inbound messages from clients
	broadcast chan WebSocketMessage

	// Mutex for thread safety
	mutex sync.RWMutex

	logger *logger.Logger
}

// NewHub creates a new WebSocket hub
func NewHub(logger *logger.Logger) *Hub {
	return &Hub{
		clients:    make(map[int64]map[*Client]bool),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		broadcast:  make(chan WebSocketMessage),
		logger:     logger,
	}
}

// Run starts the hub
func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.registerClient(client)

		case client := <-h.unregister:
			h.unregisterClient(client)

		case message := <-h.broadcast:
			h.broadcastMessage(message)
		}
	}
}

// RegisterClient registers a new client
func (h *Hub) RegisterClient(client *Client) {
	h.register <- client
}

// UnregisterClient unregisters a client
func (h *Hub) UnregisterClient(client *Client) {
	h.unregister <- client
}

// BroadcastToRequest broadcasts a message to all clients in a specific request
func (h *Hub) BroadcastToRequest(requestID int64, message WebSocketMessage) {
	message.RequestID = requestID
	h.broadcast <- message
}

// BroadcastToUser broadcasts a message to a specific user across all their connections
func (h *Hub) BroadcastToUser(userID int64, message WebSocketMessage) {
	h.mutex.RLock()
	defer h.mutex.RUnlock()

	for _, clientMap := range h.clients {
		for client := range clientMap {
			if client.UserID == userID {
				select {
				case client.Send <- message:
				default:
					h.logger.Warnf("Failed to send message to client %s (user %d)", client.ID, userID)
				}
			}
		}
	}
}

// registerClient handles client registration
func (h *Hub) registerClient(client *Client) {
	h.mutex.Lock()
	defer h.mutex.Unlock()

	if h.clients[client.RequestID] == nil {
		h.clients[client.RequestID] = make(map[*Client]bool)
	}
	h.clients[client.RequestID][client] = true

	h.logger.Infof("Client registered: ID=%s, UserID=%d, RequestID=%d, Total clients: %d",
		client.ID, client.UserID, client.RequestID, h.GetAllConnectedClients())

	// Send welcome message
	welcomeMessage := WebSocketMessage{
		Type: MessageTypeStatus,
		Data: map[string]interface{}{
			"status":  "connected",
			"message": "Successfully connected to chat",
		},
		Timestamp: getCurrentTimestamp(),
	}

	select {
	case client.Send <- welcomeMessage:
	default:
		h.logger.Warnf("Failed to send welcome message to client %s", client.ID)
	}
}

// unregisterClient handles client unregistration
func (h *Hub) unregisterClient(client *Client) {
	h.mutex.Lock()
	defer h.mutex.Unlock()

	if clientMap, exists := h.clients[client.RequestID]; exists {
		if _, exists := clientMap[client]; exists {
			delete(clientMap, client)
			close(client.Send)

			// Remove empty request maps
			if len(clientMap) == 0 {
				delete(h.clients, client.RequestID)
			}

			h.logger.Infof("Client unregistered: ID=%s, UserID=%d, RequestID=%d, Remaining clients: %d",
				client.ID, client.UserID, client.RequestID, h.GetAllConnectedClients()-1)
		}
	}
}

// broadcastMessage handles message broadcasting
func (h *Hub) broadcastMessage(message WebSocketMessage) {
	h.mutex.RLock()
	defer h.mutex.RUnlock()

	if clientMap, exists := h.clients[message.RequestID]; exists {
		clientCount := len(clientMap)
		h.logger.Infof("Broadcasting message type=%s to %d clients for request %d",
			message.Type, clientCount, message.RequestID)

		successCount := 0
		for client := range clientMap {
			select {
			case client.Send <- message:
				// Message sent successfully
				successCount++
			default:
				// Client's send channel is full, log warning but don't close connection
				h.logger.Warnf("Client %s send channel full, message dropped", client.ID)
				// Don't delete client or close connection - let it recover
			}
		}

		h.logger.Infof("Message broadcast completed: %d/%d clients received message",
			successCount, clientCount)
	} else {
		h.logger.Warnf("No clients found for request %d, message not broadcast", message.RequestID)
	}
}

// GetConnectedClients returns the number of connected clients for a request
func (h *Hub) GetConnectedClients(requestID int64) int {
	h.mutex.RLock()
	defer h.mutex.RUnlock()

	if clientMap, exists := h.clients[requestID]; exists {
		return len(clientMap)
	}
	return 0
}

// GetAllConnectedClients returns total number of connected clients
func (h *Hub) GetAllConnectedClients() int {
	h.mutex.RLock()
	defer h.mutex.RUnlock()

	total := 0
	for _, clientMap := range h.clients {
		total += len(clientMap)
	}
	return total
}

// BroadcastChatMessage broadcasts a chat message to request participants
func (h *Hub) BroadcastChatMessage(message *entities.Message) {
	wsMessage := WebSocketMessage{
		Type:      MessageTypeChat,
		RequestID: message.RequestID,
		Data:      message,
		Timestamp: getCurrentTimestamp(),
	}

	h.BroadcastToRequest(message.RequestID, wsMessage)
}

// BroadcastNotification broadcasts a notification to a user
func (h *Hub) BroadcastNotification(userID int64, notification interface{}) {
	wsMessage := WebSocketMessage{
		Type:      MessageTypeNotification,
		Data:      notification,
		Timestamp: getCurrentTimestamp(),
	}

	h.BroadcastToUser(userID, wsMessage)
}

// getCurrentTimestamp returns current Unix timestamp in milliseconds
func getCurrentTimestamp() int64 {
	return getCurrentTime().UnixNano() / int64(1000000)
}

// getCurrentTime returns current time (for easier testing)
var getCurrentTime = func() time.Time {
	return time.Now()
}
