package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/Olzzhas/baimir-go/internal/entities"
	"github.com/Olzzhas/baimir-go/pkg/logger"
)

// repairHistoryDB represents repair history data structure for database operations
type repairHistoryDB struct {
	ID                int64   `db:"id"`
	RequestID         int64   `db:"request_id"`
	MachineID         int64   `db:"machine_id"`
	EngineerID        int64   `db:"engineer_id"`
	CustomerID        int64   `db:"customer_id"`
	OfferID           *int64  `db:"offer_id"`
	Title             string  `db:"title"`
	Description       string  `db:"description"`
	Status            string  `db:"status"`
	Priority          string  `db:"priority"`
	StartDate         string  `db:"start_date"`
	EndDate           *string `db:"end_date"`
	EstimatedDuration int     `db:"estimated_duration"`
	ActualDuration    *int    `db:"actual_duration"`
	Cost              float64 `db:"cost"`
	PartsUsed         string  `db:"parts_used"` // JSON string
	WorkPerformed     string  `db:"work_performed"`
	Issues            string  `db:"issues"`
	Resolution        string  `db:"resolution"`
	QualityRating     *int    `db:"quality_rating"`
	CustomerFeedback  string  `db:"customer_feedback"`
	Attachments       string  `db:"attachments"` // JSON string
	CreatedAt         string  `db:"created_at"`
	UpdatedAt         string  `db:"updated_at"`
}

// RepairHistoryRepository implements entities.RepairHistoryRepository for PostgreSQL
type RepairHistoryRepository struct {
	db     *sqlx.DB
	logger *logger.Logger
}

// NewRepairHistoryRepository creates a new PostgreSQL repair history repository
func NewRepairHistoryRepository(db *sqlx.DB, logger *logger.Logger) *RepairHistoryRepository {
	return &RepairHistoryRepository{
		db:     db,
		logger: logger,
	}
}

// convertToEntity converts repairHistoryDB to entities.RepairHistory
func (r *RepairHistoryRepository) convertToEntity(dbHistory *repairHistoryDB) (*entities.RepairHistory, error) {
	var partsUsed []string
	if dbHistory.PartsUsed != "" {
		if err := json.Unmarshal([]byte(dbHistory.PartsUsed), &partsUsed); err != nil {
			r.logger.Warnf("Failed to unmarshal parts_used for repair history %d: %v", dbHistory.ID, err)
			partsUsed = []string{} // Default to empty array
		}
	}

	var attachments []string
	if dbHistory.Attachments != "" {
		if err := json.Unmarshal([]byte(dbHistory.Attachments), &attachments); err != nil {
			r.logger.Warnf("Failed to unmarshal attachments for repair history %d: %v", dbHistory.ID, err)
			attachments = []string{} // Default to empty array
		}
	}

	// Parse timestamps
	startDate, _ := time.Parse(time.RFC3339, dbHistory.StartDate)
	createdAt, _ := time.Parse(time.RFC3339, dbHistory.CreatedAt)
	updatedAt, _ := time.Parse(time.RFC3339, dbHistory.UpdatedAt)

	// Parse end_date if present
	var endDate *time.Time
	if dbHistory.EndDate != nil && *dbHistory.EndDate != "" {
		if parsed, err := time.Parse(time.RFC3339, *dbHistory.EndDate); err == nil {
			endDate = &parsed
		}
	}

	return &entities.RepairHistory{
		ID:                dbHistory.ID,
		RequestID:         dbHistory.RequestID,
		MachineID:         dbHistory.MachineID,
		EngineerID:        dbHistory.EngineerID,
		CustomerID:        dbHistory.CustomerID,
		OfferID:           dbHistory.OfferID,
		Title:             dbHistory.Title,
		Description:       dbHistory.Description,
		Status:            entities.RepairStatus(dbHistory.Status),
		Priority:          entities.RepairPriority(dbHistory.Priority),
		StartDate:         startDate,
		EndDate:           endDate,
		EstimatedDuration: dbHistory.EstimatedDuration,
		ActualDuration:    dbHistory.ActualDuration,
		Cost:              dbHistory.Cost,
		PartsUsed:         partsUsed,
		WorkPerformed:     dbHistory.WorkPerformed,
		Issues:            dbHistory.Issues,
		Resolution:        dbHistory.Resolution,
		QualityRating:     dbHistory.QualityRating,
		CustomerFeedback:  dbHistory.CustomerFeedback,
		Attachments:       attachments,
		CreatedAt:         createdAt,
		UpdatedAt:         updatedAt,
	}, nil
}

