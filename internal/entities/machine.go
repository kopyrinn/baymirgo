package entities

import (
	"time"
)

// Machine represents a machine/equipment in the system
type Machine struct {
	ID           int64     `json:"id" db:"id"`
	Manufacturer string    `json:"manufacturer" db:"manufacturer"`
	Country      string    `json:"country" db:"country"`
	Model        string    `json:"model" db:"model"`
	Year         int       `json:"year" db:"year"`
	Description  string    `json:"description" db:"description"`
	SerialNumber string    `json:"serial_number" db:"serial_number"`
	Attachments  []string  `json:"attachments" db:"attachments"` // JSON array of file URLs
	Archived     bool      `json:"archived" db:"archived"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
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
