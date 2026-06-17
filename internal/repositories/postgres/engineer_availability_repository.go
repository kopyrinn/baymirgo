package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/Olzzhas/baimir-go/internal/entities"
	"github.com/Olzzhas/baimir-go/pkg/logger"
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
)

// EngineerAvailabilityRepository implements entities.EngineerAvailabilityRepository for PostgreSQL.
type EngineerAvailabilityRepository struct {
	db     *sqlx.DB
	logger *logger.Logger
}

type availabilityMachineDB struct {
	ID             int64     `db:"id"`
	OwnerID        int64     `db:"owner_id"`
	Manufacturer   string    `db:"manufacturer"`
	Country        string    `db:"country"`
	Model          string    `db:"model"`
	Year           int       `db:"year"`
	Description    string    `db:"description"`
	SerialNumber   string    `db:"serial_number"`
	Attachments    string    `db:"attachments"`
	Archived       bool      `db:"archived"`
	ApprovalStatus string    `db:"approval_status"`
	CreatedAt      time.Time `db:"created_at"`
	UpdatedAt      time.Time `db:"updated_at"`
}

// NewEngineerAvailabilityRepository creates a new PostgreSQL engineer availability repository.
func NewEngineerAvailabilityRepository(db *sqlx.DB, logger *logger.Logger) *EngineerAvailabilityRepository {
	return &EngineerAvailabilityRepository{
		db:     db,
		logger: logger,
	}
}

// Create stores a new engineer availability slot.
func (r *EngineerAvailabilityRepository) Create(ctx context.Context, slot *entities.EngineerAvailabilitySlot) (*entities.EngineerAvailabilitySlot, error) {
	query := `
		INSERT INTO engineer_availability_slots (
			engineer_id, start_date, end_date, service_types, machine_ids, note, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at, updated_at`

	createdSlot := *slot
	err := r.db.QueryRowContext(
		ctx,
		query,
		slot.EngineerID,
		slot.StartDate,
		slot.EndDate,
		pq.Array(slot.ServiceTypes),
		pq.Array(slot.MachineIDs),
		slot.Note,
		slot.CreatedAt,
		slot.UpdatedAt,
	).Scan(&createdSlot.ID, &createdSlot.CreatedAt, &createdSlot.UpdatedAt)
	if err != nil {
		r.logger.Errorf("Failed to create engineer availability slot: %v", err)
		return nil, fmt.Errorf("failed to create engineer availability slot: %w", err)
	}

	if err := r.attachMachines(ctx, &createdSlot); err != nil {
		return nil, err
	}

	return &createdSlot, nil
}

// GetByID retrieves an engineer availability slot by ID.
func (r *EngineerAvailabilityRepository) GetByID(ctx context.Context, id int64) (*entities.EngineerAvailabilitySlot, error) {
	query := `
		SELECT id, engineer_id, start_date, end_date, service_types, machine_ids, note, created_at, updated_at
		FROM engineer_availability_slots
		WHERE id = $1`

	var slot entities.EngineerAvailabilitySlot
	err := r.db.GetContext(ctx, &slot, query, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}

		r.logger.Errorf("Failed to get engineer availability slot %d: %v", id, err)
		return nil, fmt.Errorf("failed to get engineer availability slot: %w", err)
	}

	if err := r.attachMachines(ctx, &slot); err != nil {
		return nil, err
	}

	return &slot, nil
}

// ListByEngineer lists engineer availability slots.
func (r *EngineerAvailabilityRepository) ListByEngineer(ctx context.Context, engineerID int64, filter entities.EngineerAvailabilityFilter) ([]*entities.EngineerAvailabilitySlot, error) {
	query := `
		SELECT id, engineer_id, start_date, end_date, service_types, machine_ids, note, created_at, updated_at
		FROM engineer_availability_slots
		WHERE engineer_id = $1`

	args := []interface{}{engineerID}
	argIndex := 2

	if filter.OnlyUpcoming {
		query += " AND end_date >= CURRENT_DATE"
	}

	query += " ORDER BY start_date ASC, end_date ASC, created_at DESC"

	if filter.Limit > 0 {
		query += fmt.Sprintf(" LIMIT $%d", argIndex)
		args = append(args, filter.Limit)
		argIndex++
	}

	if filter.Offset > 0 {
		query += fmt.Sprintf(" OFFSET $%d", argIndex)
		args = append(args, filter.Offset)
	}

	var slots []*entities.EngineerAvailabilitySlot
	if err := r.db.SelectContext(ctx, &slots, query, args...); err != nil {
		r.logger.Errorf("Failed to list engineer availability slots for engineer %d: %v", engineerID, err)
		return nil, fmt.Errorf("failed to list engineer availability slots: %w", err)
	}

	if err := r.attachMachinesToSlots(ctx, slots); err != nil {
		return nil, err
	}

	return slots, nil
}