// Create creates a new repair history record
func (r *RepairHistoryRepository) Create(ctx context.Context, history *entities.RepairHistory) (*entities.RepairHistory, error) {
	query := `
		INSERT INTO repair_history (
			request_id, machine_id, engineer_id, customer_id, offer_id, title, description,
			status, priority, start_date, end_date, estimated_duration, actual_duration,
			cost, parts_used, work_performed, issues, resolution, quality_rating,
			customer_feedback, attachments, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22, $23)
		RETURNING id, created_at, updated_at`

	var createdHistory entities.RepairHistory = *history
	
	// Convert arrays to JSON
	partsUsedJSON, err := json.Marshal(history.PartsUsed)
	if err != nil {
		r.logger.Errorf("Failed to marshal parts_used: %v", err)
		return nil, fmt.Errorf("failed to marshal parts_used: %w", err)
	}
	
	attachmentsJSON, err := json.Marshal(history.Attachments)
	if err != nil {
		r.logger.Errorf("Failed to marshal attachments: %v", err)
		return nil, fmt.Errorf("failed to marshal attachments: %w", err)
	}

	// Convert end_date to string if present
	var endDateStr *string
	if history.EndDate != nil {
		str := history.EndDate.Format(time.RFC3339)
		endDateStr = &str
	}

	err = r.db.QueryRowContext(ctx, query,
		history.RequestID, history.MachineID, history.EngineerID, history.CustomerID,
		history.OfferID, history.Title, history.Description, history.Status, history.Priority,
		history.StartDate.Format(time.RFC3339), endDateStr, history.EstimatedDuration,
		history.ActualDuration, history.Cost, string(partsUsedJSON), history.WorkPerformed,
		history.Issues, history.Resolution, history.QualityRating, history.CustomerFeedback,
		string(attachmentsJSON), history.CreatedAt.Format(time.RFC3339), history.UpdatedAt.Format(time.RFC3339),
	).Scan(&createdHistory.ID, &createdHistory.CreatedAt, &createdHistory.UpdatedAt)

	if err != nil {
		r.logger.Errorf("Failed to create repair history: %v", err)
		return nil, fmt.Errorf("failed to create repair history: %w", err)
	}

	r.logger.Infof("Repair history created successfully: ID=%d, RequestID=%d, EngineerID=%d", 
		createdHistory.ID, createdHistory.RequestID, createdHistory.EngineerID)
	return &createdHistory, nil
}

// GetByID retrieves a repair history record by ID
func (r *RepairHistoryRepository) GetByID(ctx context.Context, id int64) (*entities.RepairHistory, error) {
	query := `
		SELECT id, request_id, machine_id, engineer_id, customer_id, offer_id, title, description,
		       status, priority, start_date, end_date, estimated_duration, actual_duration,
		       cost, parts_used, work_performed, issues, resolution, quality_rating,
		       customer_feedback, attachments, created_at, updated_at
		FROM repair_history 
		WHERE id = $1`

	var dbHistory repairHistoryDB
	err := r.db.GetContext(ctx, &dbHistory, query, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		r.logger.Errorf("Failed to get repair history by ID %d: %v", id, err)
		return nil, fmt.Errorf("failed to get repair history by ID: %w", err)
	}

	return r.convertToEntity(&dbHistory)
}

