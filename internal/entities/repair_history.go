package entities

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// RepairStatus represents the status of a repair
type RepairStatus string

const (
	RepairStatusInProgress RepairStatus = "in_progress"
	RepairStatusCompleted  RepairStatus = "completed"
	RepairStatusFailed     RepairStatus = "failed"
	RepairStatusCancelled  RepairStatus = "cancelled"
)

// ValidRepairStatuses returns all valid repair statuses
func ValidRepairStatuses() []RepairStatus {
	return []RepairStatus{
		RepairStatusInProgress,
		RepairStatusCompleted,
		RepairStatusFailed,
		RepairStatusCancelled,
	}
}

// IsValid checks if the repair status is valid
func (s RepairStatus) IsValid() bool {
	for _, status := range ValidRepairStatuses() {
		if s == status {
			return true
		}
	}
	return false
}

// String returns string representation of repair status
func (s RepairStatus) String() string {
	return string(s)
}

// RepairPriority represents the priority of a repair
type RepairPriority string

const (
	RepairPriorityLow      RepairPriority = "low"
	RepairPriorityMedium   RepairPriority = "medium"
	RepairPriorityHigh     RepairPriority = "high"
	RepairPriorityCritical RepairPriority = "critical"
)

// ValidRepairPriorities returns all valid repair priorities
func ValidRepairPriorities() []RepairPriority {
	return []RepairPriority{
		RepairPriorityLow,
		RepairPriorityMedium,
		RepairPriorityHigh,
		RepairPriorityCritical,
	}
}

// IsValid checks if the repair priority is valid
func (p RepairPriority) IsValid() bool {
	for _, priority := range ValidRepairPriorities() {
		if p == priority {
			return true
		}
	}
	return false
}

// String returns string representation of repair priority
func (p RepairPriority) String() string {
	return string(p)
}

// RepairHistory represents a repair history record
type RepairHistory struct {
	ID                int64          `json:"id" db:"id"`
	RequestID         int64          `json:"request_id" db:"request_id"`
	MachineID         int64          `json:"machine_id" db:"machine_id"`
	EngineerID        int64          `json:"engineer_id" db:"engineer_id"`
	CustomerID        int64          `json:"customer_id" db:"customer_id"`
	OfferID           *int64         `json:"offer_id,omitempty" db:"offer_id"`
	Title             string         `json:"title" db:"title"`
	Description       string         `json:"description" db:"description"`
	Status            RepairStatus   `json:"status" db:"status"`
	Priority          RepairPriority `json:"priority" db:"priority"`
	StartDate         time.Time      `json:"start_date" db:"start_date"`
	EndDate           *time.Time     `json:"end_date,omitempty" db:"end_date"`
	EstimatedDuration int            `json:"estimated_duration" db:"estimated_duration"`     // in hours
	ActualDuration    *int           `json:"actual_duration,omitempty" db:"actual_duration"` // in hours
	Cost              float64        `json:"cost" db:"cost"`
	PartsUsed         []string       `json:"parts_used" db:"parts_used"`
	WorkPerformed     string         `json:"work_performed" db:"work_performed"`
	Issues            string         `json:"issues" db:"issues"`
	Resolution        string         `json:"resolution" db:"resolution"`
	QualityRating     *int           `json:"quality_rating,omitempty" db:"quality_rating"` // 1-5 stars
	CustomerFeedback  string         `json:"customer_feedback" db:"customer_feedback"`
	Attachments       []string       `json:"attachments" db:"attachments"`
	CreatedAt         time.Time      `json:"created_at" db:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at" db:"updated_at"`
	EngineerPhone     string         `json:"engineer_phone,omitempty" db:"-"`
	CustomerPhone     string         `json:"customer_phone,omitempty" db:"-"`

	// Related entities (populated by joins)
	Request  *Request `json:"request,omitempty" db:"-"`
	Machine  *Machine `json:"machine,omitempty" db:"-"`
	Engineer *User    `json:"engineer,omitempty" db:"-"`
	Customer *User    `json:"customer,omitempty" db:"-"`
	Offer    *Offer   `json:"offer,omitempty" db:"-"`
}

