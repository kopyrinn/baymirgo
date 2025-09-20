package entities

import (
	"time"
)

// RequestStatus represents the status of a repair request
type RequestStatus string

const (
	StatusOpen          RequestStatus = "open"
	StatusInNegotiation RequestStatus = "in_negotiation"
	StatusInProgress    RequestStatus = "in_progress"
	StatusCompleted     RequestStatus = "completed"
	StatusFailed        RequestStatus = "failed"
)

// Request represents a repair request in the system
type Request struct {
	ID          int64         `json:"id" db:"id"`
	MachineID   int64         `json:"machine_id" db:"machine_id"`
	CustomerID  int64         `json:"customer_id" db:"customer_id"`
	Title       string        `json:"title" db:"title"`
	Description string        `json:"description" db:"description"`
	Status      RequestStatus `json:"status" db:"status"`
	Attachments []string      `json:"attachments" db:"attachments"` // JSON array of file URLs
	CreatedAt   time.Time     `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at" db:"updated_at"`

	// Related entities (loaded separately)
	Machine  *Machine `json:"machine,omitempty"`
	Customer *User    `json:"customer,omitempty"`
}

// IsOpen checks if request is open for offers
func (r *Request) IsOpen() bool {
	return r.Status == StatusOpen
}

// IsInNegotiation checks if request is in negotiation phase
func (r *Request) IsInNegotiation() bool {
	return r.Status == StatusInNegotiation
}

// IsInProgress checks if request is being worked on
func (r *Request) IsInProgress() bool {
	return r.Status == StatusInProgress
}

// IsCompleted checks if request is completed
func (r *Request) IsCompleted() bool {
	return r.Status == StatusCompleted
}

// IsFailed checks if request failed
func (r *Request) IsFailed() bool {
	return r.Status == StatusFailed
}

// CanTransitionTo checks if status transition is valid
func (r *Request) CanTransitionTo(newStatus RequestStatus) bool {
	switch r.Status {
	case StatusOpen:
		return newStatus == StatusInNegotiation
	case StatusInNegotiation:
		return newStatus == StatusInProgress || newStatus == StatusOpen
	case StatusInProgress:
		return newStatus == StatusCompleted || newStatus == StatusFailed
	case StatusCompleted, StatusFailed:
		return false // Terminal states
	default:
		return false
	}
}

// UpdateStatus updates the request status if transition is valid
func (r *Request) UpdateStatus(newStatus RequestStatus) bool {
	if r.CanTransitionTo(newStatus) {
		r.Status = newStatus
		r.UpdatedAt = time.Now()
		return true
	}
	return false
}