// Update updates an existing repair history record
func (r *RepairHistoryRepository) Update(ctx context.Context, history *entities.RepairHistory) (*entities.RepairHistory, error) {
	query := `
		UPDATE repair_history 
		SET request_id = $2, machine_id = $3, engineer_id = $4, customer_id = $5, offer_id = $6,
		    title = $7, description = $8, status = $9, priority = $10, start_date = $11,
		    end_date = $12, estimated_duration = $13, actual_duration = $14, cost = $15,
		    parts_used = $16, work_performed = $17, issues = $18, resolution = $19,
		    quality_rating = $20, customer_feedback = $21, attachments = $22, updated_at = $23
		WHERE id = $1
		RETURNING created_at, updated_at`

	// Convert arrays to JSON
	partsUsedJSON, err := json.Marshal(history.PartsUsed)
	if err != nil {
		r.logger.Errorf("Failed to marshal parts_used: %v", err)
		return nil, fmt.Errorf("failed to marshal parts_used: %w", err)
	}
	
	attachmentsJSON, err := json.Marshal(history.Attachments)
	if err != nil {
		r.logger.Errorf("Failed to marshal attachments: %v", err)
		return nil, fmt.Errorf("failed to marshal attachments: %w", err)
	}

	// Convert end_date to string if present
	var endDateStr *string
	if history.EndDate != nil {
		str := history.EndDate.Format(time.RFC3339)
		endDateStr = &str
	}

	err = r.db.QueryRowContext(ctx, query,
		history.ID, history.RequestID, history.MachineID, history.EngineerID,
		history.CustomerID, history.OfferID, history.Title, history.Description,
		history.Status, history.Priority, history.StartDate.Format(time.RFC3339),
		endDateStr, history.EstimatedDuration, history.ActualDuration, history.Cost,
		string(partsUsedJSON), history.WorkPerformed, history.Issues, history.Resolution,
		history.QualityRating, history.CustomerFeedback, string(attachmentsJSON),
		history.UpdatedAt.Format(time.RFC3339),
	).Scan(&history.CreatedAt, &history.UpdatedAt)

	if err != nil {
		r.logger.Errorf("Failed to update repair history %d: %v", history.ID, err)
		return nil, fmt.Errorf("failed to update repair history: %w", err)
	}

	r.logger.Infof("Repair history updated successfully: ID=%d", history.ID)
	return history, nil
}

// Delete deletes a repair history record by ID
func (r *RepairHistoryRepository) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM repair_history WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		r.logger.Errorf("Failed to delete repair history %d: %v", id, err)
		return fmt.Errorf("failed to delete repair history: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("repair history with ID %d not found", id)
	}

	r.logger.Infof("Repair history deleted successfully: ID=%d", id)
	return nil
}

// List retrieves repair history records with filtering and pagination
func (r *RepairHistoryRepository) List(ctx context.Context, filter entities.RepairHistoryFilter) ([]*entities.RepairHistory, error) {
	query := `
		SELECT id, request_id, machine_id, engineer_id, customer_id, offer_id, title, description,
		       status, priority, start_date, end_date, estimated_duration, actual_duration,
		       cost, parts_used, work_performed, issues, resolution, quality_rating,
		       customer_feedback, attachments, created_at, updated_at
		FROM repair_history
		WHERE 1=1`

	args := []interface{}{}
	argIndex := 1

	// Apply filters
	if filter.RequestID != nil {
		query += fmt.Sprintf(" AND request_id = $%d", argIndex)
		args = append(args, *filter.RequestID)
		argIndex++
	}

	if filter.MachineID != nil {
		query += fmt.Sprintf(" AND machine_id = $%d", argIndex)
		args = append(args, *filter.MachineID)
		argIndex++
	}

	if filter.EngineerID != nil {
		query += fmt.Sprintf(" AND engineer_id = $%d", argIndex)
		args = append(args, *filter.EngineerID)
		argIndex++
	}

	if filter.CustomerID != nil {
		query += fmt.Sprintf(" AND customer_id = $%d", argIndex)
		args = append(args, *filter.CustomerID)
		argIndex++
	}

	if filter.Status != nil {
		query += fmt.Sprintf(" AND status = $%d", argIndex)
		args = append(args, string(*filter.Status))
		argIndex++
	}

	if filter.Priority != nil {
		query += fmt.Sprintf(" AND priority = $%d", argIndex)
		args = append(args, string(*filter.Priority))
		argIndex++
	}

	if filter.DateFrom != nil {
		query += fmt.Sprintf(" AND start_date >= $%d", argIndex)
		args = append(args, filter.DateFrom.Format(time.RFC3339))
		argIndex++
	}

	if filter.DateTo != nil {
		query += fmt.Sprintf(" AND start_date <= $%d", argIndex)
		args = append(args, filter.DateTo.Format(time.RFC3339))
		argIndex++
	}

	if filter.MinCost != nil {
		query += fmt.Sprintf(" AND cost >= $%d", argIndex)
		args = append(args, *filter.MinCost)
		argIndex++
	}

	if filter.MaxCost != nil {
		query += fmt.Sprintf(" AND cost <= $%d", argIndex)
		args = append(args, *filter.MaxCost)
		argIndex++
	}

	if filter.MinRating != nil {
		query += fmt.Sprintf(" AND quality_rating >= $%d", argIndex)
		args = append(args, *filter.MinRating)
		argIndex++
	}

	if filter.Search != "" {
		query += fmt.Sprintf(" AND (title ILIKE $%d OR description ILIKE $%d OR work_performed ILIKE $%d)", argIndex, argIndex+1, argIndex+2)
		searchTerm := "%" + filter.Search + "%"
		args = append(args, searchTerm, searchTerm, searchTerm)
		argIndex += 3
	}

	// Add ordering and pagination
	query += " ORDER BY created_at DESC"

	if filter.Limit > 0 {
		query += fmt.Sprintf(" LIMIT $%d", argIndex)
		args = append(args, filter.Limit)
		argIndex++
	}

	if filter.Offset > 0 {
		query += fmt.Sprintf(" OFFSET $%d", argIndex)
		args = append(args, filter.Offset)
	}

	var dbHistories []repairHistoryDB
	err := r.db.SelectContext(ctx, &dbHistories, query, args...)
	if err != nil {
		r.logger.Errorf("Failed to list repair histories: %v", err)
		return nil, fmt.Errorf("failed to list repair histories: %w", err)
	}

	histories := make([]*entities.RepairHistory, len(dbHistories))
	for i, dbHistory := range dbHistories {
		history, err := r.convertToEntity(&dbHistory)
		if err != nil {
			r.logger.Errorf("Failed to convert repair history %d: %v", dbHistory.ID, err)
			continue
		}
		histories[i] = history
	}

	return histories, nil
}