// Validate validates the repair history data
func (rh *RepairHistory) Validate() error {
	if rh.RequestID <= 0 {
		return fmt.Errorf("request ID is required")
	}

	if rh.MachineID <= 0 {
		return fmt.Errorf("machine ID is required")
	}

	if rh.EngineerID <= 0 {
		return fmt.Errorf("engineer ID is required")
	}

	if rh.CustomerID <= 0 {
		return fmt.Errorf("customer ID is required")
	}

	if strings.TrimSpace(rh.Title) == "" {
		return fmt.Errorf("title is required")
	}

	if len(rh.Title) > 200 {
		return fmt.Errorf("title must be at most 200 characters")
	}

	if len(rh.Description) > 2000 {
		return fmt.Errorf("description must be at most 2000 characters")
	}

	if !rh.Status.IsValid() {
		return fmt.Errorf("invalid repair status: %s", rh.Status)
	}

	if !rh.Priority.IsValid() {
		return fmt.Errorf("invalid repair priority: %s", rh.Priority)
	}

	if rh.EstimatedDuration <= 0 {
		return fmt.Errorf("estimated duration must be positive")
	}

	if rh.ActualDuration != nil && *rh.ActualDuration <= 0 {
		return fmt.Errorf("actual duration must be positive")
	}

	if rh.Cost < 0 {
		return fmt.Errorf("cost cannot be negative")
	}

	if rh.QualityRating != nil && (*rh.QualityRating < 1 || *rh.QualityRating > 5) {
		return fmt.Errorf("quality rating must be between 1 and 5")
	}

	if len(rh.WorkPerformed) > 5000 {
		return fmt.Errorf("work performed description must be at most 5000 characters")
	}

	if len(rh.Issues) > 2000 {
		return fmt.Errorf("issues description must be at most 2000 characters")
	}

	if len(rh.Resolution) > 2000 {
		return fmt.Errorf("resolution description must be at most 2000 characters")
	}

	if len(rh.CustomerFeedback) > 1000 {
		return fmt.Errorf("customer feedback must be at most 1000 characters")
	}

	if len(rh.PartsUsed) > 50 {
		return fmt.Errorf("repair can have at most 50 parts")
	}

	if len(rh.Attachments) > 20 {
		return fmt.Errorf("repair can have at most 20 attachments")
	}

	// Validate part names
	for _, part := range rh.PartsUsed {
		if strings.TrimSpace(part) == "" {
			return fmt.Errorf("part name cannot be empty")
		}
		if len(part) > 100 {
			return fmt.Errorf("part name must be at most 100 characters")
		}
	}

	// Validate attachment file names
	for _, attachment := range rh.Attachments {
		if strings.TrimSpace(attachment) == "" {
			return fmt.Errorf("attachment filename cannot be empty")
		}
		if len(attachment) > 255 {
			return fmt.Errorf("attachment filename must be at most 255 characters")
		}
	}

	return nil
}

// IsCompleted checks if the repair is completed
func (rh *RepairHistory) IsCompleted() bool {
	return rh.Status == RepairStatusCompleted
}

// IsFailed checks if the repair failed
func (rh *RepairHistory) IsFailed() bool {
	return rh.Status == RepairStatusFailed
}

// IsInProgress checks if the repair is in progress
func (rh *RepairHistory) IsInProgress() bool {
	return rh.Status == RepairStatusInProgress
}

// IsCancelled checks if the repair was cancelled
func (rh *RepairHistory) IsCancelled() bool {
	return rh.Status == RepairStatusCancelled
}

// CanUpdateStatus checks if status can be updated to the new status
func (rh *RepairHistory) CanUpdateStatus(newStatus RepairStatus) bool {
	// Define valid status transitions
	validTransitions := map[RepairStatus][]RepairStatus{
		RepairStatusInProgress: {RepairStatusCompleted, RepairStatusFailed, RepairStatusCancelled},
		RepairStatusCompleted:  {},                       // Completed repairs cannot change status
		RepairStatusFailed:     {RepairStatusInProgress}, // Failed repairs can be restarted
		RepairStatusCancelled:  {RepairStatusInProgress}, // Cancelled repairs can be restarted
	}

	allowedStatuses, exists := validTransitions[rh.Status]
	if !exists {
		return false
	}

	for _, status := range allowedStatuses {
		if status == newStatus {
			return true
		}
	}

	return false
}

