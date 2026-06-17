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

// requestDB represents request data structure for database operations
type requestDB struct {
	ID                             int64          `db:"id"`
	CustomerID                     int64          `db:"customer_id"`
	MachineID                      int64          `db:"machine_id"`
	TargetEngineerID               sql.NullInt64  `db:"target_engineer_id"`
	SourceAvailabilitySlotID       sql.NullInt64  `db:"source_availability_slot_id"`
	RequestSource                  string         `db:"request_source"`
	Title                          string         `db:"title"`
	Description                    string         `db:"description"`
	Status                         string         `db:"status"`
	Priority                       string         `db:"priority"`
	Location                       string         `db:"location"`
	Attachments                    string         `db:"attachments"` // JSON string
	Budget                         *float64       `db:"budget"`
	Deadline                       *string        `db:"deadline"`
	EngineerResponseMessage        sql.NullString `db:"engineer_response_message"`
	EngineerProposedPrice          *float64       `db:"engineer_proposed_price"`
	EngineerEstimatedDurationHours sql.NullInt64  `db:"engineer_estimated_duration_hours"`
	EngineerProposedStartDate      *string        `db:"engineer_proposed_start_date"`
	EngineerResponseAt             *string        `db:"engineer_response_at"`
	CreatedAt                      string         `db:"created_at"`
	UpdatedAt                      string         `db:"updated_at"`
}

// RequestRepository implements entities.RequestRepository for PostgreSQL
type RequestRepository struct {
	db     *sqlx.DB
	logger *logger.Logger
}

// NewRequestRepository creates a new PostgreSQL request repository
func NewRequestRepository(db *sqlx.DB, logger *logger.Logger) *RequestRepository {
	return &RequestRepository{
		db:     db,
		logger: logger,
	}
}

// convertToEntity converts requestDB to entities.Request
func (r *RequestRepository) convertToEntity(dbRequest *requestDB) (*entities.Request, error) {
	var attachments []string
	if dbRequest.Attachments != "" {
		if err := json.Unmarshal([]byte(dbRequest.Attachments), &attachments); err != nil {
			r.logger.Warnf("Failed to unmarshal attachments for request %d: %v", dbRequest.ID, err)
			attachments = []string{} // Default to empty array
		}
	}

	// Parse timestamps
	createdAt, _ := time.Parse(time.RFC3339, dbRequest.CreatedAt)
	updatedAt, _ := time.Parse(time.RFC3339, dbRequest.UpdatedAt)

	// Parse deadline if present
	var deadline *time.Time
	if dbRequest.Deadline != nil && *dbRequest.Deadline != "" {
		if parsed, err := time.Parse(time.RFC3339, *dbRequest.Deadline); err == nil {
			deadline = &parsed
		}
	}

	var engineerProposedStartDate *time.Time
	if dbRequest.EngineerProposedStartDate != nil && *dbRequest.EngineerProposedStartDate != "" {
		if parsed, err := time.Parse(time.RFC3339, *dbRequest.EngineerProposedStartDate); err == nil {
			engineerProposedStartDate = &parsed
		}
	}

	var engineerResponseAt *time.Time
	if dbRequest.EngineerResponseAt != nil && *dbRequest.EngineerResponseAt != "" {
		if parsed, err := time.Parse(time.RFC3339, *dbRequest.EngineerResponseAt); err == nil {
			engineerResponseAt = &parsed
		}
	}

	var targetEngineerID *int64
	if dbRequest.TargetEngineerID.Valid {
		value := dbRequest.TargetEngineerID.Int64
		targetEngineerID = &value
	}

	var sourceAvailabilitySlotID *int64
	if dbRequest.SourceAvailabilitySlotID.Valid {
		value := dbRequest.SourceAvailabilitySlotID.Int64
		sourceAvailabilitySlotID = &value
	}

	var engineerEstimatedDurationHours *int
	if dbRequest.EngineerEstimatedDurationHours.Valid {
		value := int(dbRequest.EngineerEstimatedDurationHours.Int64)
		engineerEstimatedDurationHours = &value
	}

	requestSource := entities.RequestSource(dbRequest.RequestSource)
	if requestSource == "" {
		requestSource = entities.RequestSourceMarketplace
	}

	return &entities.Request{
		ID:                             dbRequest.ID,
		CustomerID:                     dbRequest.CustomerID,
		MachineID:                      dbRequest.MachineID,
		TargetEngineerID:               targetEngineerID,
		SourceAvailabilitySlotID:       sourceAvailabilitySlotID,
		RequestSource:                  requestSource,
		Title:                          dbRequest.Title,
		Description:                    dbRequest.Description,
		Status:                         entities.RequestStatus(dbRequest.Status),
		Priority:                       entities.RequestPriority(dbRequest.Priority),
		Location:                       dbRequest.Location,
		Attachments:                    attachments,
		Budget:                         dbRequest.Budget,
		Deadline:                       deadline,
		EngineerResponseMessage:        strings.TrimSpace(dbRequest.EngineerResponseMessage.String),
		EngineerProposedPrice:          dbRequest.EngineerProposedPrice,
		EngineerEstimatedDurationHours: engineerEstimatedDurationHours,
		EngineerProposedStartDate:      engineerProposedStartDate,
		EngineerResponseAt:             engineerResponseAt,
		CreatedAt:                      createdAt,
		UpdatedAt:                      updatedAt,
	}, nil
}