// Update updates an existing engineer availability slot.
func (r *EngineerAvailabilityRepository) Update(ctx context.Context, slot *entities.EngineerAvailabilitySlot) (*entities.EngineerAvailabilitySlot, error) {
	query := `
		UPDATE engineer_availability_slots
		SET start_date = $2,
		    end_date = $3,
		    service_types = $4,
		    machine_ids = $5,
		    note = $6,
		    updated_at = $7
		WHERE id = $1
		RETURNING engineer_id, created_at, updated_at`

	updatedSlot := *slot
	err := r.db.QueryRowContext(
		ctx,
		query,
		slot.ID,
		slot.StartDate,
		slot.EndDate,
		pq.Array(slot.ServiceTypes),
		pq.Array(slot.MachineIDs),
		slot.Note,
		slot.UpdatedAt,
	).Scan(&updatedSlot.EngineerID, &updatedSlot.CreatedAt, &updatedSlot.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("engineer availability slot with ID %d not found", slot.ID)
		}

		r.logger.Errorf("Failed to update engineer availability slot %d: %v", slot.ID, err)
		return nil, fmt.Errorf("failed to update engineer availability slot: %w", err)
	}

	if err := r.attachMachines(ctx, &updatedSlot); err != nil {
		return nil, err
	}

	return &updatedSlot, nil
}

// Delete removes an engineer availability slot by ID.
func (r *EngineerAvailabilityRepository) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM engineer_availability_slots WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		r.logger.Errorf("Failed to delete engineer availability slot %d: %v", id, err)
		return fmt.Errorf("failed to delete engineer availability slot: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get deleted rows count: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("engineer availability slot with ID %d not found", id)
	}

	return nil
}

func (r *EngineerAvailabilityRepository) attachMachinesToSlots(ctx context.Context, slots []*entities.EngineerAvailabilitySlot) error {
	for _, slot := range slots {
		if err := r.attachMachines(ctx, slot); err != nil {
			return err
		}
	}

	return nil
}

func (r *EngineerAvailabilityRepository) attachMachines(ctx context.Context, slot *entities.EngineerAvailabilitySlot) error {
	if slot == nil || len(slot.MachineIDs) == 0 {
		return nil
	}

	query := `
		SELECT id, owner_id, manufacturer, country, model, year, description, serial_number,
		       attachments::text AS attachments, archived, approval_status, created_at, updated_at
		FROM machines
		WHERE id = ANY($1)
		  AND archived = false
		  AND approval_status = 'approved'
		ORDER BY array_position($1::bigint[], id)`

	var dbMachines []*availabilityMachineDB
	if err := r.db.SelectContext(ctx, &dbMachines, query, pq.Array(slot.MachineIDs)); err != nil {
		r.logger.Errorf("Failed to load machines for availability slot %d: %v", slot.ID, err)
		return fmt.Errorf("failed to load availability slot machines: %w", err)
	}

	slot.Machines = make([]*entities.Machine, 0, len(dbMachines))
	for _, dbMachine := range dbMachines {
		attachments := []string{}
		if dbMachine.Attachments != "" {
			if err := json.Unmarshal([]byte(dbMachine.Attachments), &attachments); err != nil {
				r.logger.Warnf("Failed to unmarshal attachments for availability machine %d: %v", dbMachine.ID, err)
			}
		}

		slot.Machines = append(slot.Machines, &entities.Machine{
			ID:             dbMachine.ID,
			OwnerID:        dbMachine.OwnerID,
			Manufacturer:   dbMachine.Manufacturer,
			Country:        dbMachine.Country,
			Model:          dbMachine.Model,
			Year:           dbMachine.Year,
			Description:    dbMachine.Description,
			SerialNumber:   dbMachine.SerialNumber,
			Attachments:    attachments,
			Archived:       dbMachine.Archived,
			ApprovalStatus: dbMachine.ApprovalStatus,
			CreatedAt:      dbMachine.CreatedAt,
			UpdatedAt:      dbMachine.UpdatedAt,
		})
	}

	return nil
}
