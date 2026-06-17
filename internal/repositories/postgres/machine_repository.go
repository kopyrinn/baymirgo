package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/Olzzhas/baimir-go/internal/entities"
	"github.com/Olzzhas/baimir-go/pkg/logger"
	"github.com/jmoiron/sqlx"
)

// machineDB represents machine data structure for database operations
type machineDB struct {
	ID             int64  `db:"id"`
	OwnerID        int64  `db:"owner_id"`
	Manufacturer   string `db:"manufacturer"`
	Country        string `db:"country"`
	Model          string `db:"model"`
	Year           int    `db:"year"`
	Description    string `db:"description"`
	SerialNumber   string `db:"serial_number"`
	Attachments    string `db:"attachments"` // JSON string
	Archived       bool   `db:"archived"`
	ApprovalStatus string `db:"approval_status"`
	CreatedAt      string `db:"created_at"`
	UpdatedAt      string `db:"updated_at"`
}

// MachineRepository implements entities.MachineRepository for PostgreSQL
type MachineRepository struct {
	db     *sqlx.DB
	logger *logger.Logger
}

// NewMachineRepository creates a new PostgreSQL machine repository
func NewMachineRepository(db *sqlx.DB, logger *logger.Logger) *MachineRepository {
	return &MachineRepository{
		db:     db,
		logger: logger,
	}
}

// convertToEntity converts machineDB to entities.Machine
func (r *MachineRepository) convertToEntity(dbMachine *machineDB) (*entities.Machine, error) {
	var attachments []string
	if dbMachine.Attachments != "" {
		if err := json.Unmarshal([]byte(dbMachine.Attachments), &attachments); err != nil {
			r.logger.Warnf("Failed to unmarshal attachments for machine %d: %v", dbMachine.ID, err)
			attachments = []string{} // Default to empty array
		}
	}

	// Parse timestamps
	createdAt, _ := time.Parse(time.RFC3339, dbMachine.CreatedAt)
	updatedAt, _ := time.Parse(time.RFC3339, dbMachine.UpdatedAt)

	return &entities.Machine{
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
		CreatedAt:      createdAt,
		UpdatedAt:      updatedAt,
	}, nil
}

// Create creates a new machine
func (r *MachineRepository) Create(ctx context.Context, machine *entities.Machine) (*entities.Machine, error) {
	query := `
		INSERT INTO machines (owner_id, manufacturer, country, model, year, description, serial_number, attachments, archived, approval_status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		RETURNING id, created_at, updated_at`

	var createdMachine entities.Machine = *machine

	// Convert attachments to JSON
	attachmentsJSON, err := json.Marshal(machine.Attachments)
	if err != nil {
		r.logger.Errorf("Failed to marshal attachments: %v", err)
		return nil, fmt.Errorf("failed to marshal attachments: %w", err)
	}

	err = r.db.QueryRowContext(ctx, query,
		machine.OwnerID, machine.Manufacturer, machine.Country, machine.Model, machine.Year,
		machine.Description, machine.SerialNumber, string(attachmentsJSON),
		machine.Archived, machine.ApprovalStatus, machine.CreatedAt, machine.UpdatedAt,
	).Scan(&createdMachine.ID, &createdMachine.CreatedAt, &createdMachine.UpdatedAt)

	if err != nil {
		r.logger.Errorf("Failed to create machine: %v", err)
		return nil, fmt.Errorf("failed to create machine: %w", err)
	}

	r.logger.Infof("Machine created successfully: ID=%d, Owner=%d, Model=%s %s",
		createdMachine.ID, createdMachine.OwnerID, createdMachine.Manufacturer, createdMachine.Model)
	return &createdMachine, nil
}

// GetByID retrieves a machine by ID
func (r *MachineRepository) GetByID(ctx context.Context, id int64) (*entities.Machine, error) {
	query := `
		SELECT id, owner_id, manufacturer, country, model, year, description, serial_number, attachments, archived, approval_status, created_at, updated_at
		FROM machines
		WHERE id = $1`

	var dbMachine machineDB
	err := r.db.GetContext(ctx, &dbMachine, query, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		r.logger.Errorf("Failed to get machine by ID %d: %v", id, err)
		return nil, fmt.Errorf("failed to get machine by ID: %w", err)
	}

	return r.convertToEntity(&dbMachine)
}

