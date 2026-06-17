package entities

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// RequestStatus represents the status of a repair request
type RequestStatus string

const (
	RequestStatusPending   RequestStatus = "pending"   // Новая заявка, ожидает предложений
	RequestStatusActive    RequestStatus = "active"    // Принято предложение, работа в процессе
	RequestStatusCompleted RequestStatus = "completed" // Ремонт завершен
	RequestStatusCancelled RequestStatus = "cancelled" // Заявка отменена
	RequestStatusRejected  RequestStatus = "rejected"  // Заявка отклонена (нет подходящих предложений)
)

// ValidRequestStatuses returns all valid request statuses
func ValidRequestStatuses() []RequestStatus {
	return []RequestStatus{
		RequestStatusPending,
		RequestStatusActive,
		RequestStatusCompleted,
		RequestStatusCancelled,
		RequestStatusRejected,
	}
}

// IsValidStatus checks if the status is valid
func (s RequestStatus) IsValid() bool {
	for _, status := range ValidRequestStatuses() {
		if s == status {
			return true
		}
	}
	return false
}

// String returns string representation of status
func (s RequestStatus) String() string {
	return string(s)
}

// RequestPriority represents the priority level of a request
type RequestPriority string

const (
	RequestPriorityLow      RequestPriority = "low"
	RequestPriorityMedium   RequestPriority = "medium"
	RequestPriorityHigh     RequestPriority = "high"
	RequestPriorityCritical RequestPriority = "critical"
)

// ValidRequestPriorities returns all valid request priorities
func ValidRequestPriorities() []RequestPriority {
	return []RequestPriority{
		RequestPriorityLow,
		RequestPriorityMedium,
		RequestPriorityHigh,
		RequestPriorityCritical,
	}
}

// IsValid checks if the priority is valid
func (p RequestPriority) IsValid() bool {
	for _, priority := range ValidRequestPriorities() {
		if p == priority {
			return true
		}
	}
	return false
}

// String returns string representation of priority
func (p RequestPriority) String() string {
	return string(p)
}

// RequestSource describes how the repair request was created.
type RequestSource string

const (
	RequestSourceMarketplace      RequestSource = "marketplace"
	RequestSourceAvailabilitySlot RequestSource = "availability_slot"
)

// ValidRequestSources returns all supported request sources.
func ValidRequestSources() []RequestSource {
	return []RequestSource{
		RequestSourceMarketplace,
		RequestSourceAvailabilitySlot,
	}
}

// IsValid checks if the request source is supported.
func (s RequestSource) IsValid() bool {
	for _, source := range ValidRequestSources() {
		if s == source {
			return true
		}
	}
	return false
}

// String returns string representation of request source.
func (s RequestSource) String() string {
	return string(s)
}

// Request represents a repair request in the system
type Request struct {
	ID                             int64           `json:"id" db:"id"`
	CustomerID                     int64           `json:"customer_id" db:"customer_id"`
	MachineID                      int64           `json:"machine_id" db:"machine_id"`
	TargetEngineerID               *int64          `json:"target_engineer_id,omitempty" db:"target_engineer_id"`
	SourceAvailabilitySlotID       *int64          `json:"source_availability_slot_id,omitempty" db:"source_availability_slot_id"`
	RequestSource                  RequestSource   `json:"request_source" db:"request_source"`
	Title                          string          `json:"title" db:"title"`
	Description                    string          `json:"description" db:"description"`
	Status                         RequestStatus   `json:"status" db:"status"`
	Priority                       RequestPriority `json:"priority" db:"priority"`
	Location                       string          `json:"location" db:"location"`
	Attachments                    []string        `json:"attachments" db:"attachments"`
	Budget                         *float64        `json:"budget,omitempty" db:"budget"`
	Deadline                       *time.Time      `json:"deadline,omitempty" db:"deadline"`
	EngineerResponseMessage        string          `json:"engineer_response_message,omitempty" db:"engineer_response_message"`
	EngineerProposedPrice          *float64        `json:"engineer_proposed_price,omitempty" db:"engineer_proposed_price"`
	EngineerEstimatedDurationHours *int            `json:"engineer_estimated_duration_hours,omitempty" db:"engineer_estimated_duration_hours"`
	EngineerProposedStartDate      *time.Time      `json:"engineer_proposed_start_date,omitempty" db:"engineer_proposed_start_date"`
	EngineerResponseAt             *time.Time      `json:"engineer_response_at,omitempty" db:"engineer_response_at"`
	CreatedAt                      time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt                      time.Time       `json:"updated_at" db:"updated_at"`

	// Related entities (populated by joins)
	Customer *User    `json:"customer,omitempty" db:"-"`
	Machine  *Machine `json:"machine,omitempty" db:"-"`
}

