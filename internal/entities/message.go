package entities

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// MessageType represents the type of message
type MessageType string

const (
	MessageTypeText   MessageType = "text"
	MessageTypeFile   MessageType = "file"
	MessageTypeImage  MessageType = "image"
	MessageTypeSystem MessageType = "system" // System notifications
)

// ValidMessageTypes returns all valid message types
func ValidMessageTypes() []MessageType {
	return []MessageType{
		MessageTypeText,
		MessageTypeFile,
		MessageTypeImage,
		MessageTypeSystem,
	}
}

// IsValid checks if the message type is valid
func (t MessageType) IsValid() bool {
	for _, msgType := range ValidMessageTypes() {
		if t == msgType {
			return true
		}
	}
	return false
}

// String returns string representation of message type
func (t MessageType) String() string {
	return string(t)
}

// Message represents a message in the chat system
type Message struct {
	ID          int64       `json:"id" db:"id"`
	RequestID   int64       `json:"request_id" db:"request_id"`
	SenderID    int64       `json:"sender_id" db:"sender_id"`
	ReceiverID  *int64      `json:"receiver_id,omitempty" db:"receiver_id"` // null for broadcast messages
	Type        MessageType `json:"type" db:"type"`
	Content     string      `json:"content" db:"content"`
	Attachments []string    `json:"attachments" db:"attachments"`
	IsRead      bool        `json:"is_read" db:"is_read"`
	ReadAt      *time.Time  `json:"read_at,omitempty" db:"read_at"`
	CreatedAt   time.Time   `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at" db:"updated_at"`

	// Related entities (populated by joins)
	Request  *Request `json:"request,omitempty" db:"-"`
	Sender   *User    `json:"sender,omitempty" db:"-"`
	Receiver *User    `json:"receiver,omitempty" db:"-"`
}

// Validate validates the message data
func (m *Message) Validate() error {
	if m.RequestID <= 0 {
		return fmt.Errorf("request ID is required")
	}

	// System messages can have SenderID = 0, others require SenderID > 0
	if m.Type != MessageTypeSystem && m.SenderID <= 0 {
		return fmt.Errorf("sender ID is required")
	}

	if !m.Type.IsValid() {
		return fmt.Errorf("invalid message type: %s", m.Type)
	}

	if strings.TrimSpace(m.Content) == "" && len(m.Attachments) == 0 {
		return fmt.Errorf("message must have content or attachments")
	}

	if len(m.Content) > 5000 {
		return fmt.Errorf("message content must be at most 5000 characters")
	}

	if len(m.Attachments) > 10 {
		return fmt.Errorf("message can have at most 10 attachments")
	}

	// Validate attachment file names
	for _, attachment := range m.Attachments {
		if strings.TrimSpace(attachment) == "" {
			return fmt.Errorf("attachment filename cannot be empty")
		}
		if len(attachment) > 255 {
			return fmt.Errorf("attachment filename must be at most 255 characters")
		}
	}

	return nil
}

// MarkAsRead marks the message as read
func (m *Message) MarkAsRead() {
	if !m.IsRead {
		m.IsRead = true
		now := time.Now()
		m.ReadAt = &now
		m.UpdatedAt = now
	}
}

// IsSystemMessage checks if the message is a system message
func (m *Message) IsSystemMessage() bool {
	return m.Type == MessageTypeSystem
}

// HasAttachments checks if message has attachments
func (m *Message) HasAttachments() bool {
	return len(m.Attachments) > 0
}

// MessageFilter represents filters for listing messages
type MessageFilter struct {
	RequestID  *int64       `json:"request_id,omitempty"`
	SenderID   *int64       `json:"sender_id,omitempty"`
	ReceiverID *int64       `json:"receiver_id,omitempty"`
	Type       *MessageType `json:"type,omitempty"`
	IsRead     *bool        `json:"is_read,omitempty"`
	DateFrom   *time.Time   `json:"date_from,omitempty"`
	DateTo     *time.Time   `json:"date_to,omitempty"`
	Search     string       `json:"search,omitempty"` // Search in content
	Limit      int64        `json:"limit,omitempty"`
	Offset     int64        `json:"offset,omitempty"`
}

// MessageRepository defines the interface for message data operations
type MessageRepository interface {
	// Basic CRUD operations
	Create(ctx context.Context, message *Message) (*Message, error)
	GetByID(ctx context.Context, id int64) (*Message, error)
	Update(ctx context.Context, message *Message) (*Message, error)
	Delete(ctx context.Context, id int64) error

	// List and search operations
	List(ctx context.Context, filter MessageFilter) ([]*Message, error)
	Count(ctx context.Context, filter MessageFilter) (int64, error)

	// Request-specific operations
	GetByRequestID(ctx context.Context, requestID int64, limit, offset int64) ([]*Message, error)
	GetConversation(ctx context.Context, requestID int64, userID1, userID2 int64, limit, offset int64) ([]*Message, error)

	// Read status operations
	MarkAsRead(ctx context.Context, messageID int64, userID int64) error
	MarkAllAsRead(ctx context.Context, requestID int64, userID int64) error
	GetUnreadCount(ctx context.Context, requestID int64, userID int64) (int64, error)
	GetUnreadMessages(ctx context.Context, userID int64, limit, offset int64) ([]*Message, error)

	// Statistics
	GetMessageStats(ctx context.Context, requestID *int64, userID *int64) (map[string]int64, error)
	GetLastMessage(ctx context.Context, requestID int64) (*Message, error)

	// Conversations
	GetUserConversations(ctx context.Context, userID int64, limit, offset int64) ([]*Conversation, error)
	GetConversationMessages(ctx context.Context, requestID int64, userID int64, interlocutorID int64, limit, offset int64) ([]*Message, error)
}

// CreateSystemMessage creates a system message for notifications
func CreateSystemMessage(requestID int64, content string) *Message {
	return &Message{
		RequestID:   requestID,
		SenderID:    0, // System sender
		Type:        MessageTypeSystem,
		Content:     content,
		Attachments: []string{},
		IsRead:      false,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
}

// MessageNotification represents a message notification
type MessageNotification struct {
	MessageID    int64       `json:"message_id"`
	RequestID    int64       `json:"request_id"`
	SenderID     int64       `json:"sender_id"`
	ReceiverID   *int64      `json:"receiver_id,omitempty"`
	Type         MessageType `json:"type"`
	Content      string      `json:"content"`
	CreatedAt    time.Time   `json:"created_at"`
	SenderName   string      `json:"sender_name"`
	RequestTitle string      `json:"request_title"`
}

// Conversation represents a conversation between users
type Conversation struct {
	RequestID        int64     `json:"request_id"`
	RequestTitle     string    `json:"request_title"`
	InterlocutorID   int64     `json:"interlocutor_id"`
	InterlocutorName string    `json:"interlocutor_name"`
	InterlocutorRole string    `json:"interlocutor_role"`
	LastMessage      *Message  `json:"last_message,omitempty"`
	UnreadCount      int64     `json:"unread_count"`
	UpdatedAt        time.Time `json:"updated_at"`
}