// Count counts repair history records with filtering
func (r *RepairHistoryRepository) Count(ctx context.Context, filter entities.RepairHistoryFilter) (int64, error) {
	query := `SELECT COUNT(*) FROM repair_history WHERE 1=1`

	args := []interface{}{}
	argIndex := 1

	// Apply same filters as List method
	if filter.RequestID != nil {
		query += fmt.Sprintf(" AND request_id = $%d", argIndex)
		args = append(args, *filter.RequestID)
		argIndex++
	}

	if filter.MachineID != nil {
		query += fmt.Sprintf(" AND machine_id = $%d", argIndex)
		args = append(args, *filter.MachineID)
		argIndex++
	}

	if filter.EngineerID != nil {
		query += fmt.Sprintf(" AND engineer_id = $%d", argIndex)
		args = append(args, *filter.EngineerID)
		argIndex++
	}

	if filter.CustomerID != nil {
		query += fmt.Sprintf(" AND customer_id = $%d", argIndex)
		args = append(args, *filter.CustomerID)
		argIndex++
	}

	if filter.Status != nil {
		query += fmt.Sprintf(" AND status = $%d", argIndex)
		args = append(args, string(*filter.Status))
		argIndex++
	}

	if filter.Priority != nil {
		query += fmt.Sprintf(" AND priority = $%d", argIndex)
		args = append(args, string(*filter.Priority))
		argIndex++
	}

	if filter.DateFrom != nil {
		query += fmt.Sprintf(" AND start_date >= $%d", argIndex)
		args = append(args, filter.DateFrom.Format(time.RFC3339))
		argIndex++
	}

	if filter.DateTo != nil {
		query += fmt.Sprintf(" AND start_date <= $%d", argIndex)
		args = append(args, filter.DateTo.Format(time.RFC3339))
		argIndex++
	}

	if filter.MinCost != nil {
		query += fmt.Sprintf(" AND cost >= $%d", argIndex)
		args = append(args, *filter.MinCost)
		argIndex++
	}

	if filter.MaxCost != nil {
		query += fmt.Sprintf(" AND cost <= $%d", argIndex)
		args = append(args, *filter.MaxCost)
		argIndex++
	}

	if filter.MinRating != nil {
		query += fmt.Sprintf(" AND quality_rating >= $%d", argIndex)
		args = append(args, *filter.MinRating)
		argIndex++
	}

	if filter.Search != "" {
		query += fmt.Sprintf(" AND (title ILIKE $%d OR description ILIKE $%d OR work_performed ILIKE $%d)", argIndex, argIndex+1, argIndex+2)
		searchTerm := "%" + filter.Search + "%"
		args = append(args, searchTerm, searchTerm, searchTerm)
	}

	var count int64
	err := r.db.GetContext(ctx, &count, query, args...)
	if err != nil {
		r.logger.Errorf("Failed to count repair histories: %v", err)
		return 0, fmt.Errorf("failed to count repair histories: %w", err)
	}

	return count, nil
}