// Create creates a new request
func (r *RequestRepository) Create(ctx context.Context, request *entities.Request) (*entities.Request, error) {
	query := `
		INSERT INTO requests (
			customer_id, machine_id, target_engineer_id, source_availability_slot_id, request_source,
			title, description, status, priority, location, attachments, budget, deadline,
			engineer_response_message, engineer_proposed_price, engineer_estimated_duration_hours,
			engineer_proposed_start_date, engineer_response_at, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20)
		RETURNING id, created_at, updated_at`

	var createdRequest entities.Request = *request

	// Convert attachments to JSON
	attachmentsJSON, err := json.Marshal(request.Attachments)
	if err != nil {
		r.logger.Errorf("Failed to marshal attachments: %v", err)
		return nil, fmt.Errorf("failed to marshal attachments: %w", err)
	}

	// Convert deadline to string if present
	var deadlineStr *string
	if request.Deadline != nil {
		str := request.Deadline.Format(time.RFC3339)
		deadlineStr = &str
	}

	var engineerProposedStartDateStr *string
	if request.EngineerProposedStartDate != nil {
		str := request.EngineerProposedStartDate.Format(time.RFC3339)
		engineerProposedStartDateStr = &str
	}

	var engineerResponseAtStr *string
	if request.EngineerResponseAt != nil {
		str := request.EngineerResponseAt.Format(time.RFC3339)
		engineerResponseAtStr = &str
	}

	err = r.db.QueryRowContext(ctx, query,
		request.CustomerID, request.MachineID, request.TargetEngineerID, request.SourceAvailabilitySlotID,
		request.RequestSource, request.Title, request.Description, request.Status, request.Priority,
		request.Location, string(attachmentsJSON), request.Budget, deadlineStr,
		strings.TrimSpace(request.EngineerResponseMessage), request.EngineerProposedPrice,
		request.EngineerEstimatedDurationHours, engineerProposedStartDateStr, engineerResponseAtStr,
		request.CreatedAt, request.UpdatedAt,
	).Scan(&createdRequest.ID, &createdRequest.CreatedAt, &createdRequest.UpdatedAt)

	if err != nil {
		r.logger.Errorf("Failed to create request: %v", err)
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	r.logger.Infof("Request created successfully: ID=%d, Title=%s", createdRequest.ID, createdRequest.Title)
	return &createdRequest, nil
}

// GetByID retrieves a request by ID
func (r *RequestRepository) GetByID(ctx context.Context, id int64) (*entities.Request, error) {
	query := `
		SELECT id, customer_id, machine_id, target_engineer_id, source_availability_slot_id, request_source,
		       title, description, status, priority, location, attachments, budget, deadline,
		       engineer_response_message, engineer_proposed_price, engineer_estimated_duration_hours,
		       engineer_proposed_start_date, engineer_response_at, created_at, updated_at
		FROM requests 
		WHERE id = $1`

	var dbRequest requestDB
	err := r.db.GetContext(ctx, &dbRequest, query, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		r.logger.Errorf("Failed to get request by ID %d: %v", id, err)
		return nil, fmt.Errorf("failed to get request by ID: %w", err)
	}

	return r.convertToEntity(&dbRequest)
}

// Update updates an existing request
func (r *RequestRepository) Update(ctx context.Context, request *entities.Request) (*entities.Request, error) {
	query := `
		UPDATE requests 
		SET customer_id = $2, machine_id = $3, target_engineer_id = $4, source_availability_slot_id = $5,
		    request_source = $6, title = $7, description = $8, status = $9, priority = $10,
		    location = $11, attachments = $12, budget = $13, deadline = $14,
		    engineer_response_message = $15, engineer_proposed_price = $16,
		    engineer_estimated_duration_hours = $17, engineer_proposed_start_date = $18,
		    engineer_response_at = $19, updated_at = $20
		WHERE id = $1
		RETURNING created_at, updated_at`

	// Convert attachments to JSON
	attachmentsJSON, err := json.Marshal(request.Attachments)
	if err != nil {
		r.logger.Errorf("Failed to marshal attachments: %v", err)
		return nil, fmt.Errorf("failed to marshal attachments: %w", err)
	}

	// Convert deadline to string if present
	var deadlineStr *string
	if request.Deadline != nil {
		str := request.Deadline.Format(time.RFC3339)
		deadlineStr = &str
	}

	var engineerProposedStartDateStr *string
	if request.EngineerProposedStartDate != nil {
		str := request.EngineerProposedStartDate.Format(time.RFC3339)
		engineerProposedStartDateStr = &str
	}

	var engineerResponseAtStr *string
	if request.EngineerResponseAt != nil {
		str := request.EngineerResponseAt.Format(time.RFC3339)
		engineerResponseAtStr = &str
	}

	err = r.db.QueryRowContext(ctx, query,
		request.ID, request.CustomerID, request.MachineID, request.TargetEngineerID,
		request.SourceAvailabilitySlotID, request.RequestSource, request.Title, request.Description,
		request.Status, request.Priority, request.Location, string(attachmentsJSON),
		request.Budget, deadlineStr, strings.TrimSpace(request.EngineerResponseMessage),
		request.EngineerProposedPrice, request.EngineerEstimatedDurationHours,
		engineerProposedStartDateStr, engineerResponseAtStr, request.UpdatedAt,
	).Scan(&request.CreatedAt, &request.UpdatedAt)

	if err != nil {
		r.logger.Errorf("Failed to update request %d: %v", request.ID, err)
		return nil, fmt.Errorf("failed to update request: %w", err)
	}

	r.logger.Infof("Request updated successfully: ID=%d", request.ID)
	return request, nil
}

// Delete deletes a request by ID
func (r *RequestRepository) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM requests WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		r.logger.Errorf("Failed to delete request %d: %v", id, err)
		return fmt.Errorf("failed to delete request: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("request with ID %d not found", id)
	}

	r.logger.Infof("Request deleted successfully: ID=%d", id)
	return nil
}

