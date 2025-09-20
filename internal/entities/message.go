package entities

import (
	"time"
)

// Message represents a message in the chat system
type Message struct {
	ID          int64     `json:"id" db:"id"`
	RequestID   int64     `json:"request_id" db:"request_id"`
	SenderID    int64     `json:"sender_id" db:"sender_id"`
	ReceiverID  int64     `json:"receiver_id" db:"receiver_id"`
	Content     string    `json:"content" db:"content"`
	Attachments []string  `json:"attachments" db:"attachments"` // JSON array of file URLs
	CreatedAt   time.Time `json:"created_at" db:"created_at"`

	// Related entities (loaded separately)
	Request  *Request `json:"request,omitempty"`
	Sender   *User    `json:"sender,omitempty"`
	Receiver *User    `json:"receiver,omitempty"`
}

// HasAttachments checks if message has attachments
func (m *Message) HasAttachments() bool {
	return len(m.Attachments) > 0
}