// Validate validates the request data
func (r *Request) Validate() error {
	if r.CustomerID <= 0 {
		return fmt.Errorf("customer ID is required")
	}

	if r.MachineID <= 0 {
		return fmt.Errorf("machine ID is required")
	}

	if strings.TrimSpace(r.Title) == "" {
		return fmt.Errorf("title is required")
	}

	if len(r.Title) > 200 {
		return fmt.Errorf("title must be at most 200 characters")
	}

	if strings.TrimSpace(r.Description) == "" {
		return fmt.Errorf("description is required")
	}

	if len(r.Description) > 2000 {
		return fmt.Errorf("description must be at most 2000 characters")
	}

	if !r.Status.IsValid() {
		return fmt.Errorf("invalid status: %s", r.Status)
	}

	if !r.Priority.IsValid() {
		return fmt.Errorf("invalid priority: %s", r.Priority)
	}

	if r.RequestSource == "" {
		r.RequestSource = RequestSourceMarketplace
	}

	if !r.RequestSource.IsValid() {
		return fmt.Errorf("invalid request source: %s", r.RequestSource)
	}

	if r.RequestSource == RequestSourceAvailabilitySlot {
		if r.TargetEngineerID == nil || *r.TargetEngineerID <= 0 {
			return fmt.Errorf("target engineer ID is required for availability slot requests")
		}
		if r.SourceAvailabilitySlotID == nil || *r.SourceAvailabilitySlotID <= 0 {
			return fmt.Errorf("source availability slot ID is required for availability slot requests")
		}
	}

	if strings.TrimSpace(r.Location) == "" {
		return fmt.Errorf("location is required")
	}

	if len(r.Location) > 500 {
		return fmt.Errorf("location must be at most 500 characters")
	}

	if r.Budget != nil && *r.Budget < 0 {
		return fmt.Errorf("budget cannot be negative")
	}

	if r.Deadline != nil && r.Deadline.Before(time.Now()) {
		return fmt.Errorf("deadline cannot be in the past")
	}

	return nil
}

// CanTransitionTo checks if the request can transition to the given status
func (r *Request) CanTransitionTo(newStatus RequestStatus) bool {
	switch r.Status {
	case RequestStatusPending:
		return newStatus == RequestStatusActive ||
			newStatus == RequestStatusCancelled ||
			newStatus == RequestStatusRejected
	case RequestStatusActive:
		return newStatus == RequestStatusCompleted ||
			newStatus == RequestStatusCancelled
	case RequestStatusCompleted:
		return false // Completed requests cannot be changed
	case RequestStatusCancelled:
		return false // Cancelled requests cannot be changed
	case RequestStatusRejected:
		return newStatus == RequestStatusPending // Can be reopened
	default:
		return false
	}
}

// IsEditable checks if the request can be edited
func (r *Request) IsEditable() bool {
	return r.Status == RequestStatusPending
}

// IsCancellable checks if the request can be cancelled
func (r *Request) IsCancellable() bool {
	return r.Status == RequestStatusPending || r.Status == RequestStatusActive
}

// IsActive checks if the request is in active state
func (r *Request) IsActive() bool {
	return r.Status == RequestStatusActive
}

// IsCompleted checks if the request is completed
func (r *Request) IsCompleted() bool {
	return r.Status == RequestStatusCompleted
}

// RequestFilter represents filters for listing requests
type RequestFilter struct {
	CustomerID               *int64           `json:"customer_id,omitempty"`
	MachineID                *int64           `json:"machine_id,omitempty"`
	TargetEngineerID         *int64           `json:"target_engineer_id,omitempty"`
	SourceAvailabilitySlotID *int64           `json:"source_availability_slot_id,omitempty"`
	Status                   *RequestStatus   `json:"status,omitempty"`
	Priority                 *RequestPriority `json:"priority,omitempty"`
	RequestSource            *RequestSource   `json:"request_source,omitempty"`
	Search                   string           `json:"search,omitempty"`
	DateFrom                 *time.Time       `json:"date_from,omitempty"`
	DateTo                   *time.Time       `json:"date_to,omitempty"`
	Limit                    int64            `json:"limit,omitempty"`
	Offset                   int64            `json:"offset,omitempty"`
}

// RequestRepository defines the interface for request data operations
type RequestRepository interface {
	// Basic CRUD operations
	Create(ctx context.Context, request *Request) (*Request, error)
	GetByID(ctx context.Context, id int64) (*Request, error)
	Update(ctx context.Context, request *Request) (*Request, error)
	Delete(ctx context.Context, id int64) error

	// List and search operations
	List(ctx context.Context, filter RequestFilter) ([]*Request, error)
	Count(ctx context.Context, filter RequestFilter) (int64, error)
	Search(ctx context.Context, query string, limit, offset int64) ([]*Request, error)

	// Status operations
	UpdateStatus(ctx context.Context, id int64, status RequestStatus) error
	GetByStatus(ctx context.Context, status RequestStatus, limit, offset int64) ([]*Request, error)

	// Customer and machine specific operations
	GetByCustomerID(ctx context.Context, customerID int64, limit, offset int64) ([]*Request, error)
	GetByMachineID(ctx context.Context, machineID int64, limit, offset int64) ([]*Request, error)

	// Statistics
	GetStatusCounts(ctx context.Context, customerID *int64) (map[RequestStatus]int64, error)
}