// GetByRequestID retrieves repair history records for a specific request
func (r *RepairHistoryRepository) GetByRequestID(ctx context.Context, requestID int64) ([]*entities.RepairHistory, error) {
	query := `
		SELECT id, request_id, machine_id, engineer_id, customer_id, offer_id, title, description,
		       status, priority, start_date, end_date, estimated_duration, actual_duration,
		       cost, parts_used, work_performed, issues, resolution, quality_rating,
		       customer_feedback, attachments, created_at, updated_at
		FROM repair_history
		WHERE request_id = $1
		ORDER BY created_at DESC`

	var dbHistories []repairHistoryDB
	err := r.db.SelectContext(ctx, &dbHistories, query, requestID)
	if err != nil {
		r.logger.Errorf("Failed to get repair histories by request ID %d: %v", requestID, err)
		return nil, fmt.Errorf("failed to get repair histories by request ID: %w", err)
	}

	histories := make([]*entities.RepairHistory, len(dbHistories))
	for i, dbHistory := range dbHistories {
		history, err := r.convertToEntity(&dbHistory)
		if err != nil {
			r.logger.Errorf("Failed to convert repair history %d: %v", dbHistory.ID, err)
			continue
		}
		histories[i] = history
	}

	return histories, nil
}

// GetByMachineID retrieves repair history records for a specific machine
func (r *RepairHistoryRepository) GetByMachineID(ctx context.Context, machineID int64, limit, offset int64) ([]*entities.RepairHistory, error) {
	query := `
		SELECT id, request_id, machine_id, engineer_id, customer_id, offer_id, title, description,
		       status, priority, start_date, end_date, estimated_duration, actual_duration,
		       cost, parts_used, work_performed, issues, resolution, quality_rating,
		       customer_feedback, attachments, created_at, updated_at
		FROM repair_history
		WHERE machine_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3`

	var dbHistories []repairHistoryDB
	err := r.db.SelectContext(ctx, &dbHistories, query, machineID, limit, offset)
	if err != nil {
		r.logger.Errorf("Failed to get repair histories by machine ID %d: %v", machineID, err)
		return nil, fmt.Errorf("failed to get repair histories by machine ID: %w", err)
	}

	histories := make([]*entities.RepairHistory, len(dbHistories))
	for i, dbHistory := range dbHistories {
		history, err := r.convertToEntity(&dbHistory)
		if err != nil {
			r.logger.Errorf("Failed to convert repair history %d: %v", dbHistory.ID, err)
			continue
		}
		histories[i] = history
	}

	return histories, nil
}

// GetByEngineerID retrieves repair history records for a specific engineer
func (r *RepairHistoryRepository) GetByEngineerID(ctx context.Context, engineerID int64, limit, offset int64) ([]*entities.RepairHistory, error) {
	query := `
		SELECT id, request_id, machine_id, engineer_id, customer_id, offer_id, title, description,
		       status, priority, start_date, end_date, estimated_duration, actual_duration,
		       cost, parts_used, work_performed, issues, resolution, quality_rating,
		       customer_feedback, attachments, created_at, updated_at
		FROM repair_history
		WHERE engineer_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3`

	var dbHistories []repairHistoryDB
	err := r.db.SelectContext(ctx, &dbHistories, query, engineerID, limit, offset)
	if err != nil {
		r.logger.Errorf("Failed to get repair histories by engineer ID %d: %v", engineerID, err)
		return nil, fmt.Errorf("failed to get repair histories by engineer ID: %w", err)
	}

	histories := make([]*entities.RepairHistory, len(dbHistories))
	for i, dbHistory := range dbHistories {
		history, err := r.convertToEntity(&dbHistory)
		if err != nil {
			r.logger.Errorf("Failed to convert repair history %d: %v", dbHistory.ID, err)
			continue
		}
		histories[i] = history
	}

	return histories, nil
}

