package entities

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// NotificationType represents the type of notification
type NotificationType string

const (
	NotificationTypeInfo     NotificationType = "info"
	NotificationTypeWarning  NotificationType = "warning"
	NotificationTypeError    NotificationType = "error"
	NotificationTypeSuccess  NotificationType = "success"
	NotificationTypeRequest  NotificationType = "request"
	NotificationTypeOffer    NotificationType = "offer"
	NotificationTypeMessage  NotificationType = "message"
	NotificationTypeRepair   NotificationType = "repair"
	NotificationTypeSystem   NotificationType = "system"
)

// ValidNotificationTypes returns all valid notification types
func ValidNotificationTypes() []NotificationType {
	return []NotificationType{
		NotificationTypeInfo,
		NotificationTypeWarning,
		NotificationTypeError,
		NotificationTypeSuccess,
		NotificationTypeRequest,
		NotificationTypeOffer,
		NotificationTypeMessage,
		NotificationTypeRepair,
		NotificationTypeSystem,
	}
}

// IsValid checks if the notification type is valid
func (nt NotificationType) IsValid() bool {
	for _, notificationType := range ValidNotificationTypes() {
		if nt == notificationType {
			return true
		}
	}
	return false
}

// String returns string representation of notification type
func (nt NotificationType) String() string {
	return string(nt)
}

// NotificationStatus represents the status of a notification
type NotificationStatus string

const (
	NotificationStatusUnread NotificationStatus = "unread"
	NotificationStatusRead   NotificationStatus = "read"
	NotificationStatusHidden NotificationStatus = "hidden"
)

// ValidNotificationStatuses returns all valid notification statuses
func ValidNotificationStatuses() []NotificationStatus {
	return []NotificationStatus{
		NotificationStatusUnread,
		NotificationStatusRead,
		NotificationStatusHidden,
	}
}

// IsValid checks if the notification status is valid
func (ns NotificationStatus) IsValid() bool {
	for _, status := range ValidNotificationStatuses() {
		if ns == status {
			return true
		}
	}
	return false
}

// String returns string representation of notification status
func (ns NotificationStatus) String() string {
	return string(ns)
}

// NotificationPriority represents the priority of a notification
type NotificationPriority string

const (
	NotificationPriorityLow      NotificationPriority = "low"
	NotificationPriorityNormal   NotificationPriority = "normal"
	NotificationPriorityHigh     NotificationPriority = "high"
	NotificationPriorityCritical NotificationPriority = "critical"
)

// ValidNotificationPriorities returns all valid notification priorities
func ValidNotificationPriorities() []NotificationPriority {
	return []NotificationPriority{
		NotificationPriorityLow,
		NotificationPriorityNormal,
		NotificationPriorityHigh,
		NotificationPriorityCritical,
	}
}

// IsValid checks if the notification priority is valid
func (np NotificationPriority) IsValid() bool {
	for _, priority := range ValidNotificationPriorities() {
		if np == priority {
			return true
		}
	}
	return false
}

// String returns string representation of notification priority
func (np NotificationPriority) String() string {
	return string(np)
}