// GetBySerialNumber retrieves a machine by serial number
func (r *MachineRepository) GetBySerialNumber(ctx context.Context, serialNumber string) (*entities.Machine, error) {
	query := `
		SELECT id, owner_id, manufacturer, country, model, year, description, serial_number, attachments, archived, approval_status, created_at, updated_at
		FROM machines
		WHERE serial_number = $1`

	var dbMachine machineDB
	err := r.db.GetContext(ctx, &dbMachine, query, serialNumber)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		r.logger.Errorf("Failed to get machine by serial number %s: %v", serialNumber, err)
		return nil, fmt.Errorf("failed to get machine by serial number: %w", err)
	}

	return r.convertToEntity(&dbMachine)
}

// Update updates an existing machine
func (r *MachineRepository) Update(ctx context.Context, machine *entities.Machine) (*entities.Machine, error) {
	query := `
		UPDATE machines
		SET owner_id = $2, manufacturer = $3, country = $4, model = $5, year = $6, description = $7,
		    serial_number = $8, attachments = $9, archived = $10, approval_status = $11, updated_at = $12
		WHERE id = $1
		RETURNING created_at, updated_at`

	// Convert attachments to JSON
	attachmentsJSON, err := json.Marshal(machine.Attachments)
	if err != nil {
		r.logger.Errorf("Failed to marshal attachments: %v", err)
		return nil, fmt.Errorf("failed to marshal attachments: %w", err)
	}

	err = r.db.QueryRowContext(ctx, query,
		machine.ID, machine.OwnerID, machine.Manufacturer, machine.Country, machine.Model, machine.Year,
		machine.Description, machine.SerialNumber, string(attachmentsJSON),
		machine.Archived, machine.ApprovalStatus, machine.UpdatedAt,
	).Scan(&machine.CreatedAt, &machine.UpdatedAt)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("machine with ID %d not found", machine.ID)
		}
		r.logger.Errorf("Failed to update machine %d: %v", machine.ID, err)
		return nil, fmt.Errorf("failed to update machine: %w", err)
	}

	r.logger.Infof("Machine updated successfully: ID=%d", machine.ID)
	return machine, nil
}

// Delete deletes a machine by ID (hard delete)
func (r *MachineRepository) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM machines WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		r.logger.Errorf("Failed to delete machine %d: %v", id, err)
		return fmt.Errorf("failed to delete machine: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("machine with ID %d not found", id)
	}

	r.logger.Infof("Machine deleted successfully: ID=%d", id)
	return nil
}

// Archive marks a machine as archived (soft delete)
func (r *MachineRepository) Archive(ctx context.Context, id int64) error {
	query := `UPDATE machines SET archived = true, updated_at = NOW() WHERE id = $1 AND archived = false`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		r.logger.Errorf("Failed to archive machine %d: %v", id, err)
		return fmt.Errorf("failed to archive machine: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("machine with ID %d not found or already archived", id)
	}

	r.logger.Infof("Machine archived successfully: ID=%d", id)
	return nil
}

// Restore restores a machine from archived state
func (r *MachineRepository) Restore(ctx context.Context, id int64) error {
	query := `UPDATE machines SET archived = false, updated_at = NOW() WHERE id = $1 AND archived = true`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		r.logger.Errorf("Failed to restore machine %d: %v", id, err)
		return fmt.Errorf("failed to restore machine: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("machine with ID %d not found or not archived", id)
	}

	r.logger.Infof("Machine restored successfully: ID=%d", id)
	return nil
}