// GetByCustomerID retrieves repair history records for a specific customer
func (r *RepairHistoryRepository) GetByCustomerID(ctx context.Context, customerID int64, limit, offset int64) ([]*entities.RepairHistory, error) {
	query := `
		SELECT id, request_id, machine_id, engineer_id, customer_id, offer_id, title, description,
		       status, priority, start_date, end_date, estimated_duration, actual_duration,
		       cost, parts_used, work_performed, issues, resolution, quality_rating,
		       customer_feedback, attachments, created_at, updated_at
		FROM repair_history
		WHERE customer_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3`

	var dbHistories []repairHistoryDB
	err := r.db.SelectContext(ctx, &dbHistories, query, customerID, limit, offset)
	if err != nil {
		r.logger.Errorf("Failed to get repair histories by customer ID %d: %v", customerID, err)
		return nil, fmt.Errorf("failed to get repair histories by customer ID: %w", err)
	}

	histories := make([]*entities.RepairHistory, len(dbHistories))
	for i, dbHistory := range dbHistories {
		history, err := r.convertToEntity(&dbHistory)
		if err != nil {
			r.logger.Errorf("Failed to convert repair history %d: %v", dbHistory.ID, err)
			continue
		}
		histories[i] = history
	}

	return histories, nil
}

// UpdateStatus updates the status of a repair history record
func (r *RepairHistoryRepository) UpdateStatus(ctx context.Context, id int64, status entities.RepairStatus) error {
	query := `
		UPDATE repair_history
		SET status = $2, updated_at = $3
		WHERE id = $1`

	now := time.Now()
	result, err := r.db.ExecContext(ctx, query, id, string(status), now.Format(time.RFC3339))
	if err != nil {
		r.logger.Errorf("Failed to update repair history status %d: %v", id, err)
		return fmt.Errorf("failed to update repair history status: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("repair history with ID %d not found", id)
	}

	r.logger.Infof("Repair history status updated successfully: ID=%d, Status=%s", id, status)
	return nil
}

// GetByStatus retrieves repair history records by status
func (r *RepairHistoryRepository) GetByStatus(ctx context.Context, status entities.RepairStatus, limit, offset int64) ([]*entities.RepairHistory, error) {
	query := `
		SELECT id, request_id, machine_id, engineer_id, customer_id, offer_id, title, description,
		       status, priority, start_date, end_date, estimated_duration, actual_duration,
		       cost, parts_used, work_performed, issues, resolution, quality_rating,
		       customer_feedback, attachments, created_at, updated_at
		FROM repair_history
		WHERE status = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3`

	var dbHistories []repairHistoryDB
	err := r.db.SelectContext(ctx, &dbHistories, query, string(status), limit, offset)
	if err != nil {
		r.logger.Errorf("Failed to get repair histories by status %s: %v", status, err)
		return nil, fmt.Errorf("failed to get repair histories by status: %w", err)
	}

	histories := make([]*entities.RepairHistory, len(dbHistories))
	for i, dbHistory := range dbHistories {
		history, err := r.convertToEntity(&dbHistory)
		if err != nil {
			r.logger.Errorf("Failed to convert repair history %d: %v", dbHistory.ID, err)
			continue
		}
		histories[i] = history
	}

	return histories, nil
}

// GetRepairStats gets repair statistics
func (r *RepairHistoryRepository) GetRepairStats(ctx context.Context, engineerID *int64, customerID *int64) (map[string]interface{}, error) {
	query := `
		SELECT
			COUNT(*) as total_repairs,
			COUNT(CASE WHEN status = 'completed' THEN 1 END) as completed_repairs,
			COUNT(CASE WHEN status = 'in_progress' THEN 1 END) as in_progress_repairs,
			COUNT(CASE WHEN status = 'failed' THEN 1 END) as failed_repairs,
			COUNT(CASE WHEN status = 'cancelled' THEN 1 END) as cancelled_repairs,
			AVG(cost) as average_cost,
			SUM(cost) as total_cost,
			AVG(CASE WHEN quality_rating IS NOT NULL THEN quality_rating END) as average_rating,
			AVG(CASE WHEN actual_duration IS NOT NULL THEN actual_duration ELSE estimated_duration END) as average_duration
		FROM repair_history
		WHERE 1=1`

	args := []interface{}{}
	argIndex := 1

	if engineerID != nil {
		query += fmt.Sprintf(" AND engineer_id = $%d", argIndex)
		args = append(args, *engineerID)
		argIndex++
	}

	if customerID != nil {
		query += fmt.Sprintf(" AND customer_id = $%d", argIndex)
		args = append(args, *customerID)
	}

	var stats struct {
		TotalRepairs      int64   `db:"total_repairs"`
		CompletedRepairs  int64   `db:"completed_repairs"`
		InProgressRepairs int64   `db:"in_progress_repairs"`
		FailedRepairs     int64   `db:"failed_repairs"`
		CancelledRepairs  int64   `db:"cancelled_repairs"`
		AverageCost       *float64 `db:"average_cost"`
		TotalCost         *float64 `db:"total_cost"`
		AverageRating     *float64 `db:"average_rating"`
		AverageDuration   *float64 `db:"average_duration"`
	}

	err := r.db.GetContext(ctx, &stats, query, args...)
	if err != nil {
		r.logger.Errorf("Failed to get repair stats: %v", err)
		return nil, fmt.Errorf("failed to get repair stats: %w", err)
	}

	result := map[string]interface{}{
		"total_repairs":      stats.TotalRepairs,
		"completed_repairs":  stats.CompletedRepairs,
		"in_progress_repairs": stats.InProgressRepairs,
		"failed_repairs":     stats.FailedRepairs,
		"cancelled_repairs":  stats.CancelledRepairs,
	}

	if stats.AverageCost != nil {
		result["average_cost"] = *stats.AverageCost
	}
	if stats.TotalCost != nil {
		result["total_cost"] = *stats.TotalCost
	}
	if stats.AverageRating != nil {
		result["average_rating"] = *stats.AverageRating
	}
	if stats.AverageDuration != nil {
		result["average_duration"] = *stats.AverageDuration
	}

	return result, nil
}

// GetCostSummary gets cost summary for a date range
func (r *RepairHistoryRepository) GetCostSummary(ctx context.Context, dateFrom, dateTo *time.Time) (map[string]float64, error) {
	query := `
		SELECT
			SUM(cost) as total_cost,
			AVG(cost) as average_cost,
			MIN(cost) as min_cost,
			MAX(cost) as max_cost,
			COUNT(*) as repair_count
		FROM repair_history
		WHERE 1=1`

	args := []interface{}{}
	argIndex := 1

	if dateFrom != nil {
		query += fmt.Sprintf(" AND start_date >= $%d", argIndex)
		args = append(args, dateFrom.Format(time.RFC3339))
		argIndex++
	}

	if dateTo != nil {
		query += fmt.Sprintf(" AND start_date <= $%d", argIndex)
		args = append(args, dateTo.Format(time.RFC3339))
	}

	var summary struct {
		TotalCost   *float64 `db:"total_cost"`
		AverageCost *float64 `db:"average_cost"`
		MinCost     *float64 `db:"min_cost"`
		MaxCost     *float64 `db:"max_cost"`
		RepairCount int64    `db:"repair_count"`
	}

	err := r.db.GetContext(ctx, &summary, query, args...)
	if err != nil {
		r.logger.Errorf("Failed to get cost summary: %v", err)
		return nil, fmt.Errorf("failed to get cost summary: %w", err)
	}

	result := map[string]float64{
		"repair_count": float64(summary.RepairCount),
	}

	if summary.TotalCost != nil {
		result["total_cost"] = *summary.TotalCost
	}
	if summary.AverageCost != nil {
		result["average_cost"] = *summary.AverageCost
	}
	if summary.MinCost != nil {
		result["min_cost"] = *summary.MinCost
	}
	if summary.MaxCost != nil {
		result["max_cost"] = *summary.MaxCost
	}

	return result, nil
}