// UpdateStatus updates only the status of a request
func (r *RequestRepository) UpdateStatus(ctx context.Context, id int64, status entities.RequestStatus) error {
	query := `UPDATE requests SET status = $2, updated_at = $3 WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id, status, time.Now())
	if err != nil {
		r.logger.Errorf("Failed to update request status %d: %v", id, err)
		return fmt.Errorf("failed to update request status: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("request with ID %d not found", id)
	}

	r.logger.Infof("Request status updated successfully: ID=%d, Status=%s", id, status)
	return nil
}

// List retrieves requests with filtering and pagination
func (r *RequestRepository) List(ctx context.Context, filter entities.RequestFilter) ([]*entities.Request, error) {
	query := `
		SELECT id, customer_id, machine_id, target_engineer_id, source_availability_slot_id, request_source,
		       title, description, status, priority, location, attachments, budget, deadline,
		       engineer_response_message, engineer_proposed_price, engineer_estimated_duration_hours,
		       engineer_proposed_start_date, engineer_response_at, created_at, updated_at
		FROM requests
		WHERE 1=1`

	var args []interface{}
	argIndex := 1

	// Apply filters
	if filter.CustomerID != nil {
		query += fmt.Sprintf(" AND customer_id = $%d", argIndex)
		args = append(args, *filter.CustomerID)
		argIndex++
	}

	if filter.MachineID != nil {
		query += fmt.Sprintf(" AND machine_id = $%d", argIndex)
		args = append(args, *filter.MachineID)
		argIndex++
	}

	if filter.TargetEngineerID != nil {
		query += fmt.Sprintf(" AND target_engineer_id = $%d", argIndex)
		args = append(args, *filter.TargetEngineerID)
		argIndex++
	}

	if filter.SourceAvailabilitySlotID != nil {
		query += fmt.Sprintf(" AND source_availability_slot_id = $%d", argIndex)
		args = append(args, *filter.SourceAvailabilitySlotID)
		argIndex++
	}

	if filter.Status != nil {
		query += fmt.Sprintf(" AND status = $%d", argIndex)
		args = append(args, *filter.Status)
		argIndex++
	}

	if filter.Priority != nil {
		query += fmt.Sprintf(" AND priority = $%d", argIndex)
		args = append(args, *filter.Priority)
		argIndex++
	}

	if filter.RequestSource != nil {
		query += fmt.Sprintf(" AND request_source = $%d", argIndex)
		args = append(args, *filter.RequestSource)
		argIndex++
	}

	if filter.Search != "" {
		query += fmt.Sprintf(" AND (title ILIKE $%d OR description ILIKE $%d)", argIndex, argIndex)
		searchTerm := "%" + filter.Search + "%"
		args = append(args, searchTerm)
		argIndex++
	}

	if filter.DateFrom != nil {
		query += fmt.Sprintf(" AND created_at >= $%d", argIndex)
		args = append(args, filter.DateFrom.Format(time.RFC3339))
		argIndex++
	}

	if filter.DateTo != nil {
		query += fmt.Sprintf(" AND created_at <= $%d", argIndex)
		args = append(args, filter.DateTo.Format(time.RFC3339))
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

	var dbRequests []*requestDB
	err := r.db.SelectContext(ctx, &dbRequests, query, args...)
	if err != nil {
		r.logger.Errorf("Failed to list requests: %v", err)
		return nil, fmt.Errorf("failed to list requests: %w", err)
	}

	// Convert to entities
	requests := make([]*entities.Request, len(dbRequests))
	for i, dbRequest := range dbRequests {
		request, err := r.convertToEntity(dbRequest)
		if err != nil {
			r.logger.Errorf("Failed to convert request %d: %v", dbRequest.ID, err)
			continue
		}
		requests[i] = request
	}

	return requests, nil
}

// Count returns the total number of requests matching the filter
func (r *RequestRepository) Count(ctx context.Context, filter entities.RequestFilter) (int64, error) {
	query := `SELECT COUNT(*) FROM requests WHERE 1=1`

	var args []interface{}
	argIndex := 1

	// Apply same filters as List method
	if filter.CustomerID != nil {
		query += fmt.Sprintf(" AND customer_id = $%d", argIndex)
		args = append(args, *filter.CustomerID)
		argIndex++
	}

	if filter.MachineID != nil {
		query += fmt.Sprintf(" AND machine_id = $%d", argIndex)
		args = append(args, *filter.MachineID)
		argIndex++
	}

	if filter.TargetEngineerID != nil {
		query += fmt.Sprintf(" AND target_engineer_id = $%d", argIndex)
		args = append(args, *filter.TargetEngineerID)
		argIndex++
	}

	if filter.SourceAvailabilitySlotID != nil {
		query += fmt.Sprintf(" AND source_availability_slot_id = $%d", argIndex)
		args = append(args, *filter.SourceAvailabilitySlotID)
		argIndex++
	}

	if filter.Status != nil {
		query += fmt.Sprintf(" AND status = $%d", argIndex)
		args = append(args, *filter.Status)
		argIndex++
	}

	if filter.Priority != nil {
		query += fmt.Sprintf(" AND priority = $%d", argIndex)
		args = append(args, *filter.Priority)
		argIndex++
	}

	if filter.RequestSource != nil {
		query += fmt.Sprintf(" AND request_source = $%d", argIndex)
		args = append(args, *filter.RequestSource)
		argIndex++
	}

	if filter.Search != "" {
		query += fmt.Sprintf(" AND (title ILIKE $%d OR description ILIKE $%d)", argIndex, argIndex)
		searchTerm := "%" + filter.Search + "%"
		args = append(args, searchTerm)
		argIndex++
	}

	if filter.DateFrom != nil {
		query += fmt.Sprintf(" AND created_at >= $%d", argIndex)
		args = append(args, filter.DateFrom.Format(time.RFC3339))
		argIndex++
	}

	if filter.DateTo != nil {
		query += fmt.Sprintf(" AND created_at <= $%d", argIndex)
		args = append(args, filter.DateTo.Format(time.RFC3339))
		argIndex++
	}

	var count int64
	err := r.db.GetContext(ctx, &count, query, args...)
	if err != nil {
		r.logger.Errorf("Failed to count requests: %v", err)
		return 0, fmt.Errorf("failed to count requests: %w", err)
	}

	return count, nil
}

// Search performs full-text search on requests
func (r *RequestRepository) Search(ctx context.Context, query string, limit, offset int64) ([]*entities.Request, error) {
	searchQuery := `
		SELECT id, customer_id, machine_id, target_engineer_id, source_availability_slot_id, request_source,
		       title, description, status, priority, location, attachments, budget, deadline,
		       engineer_response_message, engineer_proposed_price, engineer_estimated_duration_hours,
		       engineer_proposed_start_date, engineer_response_at, created_at, updated_at
		FROM requests
		WHERE title ILIKE $1 OR description ILIKE $1 OR location ILIKE $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3`

	searchTerm := "%" + strings.TrimSpace(query) + "%"

	var dbRequests []*requestDB
	err := r.db.SelectContext(ctx, &dbRequests, searchQuery, searchTerm, limit, offset)
	if err != nil {
		r.logger.Errorf("Failed to search requests with query '%s': %v", query, err)
		return nil, fmt.Errorf("failed to search requests: %w", err)
	}

	// Convert to entities
	requests := make([]*entities.Request, len(dbRequests))
	for i, dbRequest := range dbRequests {
		request, err := r.convertToEntity(dbRequest)
		if err != nil {
			r.logger.Errorf("Failed to convert request %d: %v", dbRequest.ID, err)
			continue
		}
		requests[i] = request
	}

	r.logger.Infof("Search completed: query='%s', found=%d results", query, len(requests))
	return requests, nil
}

// GetByStatus retrieves requests by status
func (r *RequestRepository) GetByStatus(ctx context.Context, status entities.RequestStatus, limit, offset int64) ([]*entities.Request, error) {
	query := `
		SELECT id, customer_id, machine_id, target_engineer_id, source_availability_slot_id, request_source,
		       title, description, status, priority, location, attachments, budget, deadline,
		       engineer_response_message, engineer_proposed_price, engineer_estimated_duration_hours,
		       engineer_proposed_start_date, engineer_response_at, created_at, updated_at
		FROM requests
		WHERE status = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3`

	var dbRequests []*requestDB
	err := r.db.SelectContext(ctx, &dbRequests, query, status, limit, offset)
	if err != nil {
		r.logger.Errorf("Failed to get requests by status %s: %v", status, err)
		return nil, fmt.Errorf("failed to get requests by status: %w", err)
	}

	// Convert to entities
	requests := make([]*entities.Request, len(dbRequests))
	for i, dbRequest := range dbRequests {
		request, err := r.convertToEntity(dbRequest)
		if err != nil {
			r.logger.Errorf("Failed to convert request %d: %v", dbRequest.ID, err)
			continue
		}
		requests[i] = request
	}

	return requests, nil
}

// GetByCustomerID retrieves requests by customer ID
func (r *RequestRepository) GetByCustomerID(ctx context.Context, customerID int64, limit, offset int64) ([]*entities.Request, error) {
	query := `
		SELECT id, customer_id, machine_id, target_engineer_id, source_availability_slot_id, request_source,
		       title, description, status, priority, location, attachments, budget, deadline,
		       engineer_response_message, engineer_proposed_price, engineer_estimated_duration_hours,
		       engineer_proposed_start_date, engineer_response_at, created_at, updated_at
		FROM requests
		WHERE customer_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3`

	var dbRequests []*requestDB
	err := r.db.SelectContext(ctx, &dbRequests, query, customerID, limit, offset)
	if err != nil {
		r.logger.Errorf("Failed to get requests by customer ID %d: %v", customerID, err)
		return nil, fmt.Errorf("failed to get requests by customer ID: %w", err)
	}

	// Convert to entities
	requests := make([]*entities.Request, len(dbRequests))
	for i, dbRequest := range dbRequests {
		request, err := r.convertToEntity(dbRequest)
		if err != nil {
			r.logger.Errorf("Failed to convert request %d: %v", dbRequest.ID, err)
			continue
		}
		requests[i] = request
	}

	return requests, nil
}

// GetByMachineID retrieves requests by machine ID
func (r *RequestRepository) GetByMachineID(ctx context.Context, machineID int64, limit, offset int64) ([]*entities.Request, error) {
	query := `
		SELECT id, customer_id, machine_id, target_engineer_id, source_availability_slot_id, request_source,
		       title, description, status, priority, location, attachments, budget, deadline,
		       engineer_response_message, engineer_proposed_price, engineer_estimated_duration_hours,
		       engineer_proposed_start_date, engineer_response_at, created_at, updated_at
		FROM requests
		WHERE machine_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3`

	var dbRequests []*requestDB
	err := r.db.SelectContext(ctx, &dbRequests, query, machineID, limit, offset)
	if err != nil {
		r.logger.Errorf("Failed to get requests by machine ID %d: %v", machineID, err)
		return nil, fmt.Errorf("failed to get requests by machine ID: %w", err)
	}

	// Convert to entities
	requests := make([]*entities.Request, len(dbRequests))
	for i, dbRequest := range dbRequests {
		request, err := r.convertToEntity(dbRequest)
		if err != nil {
			r.logger.Errorf("Failed to convert request %d: %v", dbRequest.ID, err)
			continue
		}
		requests[i] = request
	}

	return requests, nil
}

// GetStatusCounts returns count of requests by status
func (r *RequestRepository) GetStatusCounts(ctx context.Context, customerID *int64) (map[entities.RequestStatus]int64, error) {
	query := `SELECT status, COUNT(*) as count FROM requests WHERE 1=1`
	var args []interface{}

	if customerID != nil {
		query += " AND customer_id = $1"
		args = append(args, *customerID)
	}

	query += " GROUP BY status"

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		r.logger.Errorf("Failed to get status counts: %v", err)
		return nil, fmt.Errorf("failed to get status counts: %w", err)
	}
	defer rows.Close()

	counts := make(map[entities.RequestStatus]int64)
	for rows.Next() {
		var status string
		var count int64
		if err := rows.Scan(&status, &count); err != nil {
			r.logger.Errorf("Failed to scan status count: %v", err)
			continue
		}
		counts[entities.RequestStatus(status)] = count
	}

	return counts, nil
}