// Approve marks a pending machine as approved.
func (r *MachineRepository) Approve(ctx context.Context, id int64) error {
	query := `UPDATE machines SET approval_status = 'approved', updated_at = NOW() WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		r.logger.Errorf("Failed to approve machine %d: %v", id, err)
		return fmt.Errorf("failed to approve machine: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("machine with ID %d not found", id)
	}

	r.logger.Infof("Machine approved successfully: ID=%d", id)
	return nil
}

// List retrieves machines with pagination and filtering
func (r *MachineRepository) List(ctx context.Context, filter entities.MachineFilter) ([]*entities.Machine, error) {
	query := `
		SELECT id, owner_id, manufacturer, country, model, year, description, serial_number, attachments, archived, approval_status, created_at, updated_at
		FROM machines
		WHERE 1=1`

	args := []interface{}{}
	argIndex := 1

	// Add filters
	if filter.OwnerID != nil {
		query += fmt.Sprintf(" AND owner_id = $%d", argIndex)
		args = append(args, *filter.OwnerID)
		argIndex++
	}
	if filter.Manufacturer != "" {
		query += fmt.Sprintf(" AND manufacturer ILIKE $%d", argIndex)
		args = append(args, "%"+filter.Manufacturer+"%")
		argIndex++
	}

	if filter.Country != "" {
		query += fmt.Sprintf(" AND country ILIKE $%d", argIndex)
		args = append(args, "%"+filter.Country+"%")
		argIndex++
	}

	if filter.Model != "" {
		query += fmt.Sprintf(" AND model ILIKE $%d", argIndex)
		args = append(args, "%"+filter.Model+"%")
		argIndex++
	}

	if filter.Year > 0 {
		query += fmt.Sprintf(" AND year = $%d", argIndex)
		args = append(args, filter.Year)
		argIndex++
	}

	if filter.YearFrom > 0 {
		query += fmt.Sprintf(" AND year >= $%d", argIndex)
		args = append(args, filter.YearFrom)
		argIndex++
	}

	if filter.YearTo > 0 {
		query += fmt.Sprintf(" AND year <= $%d", argIndex)
		args = append(args, filter.YearTo)
		argIndex++
	}

	if filter.Search != "" {
		query += fmt.Sprintf(" AND (manufacturer ILIKE $%d OR model ILIKE $%d OR description ILIKE $%d OR serial_number ILIKE $%d)",
			argIndex, argIndex, argIndex, argIndex)
		searchTerm := "%" + filter.Search + "%"
		args = append(args, searchTerm)
		argIndex++
	}

	if filter.Archived != nil {
		query += fmt.Sprintf(" AND archived = $%d", argIndex)
		args = append(args, *filter.Archived)
		argIndex++
	}

	if filter.ApprovalStatus != "" {
		query += fmt.Sprintf(" AND approval_status = $%d", argIndex)
		args = append(args, filter.ApprovalStatus)
		argIndex++
	}

	// Add ordering
	query += " ORDER BY created_at DESC"

	// Add pagination
	if filter.Limit > 0 {
		query += fmt.Sprintf(" LIMIT $%d", argIndex)
		args = append(args, filter.Limit)
		argIndex++
	}

	if filter.Offset > 0 {
		query += fmt.Sprintf(" OFFSET $%d", argIndex)
		args = append(args, filter.Offset)
		argIndex++
	}

	var dbMachines []*machineDB
	err := r.db.SelectContext(ctx, &dbMachines, query, args...)
	if err != nil {
		r.logger.Errorf("Failed to list machines: %v", err)
		return nil, fmt.Errorf("failed to list machines: %w", err)
	}

	// Convert to entities
	machines := make([]*entities.Machine, len(dbMachines))
	for i, dbMachine := range dbMachines {
		machine, err := r.convertToEntity(dbMachine)
		if err != nil {
			r.logger.Errorf("Failed to convert machine %d: %v", dbMachine.ID, err)
			continue
		}
		machines[i] = machine
	}

	return machines, nil
}

// Count returns total number of machines matching the filter
func (r *MachineRepository) Count(ctx context.Context, filter entities.MachineFilter) (int64, error) {
	query := `SELECT COUNT(*) FROM machines WHERE 1=1`

	args := []interface{}{}
	argIndex := 1

	// Add filters (same as in List method)
	if filter.OwnerID != nil {
		query += fmt.Sprintf(" AND owner_id = $%d", argIndex)
		args = append(args, *filter.OwnerID)
		argIndex++
	}

	if filter.Manufacturer != "" {
		query += fmt.Sprintf(" AND manufacturer ILIKE $%d", argIndex)
		args = append(args, "%"+filter.Manufacturer+"%")
		argIndex++
	}

	if filter.Country != "" {
		query += fmt.Sprintf(" AND country ILIKE $%d", argIndex)
		args = append(args, "%"+filter.Country+"%")
		argIndex++
	}

	if filter.Model != "" {
		query += fmt.Sprintf(" AND model ILIKE $%d", argIndex)
		args = append(args, "%"+filter.Model+"%")
		argIndex++
	}

	if filter.Year > 0 {
		query += fmt.Sprintf(" AND year = $%d", argIndex)
		args = append(args, filter.Year)
		argIndex++
	}

	if filter.YearFrom > 0 {
		query += fmt.Sprintf(" AND year >= $%d", argIndex)
		args = append(args, filter.YearFrom)
		argIndex++
	}

	if filter.YearTo > 0 {
		query += fmt.Sprintf(" AND year <= $%d", argIndex)
		args = append(args, filter.YearTo)
		argIndex++
	}

	if filter.Search != "" {
		query += fmt.Sprintf(" AND (manufacturer ILIKE $%d OR model ILIKE $%d OR description ILIKE $%d OR serial_number ILIKE $%d)",
			argIndex, argIndex, argIndex, argIndex)
		searchTerm := "%" + filter.Search + "%"
		args = append(args, searchTerm)
		argIndex++
	}

	if filter.Archived != nil {
		query += fmt.Sprintf(" AND archived = $%d", argIndex)
		args = append(args, *filter.Archived)
		argIndex++
	}

	if filter.ApprovalStatus != "" {
		query += fmt.Sprintf(" AND approval_status = $%d", argIndex)
		args = append(args, filter.ApprovalStatus)
		argIndex++
	}

	var count int64
	err := r.db.GetContext(ctx, &count, query, args...)
	if err != nil {
		r.logger.Errorf("Failed to count machines: %v", err)
		return 0, fmt.Errorf("failed to count machines: %w", err)
	}

	return count, nil
}

// Search performs full-text search on machines
func (r *MachineRepository) Search(ctx context.Context, query string, limit, offset int64) ([]*entities.Machine, error) {
	searchQuery := `
		SELECT id, owner_id, manufacturer, country, model, year, description, serial_number, attachments, archived, approval_status, created_at, updated_at
		FROM machines
		WHERE (
			manufacturer ILIKE $1 OR
			model ILIKE $1 OR
			description ILIKE $1 OR
			serial_number ILIKE $1 OR
			country ILIKE $1
		)
		AND archived = false AND approval_status = 'approved'
		ORDER BY
			CASE
				WHEN manufacturer ILIKE $1 THEN 1
				WHEN model ILIKE $1 THEN 2
				WHEN serial_number ILIKE $1 THEN 3
				ELSE 4
			END,
			created_at DESC
		LIMIT $2 OFFSET $3`

	searchTerm := "%" + strings.TrimSpace(query) + "%"

	var dbMachines []*machineDB
	err := r.db.SelectContext(ctx, &dbMachines, searchQuery, searchTerm, limit, offset)
	if err != nil {
		r.logger.Errorf("Failed to search machines with query '%s': %v", query, err)
		return nil, fmt.Errorf("failed to search machines: %w", err)
	}

	// Convert to entities
	machines := make([]*entities.Machine, len(dbMachines))
	for i, dbMachine := range dbMachines {
		machine, err := r.convertToEntity(dbMachine)
		if err != nil {
			r.logger.Errorf("Failed to convert machine %d: %v", dbMachine.ID, err)
			continue
		}
		machines[i] = machine
	}

	r.logger.Infof("Search completed: query='%s', found=%d results", query, len(machines))
	return machines, nil
}

// GetByOwnerID retrieves machines by owner ID with pagination
func (r *MachineRepository) GetByOwnerID(ctx context.Context, ownerID int64, limit, offset int64) ([]*entities.Machine, error) {
	query := `
		SELECT id, owner_id, manufacturer, country, model, year, description, serial_number, attachments, archived, approval_status, created_at, updated_at
		FROM machines
		WHERE owner_id = $1 AND archived = false
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3`

	var dbMachines []*machineDB
	err := r.db.SelectContext(ctx, &dbMachines, query, ownerID, limit, offset)
	if err != nil {
		r.logger.Errorf("Failed to get machines by owner ID %d: %v", ownerID, err)
		return nil, fmt.Errorf("failed to get machines by owner ID: %w", err)
	}

	// Convert to entities
	machines := make([]*entities.Machine, len(dbMachines))
	for i, dbMachine := range dbMachines {
		machine, err := r.convertToEntity(dbMachine)
		if err != nil {
			r.logger.Errorf("Failed to convert machine %d: %v", dbMachine.ID, err)
			continue
		}
		machines[i] = machine
	}

	r.logger.Infof("Retrieved %d machines for owner %d", len(machines), ownerID)
	return machines, nil
}

// CountByOwnerID returns total number of machines for a specific owner
func (r *MachineRepository) CountByOwnerID(ctx context.Context, ownerID int64) (int64, error) {
	query := `SELECT COUNT(*) FROM machines WHERE owner_id = $1 AND archived = false`

	var count int64
	err := r.db.GetContext(ctx, &count, query, ownerID)
	if err != nil {
		r.logger.Errorf("Failed to count machines by owner ID %d: %v", ownerID, err)
		return 0, fmt.Errorf("failed to count machines by owner ID: %w", err)
	}

	return count, nil
}
