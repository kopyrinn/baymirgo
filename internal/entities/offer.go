package entities

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// OfferStatus represents the status of an engineer's offer
type OfferStatus string

const (
	OfferStatusPending   OfferStatus = "pending"   // Предложение ожидает рассмотрения
	OfferStatusAccepted  OfferStatus = "accepted"  // Предложение принято
	OfferStatusRejected  OfferStatus = "rejected"  // Предложение отклонено
	OfferStatusWithdrawn OfferStatus = "withdrawn" // Предложение отозвано инженером
)

// ValidOfferStatuses returns all valid offer statuses
func ValidOfferStatuses() []OfferStatus {
	return []OfferStatus{
		OfferStatusPending,
		OfferStatusAccepted,
		OfferStatusRejected,
		OfferStatusWithdrawn,
	}
}

// IsValid checks if the status is valid
func (s OfferStatus) IsValid() bool {
	for _, status := range ValidOfferStatuses() {
		if s == status {
			return true
		}
	}
	return false
}

// String returns string representation of status
func (s OfferStatus) String() string {
	return string(s)
}

// Offer represents an engineer's offer for a repair request
type Offer struct {
	ID                int64       `json:"id" db:"id"`
	RequestID         int64       `json:"request_id" db:"request_id"`
	EngineerID        int64       `json:"engineer_id" db:"engineer_id"`
	Price             float64     `json:"price" db:"price"`
	Description       string      `json:"description" db:"description"`
	Status            OfferStatus `json:"status" db:"status"`
	EstimatedDuration int         `json:"estimated_duration" db:"estimated_duration"` // в часах
	StartDate         *time.Time  `json:"start_date,omitempty" db:"start_date"`
	Attachments       []string    `json:"attachments" db:"attachments"`
	CreatedAt         time.Time   `json:"created_at" db:"created_at"`
	UpdatedAt         time.Time   `json:"updated_at" db:"updated_at"`

	// Related entities (populated by joins)
	Request  *Request `json:"request,omitempty" db:"-"`
	Engineer *User    `json:"engineer,omitempty" db:"-"`
}

// Validate validates the offer data
func (o *Offer) Validate() error {
	if o.RequestID <= 0 {
		return fmt.Errorf("request ID is required")
	}

	if o.EngineerID <= 0 {
		return fmt.Errorf("engineer ID is required")
	}

	if o.Price < 0 {
		return fmt.Errorf("price cannot be negative")
	}

	if o.Price > 1000000000 {
		return fmt.Errorf("price cannot exceed 1,000,000,000")
	}

	if strings.TrimSpace(o.Description) == "" {
		return fmt.Errorf("description is required")
	}

	if len(o.Description) < 10 {
		return fmt.Errorf("description must be at least 10 characters")
	}

	if len(o.Description) > 2000 {
		return fmt.Errorf("description must be at most 2000 characters")
	}

	if !o.Status.IsValid() {
		return fmt.Errorf("invalid status: %s", o.Status)
	}

	if o.EstimatedDuration <= 0 {
		return fmt.Errorf("estimated duration must be positive")
	}

	if o.EstimatedDuration > 8760 { // 1 year in hours
		return fmt.Errorf("estimated duration cannot exceed 8760 hours (1 year)")
	}

	if o.StartDate != nil && o.StartDate.Before(time.Now().AddDate(0, 0, -1)) {
		return fmt.Errorf("start date cannot be in the past")
	}

	return nil
}

// CanTransitionTo checks if the offer can transition to the given status
func (o *Offer) CanTransitionTo(newStatus OfferStatus) bool {
	switch o.Status {
	case OfferStatusPending:
		return newStatus == OfferStatusAccepted ||
			newStatus == OfferStatusRejected ||
			newStatus == OfferStatusWithdrawn
	case OfferStatusAccepted:
		return false // Accepted offers cannot be changed
	case OfferStatusRejected:
		return false // Rejected offers cannot be changed
	case OfferStatusWithdrawn:
		return newStatus == OfferStatusPending // Can be resubmitted
	default:
		return false
	}
}

// IsEditable checks if the offer can be edited
func (o *Offer) IsEditable() bool {
	return o.Status == OfferStatusPending
}

// IsWithdrawable checks if the offer can be withdrawn by engineer
func (o *Offer) IsWithdrawable() bool {
	return o.Status == OfferStatusPending
}

// IsAcceptable checks if the offer can be accepted by customer
func (o *Offer) IsAcceptable() bool {
	return o.Status == OfferStatusPending
}

// IsRejectable checks if the offer can be rejected by customer
func (o *Offer) IsRejectable() bool {
	return o.Status == OfferStatusPending
}

// OfferFilter represents filters for listing offers
type OfferFilter struct {
	RequestID  *int64       `json:"request_id,omitempty"`
	EngineerID *int64       `json:"engineer_id,omitempty"`
	Status     *OfferStatus `json:"status,omitempty"`
	PriceMin   *float64     `json:"price_min,omitempty"`
	PriceMax   *float64     `json:"price_max,omitempty"`
	DateFrom   *time.Time   `json:"date_from,omitempty"`
	DateTo     *time.Time   `json:"date_to,omitempty"`
	Limit      int64        `json:"limit,omitempty"`
	Offset     int64        `json:"offset,omitempty"`
}

// OfferRepository defines the interface for offer data operations
type OfferRepository interface {
	// Basic CRUD operations
	Create(ctx context.Context, offer *Offer) (*Offer, error)
	GetByID(ctx context.Context, id int64) (*Offer, error)
	Update(ctx context.Context, offer *Offer) (*Offer, error)
	Delete(ctx context.Context, id int64) error

	// List and search operations
	List(ctx context.Context, filter OfferFilter) ([]*Offer, error)
	Count(ctx context.Context, filter OfferFilter) (int64, error)

	// Status operations
	UpdateStatus(ctx context.Context, id int64, status OfferStatus) error
	GetByStatus(ctx context.Context, status OfferStatus, limit, offset int64) ([]*Offer, error)

	// Request and engineer specific operations
	GetByRequestID(ctx context.Context, requestID int64, limit, offset int64) ([]*Offer, error)
	GetByEngineerID(ctx context.Context, engineerID int64, limit, offset int64) ([]*Offer, error)
	GetByEngineerIDWithDetails(ctx context.Context, engineerID int64, limit, offset int64) ([]*Offer, error)

	// Business operations
	GetPendingOffersForRequest(ctx context.Context, requestID int64) ([]*Offer, error)
	GetAcceptedOfferForRequest(ctx context.Context, requestID int64) (*Offer, error)
	RejectAllOtherOffers(ctx context.Context, requestID int64, acceptedOfferID int64) error

	// Statistics
	GetOfferStats(ctx context.Context, engineerID *int64) (map[OfferStatus]int64, error)
	GetAveragePriceByRequest(ctx context.Context, requestID int64) (float64, error)
}