// CompleteRepair marks the repair as completed and sets end date
func (rh *RepairHistory) CompleteRepair() error {
	if !rh.CanUpdateStatus(RepairStatusCompleted) {
		return fmt.Errorf("cannot complete repair with current status: %s", rh.Status)
	}

	rh.Status = RepairStatusCompleted
	now := time.Now()
	rh.EndDate = &now
	rh.UpdatedAt = now

	// Calculate actual duration if not set
	if rh.ActualDuration == nil {
		duration := int(now.Sub(rh.StartDate).Hours())
		rh.ActualDuration = &duration
	}

	return nil
}

// GetDurationHours returns the duration in hours (actual if completed, estimated otherwise)
func (rh *RepairHistory) GetDurationHours() int {
	if rh.ActualDuration != nil {
		return *rh.ActualDuration
	}
	return rh.EstimatedDuration
}

// HasParts checks if the repair used any parts
func (rh *RepairHistory) HasParts() bool {
	return len(rh.PartsUsed) > 0
}

// HasAttachments checks if the repair has attachments
func (rh *RepairHistory) HasAttachments() bool {
	return len(rh.Attachments) > 0
}

// HasCustomerFeedback checks if customer provided feedback
func (rh *RepairHistory) HasCustomerFeedback() bool {
	return strings.TrimSpace(rh.CustomerFeedback) != ""
}

// RepairHistoryFilter represents filters for listing repair history
type RepairHistoryFilter struct {
	RequestID  *int64          `json:"request_id,omitempty"`
	MachineID  *int64          `json:"machine_id,omitempty"`
	EngineerID *int64          `json:"engineer_id,omitempty"`
	CustomerID *int64          `json:"customer_id,omitempty"`
	Status     *RepairStatus   `json:"status,omitempty"`
	Priority   *RepairPriority `json:"priority,omitempty"`
	DateFrom   *time.Time      `json:"date_from,omitempty"`
	DateTo     *time.Time      `json:"date_to,omitempty"`
	MinCost    *float64        `json:"min_cost,omitempty"`
	MaxCost    *float64        `json:"max_cost,omitempty"`
	MinRating  *int            `json:"min_rating,omitempty"`
	Search     string          `json:"search,omitempty"` // Search in title, description, work_performed
	Limit      int64           `json:"limit,omitempty"`
	Offset     int64           `json:"offset,omitempty"`
}

// RepairHistoryRepository defines the interface for repair history data operations
type RepairHistoryRepository interface {
	// Basic CRUD operations
	Create(ctx context.Context, history *RepairHistory) (*RepairHistory, error)
	GetByID(ctx context.Context, id int64) (*RepairHistory, error)
	Update(ctx context.Context, history *RepairHistory) (*RepairHistory, error)
	Delete(ctx context.Context, id int64) error

	// List and search operations
	List(ctx context.Context, filter RepairHistoryFilter) ([]*RepairHistory, error)
	Count(ctx context.Context, filter RepairHistoryFilter) (int64, error)

	// Specific queries
	GetByRequestID(ctx context.Context, requestID int64) ([]*RepairHistory, error)
	GetByMachineID(ctx context.Context, machineID int64, limit, offset int64) ([]*RepairHistory, error)
	GetByEngineerID(ctx context.Context, engineerID int64, limit, offset int64) ([]*RepairHistory, error)
	GetByCustomerID(ctx context.Context, customerID int64, limit, offset int64) ([]*RepairHistory, error)

	// Status operations
	UpdateStatus(ctx context.Context, id int64, status RepairStatus) error
	GetByStatus(ctx context.Context, status RepairStatus, limit, offset int64) ([]*RepairHistory, error)

	// Statistics
	GetRepairStats(ctx context.Context, engineerID *int64, customerID *int64) (map[string]interface{}, error)
	GetCostSummary(ctx context.Context, dateFrom, dateTo *time.Time) (map[string]float64, error)
}