// Notification represents a notification in the system
type Notification struct {
	ID           int64                `json:"id" db:"id"`
	UserID       int64                `json:"user_id" db:"user_id"`
	Type         NotificationType     `json:"type" db:"type"`
	Status       NotificationStatus   `json:"status" db:"status"`
	Priority     NotificationPriority `json:"priority" db:"priority"`
	Title        string               `json:"title" db:"title"`
	Message      string               `json:"message" db:"message"`
	EntityType   string               `json:"entity_type" db:"entity_type"` // e.g., "request", "offer", "repair_history"
	EntityID     *int64               `json:"entity_id,omitempty" db:"entity_id"`
	ActionURL    string               `json:"action_url" db:"action_url"`
	ActionText   string               `json:"action_text" db:"action_text"`
	Metadata     string               `json:"metadata" db:"metadata"` // JSON object for additional data
	ExpiresAt    *time.Time           `json:"expires_at,omitempty" db:"expires_at"`
	ReadAt       *time.Time           `json:"read_at,omitempty" db:"read_at"`
	CreatedAt    time.Time            `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time            `json:"updated_at" db:"updated_at"`
	
	// Related entities (populated by joins)
	User *User `json:"user,omitempty" db:"-"`
}

// Validate validates the notification data
func (n *Notification) Validate() error {
	if n.UserID <= 0 {
		return fmt.Errorf("user ID is required")
	}
	
	if !n.Type.IsValid() {
		return fmt.Errorf("invalid notification type: %s", n.Type)
	}
	
	if !n.Status.IsValid() {
		return fmt.Errorf("invalid notification status: %s", n.Status)
	}
	
	if !n.Priority.IsValid() {
		return fmt.Errorf("invalid notification priority: %s", n.Priority)
	}
	
	if strings.TrimSpace(n.Title) == "" {
		return fmt.Errorf("title is required")
	}
	
	if len(n.Title) > 200 {
		return fmt.Errorf("title must be at most 200 characters")
	}
	
	if strings.TrimSpace(n.Message) == "" {
		return fmt.Errorf("message is required")
	}
	
	if len(n.Message) > 1000 {
		return fmt.Errorf("message must be at most 1000 characters")
	}
	
	if strings.TrimSpace(n.EntityType) == "" {
		return fmt.Errorf("entity type is required")
	}
	
	if len(n.EntityType) > 50 {
		return fmt.Errorf("entity type must be at most 50 characters")
	}
	
	if len(n.ActionURL) > 500 {
		return fmt.Errorf("action URL must be at most 500 characters")
	}
	
	if len(n.ActionText) > 100 {
		return fmt.Errorf("action text must be at most 100 characters")
	}
	
	if len(n.Metadata) > 2000 {
		return fmt.Errorf("metadata must be at most 2000 characters")
	}
	
	// Validate expiration date
	if n.ExpiresAt != nil && n.ExpiresAt.Before(time.Now()) {
		return fmt.Errorf("expiration date cannot be in the past")
	}
	
	return nil
}

// IsUnread checks if the notification is unread
func (n *Notification) IsUnread() bool {
	return n.Status == NotificationStatusUnread
}

// IsRead checks if the notification is read
func (n *Notification) IsRead() bool {
	return n.Status == NotificationStatusRead
}

// IsHidden checks if the notification is hidden
func (n *Notification) IsHidden() bool {
	return n.Status == NotificationStatusHidden
}

// IsExpired checks if the notification is expired
func (n *Notification) IsExpired() bool {
	return n.ExpiresAt != nil && n.ExpiresAt.Before(time.Now())
}

// IsHighPriority checks if the notification has high or critical priority
func (n *Notification) IsHighPriority() bool {
	return n.Priority == NotificationPriorityHigh || n.Priority == NotificationPriorityCritical
}

// IsCritical checks if the notification is critical
func (n *Notification) IsCritical() bool {
	return n.Priority == NotificationPriorityCritical
}

// MarkAsRead marks the notification as read
func (n *Notification) MarkAsRead() {
	n.Status = NotificationStatusRead
	now := time.Now()
	n.ReadAt = &now
	n.UpdatedAt = now
}

// MarkAsUnread marks the notification as unread
func (n *Notification) MarkAsUnread() {
	n.Status = NotificationStatusUnread
	n.ReadAt = nil
	n.UpdatedAt = time.Now()
}

// Hide hides the notification
func (n *Notification) Hide() {
	n.Status = NotificationStatusHidden
	n.UpdatedAt = time.Now()
}

// GetTimeAgo returns a human-readable time ago string
func (n *Notification) GetTimeAgo() string {
	now := time.Now()
	diff := now.Sub(n.CreatedAt)
	
	if diff < time.Minute {
		return "just now"
	} else if diff < time.Hour {
		minutes := int(diff.Minutes())
		if minutes == 1 {
			return "1 minute ago"
		}
		return fmt.Sprintf("%d minutes ago", minutes)
	} else if diff < 24*time.Hour {
		hours := int(diff.Hours())
		if hours == 1 {
			return "1 hour ago"
		}
		return fmt.Sprintf("%d hours ago", hours)
	} else {
		days := int(diff.Hours() / 24)
		if days == 1 {
			return "1 day ago"
		}
		return fmt.Sprintf("%d days ago", days)
	}
}

// NotificationFilter represents filters for listing notifications
type NotificationFilter struct {
	UserID     *int64                `json:"user_id,omitempty"`
	Type       *NotificationType     `json:"type,omitempty"`
	Status     *NotificationStatus   `json:"status,omitempty"`
	Priority   *NotificationPriority `json:"priority,omitempty"`
	EntityType *string               `json:"entity_type,omitempty"`
	EntityID   *int64                `json:"entity_id,omitempty"`
	DateFrom   *time.Time            `json:"date_from,omitempty"`
	DateTo     *time.Time            `json:"date_to,omitempty"`
	Search     string                `json:"search,omitempty"` // Search in title, message
	Limit      int64                 `json:"limit,omitempty"`
	Offset     int64                 `json:"offset,omitempty"`
}

// NotificationRepository defines the interface for notification data operations
type NotificationRepository interface {
	// Basic CRUD operations
	Create(ctx context.Context, notification *Notification) (*Notification, error)
	GetByID(ctx context.Context, id int64) (*Notification, error)
	Update(ctx context.Context, notification *Notification) (*Notification, error)
	Delete(ctx context.Context, id int64) error
	
	// List and search operations
	List(ctx context.Context, filter NotificationFilter) ([]*Notification, error)
	Count(ctx context.Context, filter NotificationFilter) (int64, error)
	
	// User-specific operations
	GetByUser(ctx context.Context, userID int64, limit, offset int64) ([]*Notification, error)
	GetUnreadByUser(ctx context.Context, userID int64, limit, offset int64) ([]*Notification, error)
	GetUnreadCount(ctx context.Context, userID int64) (int64, error)
	
	// Status operations
	MarkAsRead(ctx context.Context, id int64, userID int64) error
	MarkAsUnread(ctx context.Context, id int64, userID int64) error
	MarkAllAsRead(ctx context.Context, userID int64) error
	Hide(ctx context.Context, id int64, userID int64) error
	
	// Bulk operations
	CreateBulk(ctx context.Context, notifications []*Notification) error
	DeleteExpired(ctx context.Context) (int64, error)
	
	// Statistics
	GetNotificationStats(ctx context.Context, userID *int64) (map[string]interface{}, error)
}
