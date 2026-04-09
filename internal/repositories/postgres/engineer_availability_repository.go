package postgres

import (
	"context"
	"database/sql"
	"fmt"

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
			engineer_id, start_date, end_date, service_types, note, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at, updated_at`

	createdSlot := *slot
	err := r.db.QueryRowContext(
		ctx,
		query,
		slot.EngineerID,
		slot.StartDate,
		slot.EndDate,
		pq.Array(slot.ServiceTypes),
		slot.Note,
		slot.CreatedAt,
		slot.UpdatedAt,
	).Scan(&createdSlot.ID, &createdSlot.CreatedAt, &createdSlot.UpdatedAt)
	if err != nil {
		r.logger.Errorf("Failed to create engineer availability slot: %v", err)
		return nil, fmt.Errorf("failed to create engineer availability slot: %w", err)
	}

	return &createdSlot, nil
}

// GetByID retrieves an engineer availability slot by ID.
func (r *EngineerAvailabilityRepository) GetByID(ctx context.Context, id int64) (*entities.EngineerAvailabilitySlot, error) {
	query := `
		SELECT id, engineer_id, start_date, end_date, service_types, note, created_at, updated_at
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

	return &slot, nil
}

// ListByEngineer lists engineer availability slots.
func (r *EngineerAvailabilityRepository) ListByEngineer(ctx context.Context, engineerID int64, filter entities.EngineerAvailabilityFilter) ([]*entities.EngineerAvailabilitySlot, error) {
	query := `
		SELECT id, engineer_id, start_date, end_date, service_types, note, created_at, updated_at
		FROM engineer_availability_slots
		WHERE engineer_id = $1`

	args := []interface{}{engineerID}
	argIndex := 2

	if filter.OnlyUpcoming {
		query += fmt.Sprintf(" AND end_date >= CURRENT_DATE")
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

	return slots, nil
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
