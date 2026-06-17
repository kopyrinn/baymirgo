package entities

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/lib/pq"
)

// EngineerAvailabilitySlot represents a public availability window that an engineer can offer.
type EngineerAvailabilitySlot struct {
	ID           int64          `json:"id" db:"id"`
	EngineerID   int64          `json:"engineer_id" db:"engineer_id"`
	StartDate    time.Time      `json:"start_date" db:"start_date"`
	EndDate      time.Time      `json:"end_date" db:"end_date"`
	ServiceTypes pq.StringArray `json:"service_types" db:"service_types"`
	MachineIDs   pq.Int64Array  `json:"machine_ids" db:"machine_ids"`
	Note         string         `json:"note" db:"note"`
	CreatedAt    time.Time      `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at" db:"updated_at"`

	Machines []*Machine `json:"machines,omitempty" db:"-"`
}

// EngineerAvailabilityFilter controls how engineer availability slots are listed.
type EngineerAvailabilityFilter struct {
	OnlyUpcoming bool  `json:"only_upcoming"`
	Limit        int64 `json:"limit,omitempty"`
	Offset       int64 `json:"offset,omitempty"`
}

// Validate checks business rules for an availability slot.
func (slot *EngineerAvailabilitySlot) Validate() error {
	if slot.EngineerID <= 0 {
		return errors.New("engineer_id is required")
	}

	if slot.StartDate.IsZero() {
		return errors.New("start_date is required")
	}

	if slot.EndDate.IsZero() {
		return errors.New("end_date is required")
	}

	if slot.EndDate.Before(slot.StartDate) {
		return errors.New("end_date must be on or after start_date")
	}

	if len(slot.ServiceTypes) == 0 {
		return errors.New("at least one service type is required")
	}

	if len(slot.MachineIDs) == 0 {
		return errors.New("at least one machine is required")
	}

	normalizedTypes := make([]string, 0, len(slot.ServiceTypes))
	seen := make(map[string]struct{}, len(slot.ServiceTypes))
	for _, serviceType := range slot.ServiceTypes {
		value := strings.TrimSpace(serviceType)
		if value == "" {
			continue
		}

		if len(value) > 100 {
			return errors.New("service type must be at most 100 characters")
		}

		if _, exists := seen[value]; exists {
			continue
		}

		seen[value] = struct{}{}
		normalizedTypes = append(normalizedTypes, value)
	}

	if len(normalizedTypes) == 0 {
		return errors.New("at least one valid service type is required")
	}

	normalizedMachineIDs := make([]int64, 0, len(slot.MachineIDs))
	seenMachineIDs := make(map[int64]struct{}, len(slot.MachineIDs))
	for _, machineID := range slot.MachineIDs {
		if machineID <= 0 {
			continue
		}

		if _, exists := seenMachineIDs[machineID]; exists {
			continue
		}

		seenMachineIDs[machineID] = struct{}{}
		normalizedMachineIDs = append(normalizedMachineIDs, machineID)
	}

	if len(normalizedMachineIDs) == 0 {
		return errors.New("at least one valid machine is required")
	}

	if len(slot.Note) > 2000 {
		return errors.New("note must be at most 2000 characters")
	}

	slot.ServiceTypes = pq.StringArray(normalizedTypes)
	slot.MachineIDs = pq.Int64Array(normalizedMachineIDs)
	slot.Note = strings.TrimSpace(slot.Note)

	return nil
}

// EngineerAvailabilityRepository defines persistence operations for engineer availability slots.
type EngineerAvailabilityRepository interface {
	Create(ctx context.Context, slot *EngineerAvailabilitySlot) (*EngineerAvailabilitySlot, error)
	GetByID(ctx context.Context, id int64) (*EngineerAvailabilitySlot, error)
	ListByEngineer(ctx context.Context, engineerID int64, filter EngineerAvailabilityFilter) ([]*EngineerAvailabilitySlot, error)
	Update(ctx context.Context, slot *EngineerAvailabilitySlot) (*EngineerAvailabilitySlot, error)
	Delete(ctx context.Context, id int64) error
}
