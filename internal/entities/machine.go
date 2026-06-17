package entities

import (
	"context"
	"errors"
	"strings"
	"time"
)

// Machine represents a machine/equipment in the system
type Machine struct {
	ID             int64     `json:"id" db:"id"`
	OwnerID        int64     `json:"owner_id" db:"owner_id"`
	Manufacturer   string    `json:"manufacturer" db:"manufacturer"`
	Country        string    `json:"country" db:"country"`
	Model          string    `json:"model" db:"model"`
	Year           int       `json:"year" db:"year"`
	Description    string    `json:"description" db:"description"`
	SerialNumber   string    `json:"serial_number" db:"serial_number"`
	Attachments    []string  `json:"attachments" db:"attachments"` // JSON array of file URLs
	Archived       bool      `json:"archived" db:"archived"`
	ApprovalStatus string    `json:"approval_status" db:"approval_status"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time `json:"updated_at" db:"updated_at"`

	// Related entities (populated by joins)
	Owner *User `json:"owner,omitempty" db:"-"`
}

// IsArchived checks if machine is archived
func (m *Machine) IsArchived() bool {
	return m.Archived
}

// Archive marks machine as archived
func (m *Machine) Archive() {
	m.Archived = true
	m.UpdatedAt = time.Now()
}

// Restore restores machine from archived state
func (m *Machine) Restore() {
	m.Archived = false
	m.UpdatedAt = time.Now()
}

// Validate validates machine data
func (m *Machine) Validate() error {
	if m.OwnerID <= 0 {
		return errors.New("owner ID is required")
	}

	if strings.TrimSpace(m.Manufacturer) == "" {
		return errors.New("manufacturer is required")
	}
	if len(m.Manufacturer) < 2 || len(m.Manufacturer) > 100 {
		return errors.New("manufacturer must be between 2 and 100 characters")
	}

	if strings.TrimSpace(m.Country) == "" {
		return errors.New("country is required")
	}
	if len(m.Country) < 2 || len(m.Country) > 100 {
		return errors.New("country must be between 2 and 100 characters")
	}

	if strings.TrimSpace(m.Model) == "" {
		return errors.New("model is required")
	}
	if len(m.Model) < 1 || len(m.Model) > 100 {
		return errors.New("model must be between 1 and 100 characters")
	}

	if m.Year < 1900 || m.Year > time.Now().Year()+1 {
		return errors.New("year must be between 1900 and next year")
	}

	if len(m.Description) > 1000 {
		return errors.New("description must be at most 1000 characters")
	}

	if strings.TrimSpace(m.SerialNumber) == "" {
		return errors.New("serial number is required")
	}
	if len(m.SerialNumber) < 1 || len(m.SerialNumber) > 100 {
		return errors.New("serial number must be between 1 and 100 characters")
	}

	if m.ApprovalStatus != "" && m.ApprovalStatus != "pending" && m.ApprovalStatus != "approved" {
		return errors.New("approval status must be pending or approved")
	}

	return nil
}

// MachineFilter represents filtering options for machine queries
type MachineFilter struct {
	OwnerID        *int64 `json:"owner_id,omitempty"`
	Manufacturer   string `json:"manufacturer,omitempty"`
	Country        string `json:"country,omitempty"`
	Model          string `json:"model,omitempty"`
	Year           int    `json:"year,omitempty"`
	YearFrom       int    `json:"year_from,omitempty"`
	YearTo         int    `json:"year_to,omitempty"`
	Search         string `json:"search,omitempty"`   // Full-text search
	Archived       *bool  `json:"archived,omitempty"` // nil = all, true = archived only, false = active only
	ApprovalStatus string `json:"approval_status,omitempty"`
	Limit          int64  `json:"limit,omitempty"`
	Offset         int64  `json:"offset,omitempty"`
}

// MachineRepository defines the interface for machine data operations
type MachineRepository interface {
	Create(ctx context.Context, machine *Machine) (*Machine, error)
	GetByID(ctx context.Context, id int64) (*Machine, error)
	GetBySerialNumber(ctx context.Context, serialNumber string) (*Machine, error)
	Update(ctx context.Context, machine *Machine) (*Machine, error)
	Delete(ctx context.Context, id int64) error
	Archive(ctx context.Context, id int64) error
	Restore(ctx context.Context, id int64) error
	Approve(ctx context.Context, id int64) error
	List(ctx context.Context, filter MachineFilter) ([]*Machine, error)
	Count(ctx context.Context, filter MachineFilter) (int64, error)
	Search(ctx context.Context, query string, limit, offset int64) ([]*Machine, error)

	// Owner-specific operations
	GetByOwnerID(ctx context.Context, ownerID int64, limit, offset int64) ([]*Machine, error)
	CountByOwnerID(ctx context.Context, ownerID int64) (int64, error)
}
