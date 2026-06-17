package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/Olzzhas/baimir-go/internal/entities"
	"github.com/Olzzhas/baimir-go/pkg/logger"
	"github.com/jmoiron/sqlx"
)

// offerDB represents offer data structure for database operations
type offerDB struct {
	ID                int64   `db:"id"`
	RequestID         int64   `db:"request_id"`
	EngineerID        int64   `db:"engineer_id"`
	Price             float64 `db:"price"`
	Description       string  `db:"description"`
	Status            string  `db:"status"`
	EstimatedDuration int     `db:"estimated_duration"`
	StartDate         *string `db:"start_date"`
	Attachments       string  `db:"attachments"` // JSON string
	CreatedAt         string  `db:"created_at"`
	UpdatedAt         string  `db:"updated_at"`
}

// OfferRepository implements entities.OfferRepository for PostgreSQL
type OfferRepository struct {
	db     *sqlx.DB
	logger *logger.Logger
}

// NewOfferRepository creates a new PostgreSQL offer repository
func NewOfferRepository(db *sqlx.DB, logger *logger.Logger) *OfferRepository {
	return &OfferRepository{
		db:     db,
		logger: logger,
	}
}

// convertToEntity converts offerDB to entities.Offer
func (r *OfferRepository) convertToEntity(dbOffer *offerDB) (*entities.Offer, error) {
	var attachments []string
	if dbOffer.Attachments != "" {
		if err := json.Unmarshal([]byte(dbOffer.Attachments), &attachments); err != nil {
			r.logger.Warnf("Failed to unmarshal attachments for offer %d: %v", dbOffer.ID, err)
			attachments = []string{} // Default to empty array
		}
	}

	// Parse timestamps
	createdAt, _ := time.Parse(time.RFC3339, dbOffer.CreatedAt)
	updatedAt, _ := time.Parse(time.RFC3339, dbOffer.UpdatedAt)

	// Parse start date if present
	var startDate *time.Time
	if dbOffer.StartDate != nil && *dbOffer.StartDate != "" {
		if parsed, err := time.Parse(time.RFC3339, *dbOffer.StartDate); err == nil {
			startDate = &parsed
		}
	}

	return &entities.Offer{
		ID:                dbOffer.ID,
		RequestID:         dbOffer.RequestID,
		EngineerID:        dbOffer.EngineerID,
		Price:             dbOffer.Price,
		Description:       dbOffer.Description,
		Status:            entities.OfferStatus(dbOffer.Status),
		EstimatedDuration: dbOffer.EstimatedDuration,
		StartDate:         startDate,
		Attachments:       attachments,
		CreatedAt:         createdAt,
		UpdatedAt:         updatedAt,
	}, nil
}

// convertToEntityWithDetails converts offerWithDetailsDB to entities.Offer with related data
func (r *OfferRepository) convertToEntityWithDetails(dbOffer *offerWithDetailsDB) (*entities.Offer, error) {
	// First convert the base offer
	offer, err := r.convertToEntity(&dbOffer.offerDB)
	if err != nil {
		return nil, err
	}

	// Parse request budget if present
	var budget *float64
	if dbOffer.RequestBudget != nil && *dbOffer.RequestBudget != "" {
		if parsedBudget, err := strconv.ParseFloat(*dbOffer.RequestBudget, 64); err == nil {
			budget = &parsedBudget
		}
	}

	// Parse request deadline if present
	var deadline *time.Time
	if dbOffer.RequestDeadline != nil && *dbOffer.RequestDeadline != "" {
		if parsedDeadline, err := time.Parse(time.RFC3339, *dbOffer.RequestDeadline); err == nil {
			deadline = &parsedDeadline
		}
	}

	// Add related request data
	offer.Request = &entities.Request{
		ID:       offer.RequestID,
		Title:    dbOffer.RequestTitle,
		Status:   entities.RequestStatus(dbOffer.RequestStatus),
		Location: dbOffer.RequestLocation,
		Budget:   budget,
		Deadline: deadline,
	}

	// Add related machine data
	offer.Request.Machine = &entities.Machine{
		Manufacturer: dbOffer.MachineManufacturer,
		Model:        dbOffer.MachineModel,
		Country:      dbOffer.MachineCountry,
	}

	return offer, nil
}

// Create creates a new offer
func (r *OfferRepository) Create(ctx context.Context, offer *entities.Offer) (*entities.Offer, error) {
	query := `
		INSERT INTO offers (request_id, engineer_id, price, description, status, estimated_duration, start_date, attachments, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id, created_at, updated_at`

	var createdOffer entities.Offer = *offer

	// Convert attachments to JSON
	attachmentsJSON, err := json.Marshal(offer.Attachments)
	if err != nil {
		r.logger.Errorf("Failed to marshal attachments: %v", err)
		return nil, fmt.Errorf("failed to marshal attachments: %w", err)
	}

	// Convert start date to string if present
	var startDateStr *string
	if offer.StartDate != nil {
		str := offer.StartDate.Format(time.RFC3339)
		startDateStr = &str
	}

	err = r.db.QueryRowContext(ctx, query,
		offer.RequestID, offer.EngineerID, offer.Price, offer.Description,
		offer.Status, offer.EstimatedDuration, startDateStr, string(attachmentsJSON),
		offer.CreatedAt, offer.UpdatedAt,
	).Scan(&createdOffer.ID, &createdOffer.CreatedAt, &createdOffer.UpdatedAt)

	if err != nil {
		r.logger.Errorf("Failed to create offer: %v", err)
		return nil, fmt.Errorf("failed to create offer: %w", err)
	}

	r.logger.Infof("Offer created successfully: ID=%d, RequestID=%d, EngineerID=%d, Price=%.2f",
		createdOffer.ID, createdOffer.RequestID, createdOffer.EngineerID, createdOffer.Price)
	return &createdOffer, nil
}

// GetByID retrieves an offer by ID
func (r *OfferRepository) GetByID(ctx context.Context, id int64) (*entities.Offer, error) {
	query := `
		SELECT id, request_id, engineer_id, price, description, status, estimated_duration, start_date, attachments, created_at, updated_at
		FROM offers 
		WHERE id = $1`

	var dbOffer offerDB
	err := r.db.GetContext(ctx, &dbOffer, query, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		r.logger.Errorf("Failed to get offer by ID %d: %v", id, err)
		return nil, fmt.Errorf("failed to get offer by ID: %w", err)
	}

	return r.convertToEntity(&dbOffer)
}

// Update updates an existing offer
func (r *OfferRepository) Update(ctx context.Context, offer *entities.Offer) (*entities.Offer, error) {
	query := `
		UPDATE offers 
		SET request_id = $2, engineer_id = $3, price = $4, description = $5, status = $6, 
		    estimated_duration = $7, start_date = $8, attachments = $9, updated_at = $10
		WHERE id = $1
		RETURNING created_at, updated_at`

	// Convert attachments to JSON
	attachmentsJSON, err := json.Marshal(offer.Attachments)
	if err != nil {
		r.logger.Errorf("Failed to marshal attachments: %v", err)
		return nil, fmt.Errorf("failed to marshal attachments: %w", err)
	}

	// Convert start date to string if present
	var startDateStr *string
	if offer.StartDate != nil {
		str := offer.StartDate.Format(time.RFC3339)
		startDateStr = &str
	}

	err = r.db.QueryRowContext(ctx, query,
		offer.ID, offer.RequestID, offer.EngineerID, offer.Price, offer.Description,
		offer.Status, offer.EstimatedDuration, startDateStr, string(attachmentsJSON),
		offer.UpdatedAt,
	).Scan(&offer.CreatedAt, &offer.UpdatedAt)

	if err != nil {
		r.logger.Errorf("Failed to update offer %d: %v", offer.ID, err)
		return nil, fmt.Errorf("failed to update offer: %w", err)
	}

	r.logger.Infof("Offer updated successfully: ID=%d", offer.ID)
	return offer, nil
}

// Delete deletes an offer by ID
func (r *OfferRepository) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM offers WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		r.logger.Errorf("Failed to delete offer %d: %v", id, err)
		return fmt.Errorf("failed to delete offer: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("offer with ID %d not found", id)
	}

	r.logger.Infof("Offer deleted successfully: ID=%d", id)
	return nil
}

// UpdateStatus updates only the status of an offer
func (r *OfferRepository) UpdateStatus(ctx context.Context, id int64, status entities.OfferStatus) error {
	query := `UPDATE offers SET status = $2, updated_at = $3 WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id, status, time.Now())
	if err != nil {
		r.logger.Errorf("Failed to update offer status %d: %v", id, err)
		return fmt.Errorf("failed to update offer status: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("offer with ID %d not found", id)
	}

	r.logger.Infof("Offer status updated successfully: ID=%d, Status=%s", id, status)
	return nil
}

// List retrieves offers with filtering and pagination
func (r *OfferRepository) List(ctx context.Context, filter entities.OfferFilter) ([]*entities.Offer, error) {
	query := `
		SELECT id, request_id, engineer_id, price, description, status, estimated_duration, start_date, attachments, created_at, updated_at
		FROM offers
		WHERE 1=1`

	args := []interface{}{}
	argIndex := 1

	// Apply filters
	if filter.RequestID != nil {
		query += fmt.Sprintf(" AND request_id = $%d", argIndex)
		args = append(args, *filter.RequestID)
		argIndex++
	}

	if filter.EngineerID != nil {
		query += fmt.Sprintf(" AND engineer_id = $%d", argIndex)
		args = append(args, *filter.EngineerID)
		argIndex++
	}

	if filter.Status != nil {
		query += fmt.Sprintf(" AND status = $%d", argIndex)
		args = append(args, string(*filter.Status))
		argIndex++
	}

	if filter.PriceMin != nil {
		query += fmt.Sprintf(" AND price >= $%d", argIndex)
		args = append(args, *filter.PriceMin)
		argIndex++
	}

	if filter.PriceMax != nil {
		query += fmt.Sprintf(" AND price <= $%d", argIndex)
		args = append(args, *filter.PriceMax)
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

	var dbOffers []offerDB
	err := r.db.SelectContext(ctx, &dbOffers, query, args...)
	if err != nil {
		r.logger.Errorf("Failed to list offers: %v", err)
		return nil, fmt.Errorf("failed to list offers: %w", err)
	}

	offers := make([]*entities.Offer, len(dbOffers))
	for i, dbOffer := range dbOffers {
		offer, err := r.convertToEntity(&dbOffer)
		if err != nil {
			r.logger.Errorf("Failed to convert offer %d: %v", dbOffer.ID, err)
			continue
		}
		offers[i] = offer
	}

	return offers, nil
}

// Count counts offers with filtering
func (r *OfferRepository) Count(ctx context.Context, filter entities.OfferFilter) (int64, error) {
	query := `SELECT COUNT(*) FROM offers WHERE 1=1`

	args := []interface{}{}
	argIndex := 1

	// Apply same filters as List method
	if filter.RequestID != nil {
		query += fmt.Sprintf(" AND request_id = $%d", argIndex)
		args = append(args, *filter.RequestID)
		argIndex++
	}

	if filter.EngineerID != nil {
		query += fmt.Sprintf(" AND engineer_id = $%d", argIndex)
		args = append(args, *filter.EngineerID)
		argIndex++
	}

	if filter.Status != nil {
		query += fmt.Sprintf(" AND status = $%d", argIndex)
		args = append(args, string(*filter.Status))
		argIndex++
	}

	if filter.PriceMin != nil {
		query += fmt.Sprintf(" AND price >= $%d", argIndex)
		args = append(args, *filter.PriceMin)
		argIndex++
	}

	if filter.PriceMax != nil {
		query += fmt.Sprintf(" AND price <= $%d", argIndex)
		args = append(args, *filter.PriceMax)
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
	}

	var count int64
	err := r.db.GetContext(ctx, &count, query, args...)
	if err != nil {
		r.logger.Errorf("Failed to count offers: %v", err)
		return 0, fmt.Errorf("failed to count offers: %w", err)
	}

	return count, nil
}

// GetByStatus retrieves offers by status with pagination
func (r *OfferRepository) GetByStatus(ctx context.Context, status entities.OfferStatus, limit, offset int64) ([]*entities.Offer, error) {
	query := `
		SELECT id, request_id, engineer_id, price, description, status, estimated_duration, start_date, attachments, created_at, updated_at
		FROM offers
		WHERE status = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3`

	var dbOffers []offerDB
	err := r.db.SelectContext(ctx, &dbOffers, query, status, limit, offset)
	if err != nil {
		r.logger.Errorf("Failed to get offers by status %s: %v", status, err)
		return nil, fmt.Errorf("failed to get offers by status: %w", err)
	}

	offers := make([]*entities.Offer, len(dbOffers))
	for i, dbOffer := range dbOffers {
		offer, err := r.convertToEntity(&dbOffer)
		if err != nil {
			r.logger.Errorf("Failed to convert offer %d: %v", dbOffer.ID, err)
			continue
		}
		offers[i] = offer
	}

	return offers, nil
}

// GetByRequestID retrieves offers for a specific request
func (r *OfferRepository) GetByRequestID(ctx context.Context, requestID int64, limit, offset int64) ([]*entities.Offer, error) {
	query := `
		SELECT id, request_id, engineer_id, price, description, status, estimated_duration, start_date, attachments, created_at, updated_at
		FROM offers
		WHERE request_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3`

	var dbOffers []offerDB
	err := r.db.SelectContext(ctx, &dbOffers, query, requestID, limit, offset)
	if err != nil {
		r.logger.Errorf("Failed to get offers by request ID %d: %v", requestID, err)
		return nil, fmt.Errorf("failed to get offers by request ID: %w", err)
	}

	offers := make([]*entities.Offer, len(dbOffers))
	for i, dbOffer := range dbOffers {
		offer, err := r.convertToEntity(&dbOffer)
		if err != nil {
			r.logger.Errorf("Failed to convert offer %d: %v", dbOffer.ID, err)
			continue
		}
		offers[i] = offer
	}

	return offers, nil
}

// offerWithDetailsDB represents offer data with related request and machine details
type offerWithDetailsDB struct {
	offerDB
	// Request details
	RequestTitle    string  `db:"request_title"`
	RequestStatus   string  `db:"request_status"`
	RequestLocation string  `db:"request_location"`
	RequestBudget   *string `db:"request_budget"`
	RequestDeadline *string `db:"request_deadline"`
	// Machine details
	MachineManufacturer string `db:"machine_manufacturer"`
	MachineModel        string `db:"machine_model"`
	MachineCountry      string `db:"machine_country"`
}

// GetByEngineerID retrieves offers by a specific engineer
func (r *OfferRepository) GetByEngineerID(ctx context.Context, engineerID int64, limit, offset int64) ([]*entities.Offer, error) {
	query := `
		SELECT id, request_id, engineer_id, price, description, status, estimated_duration, start_date, attachments, created_at, updated_at
		FROM offers
		WHERE engineer_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3`

	var dbOffers []offerDB
	err := r.db.SelectContext(ctx, &dbOffers, query, engineerID, limit, offset)
	if err != nil {
		r.logger.Errorf("Failed to get offers by engineer ID %d: %v", engineerID, err)
		return nil, fmt.Errorf("failed to get offers by engineer ID: %w", err)
	}

	offers := make([]*entities.Offer, len(dbOffers))
	for i, dbOffer := range dbOffers {
		offer, err := r.convertToEntity(&dbOffer)
		if err != nil {
			r.logger.Errorf("Failed to convert offer %d: %v", dbOffer.ID, err)
			continue
		}
		offers[i] = offer
	}

	return offers, nil
}

// GetByEngineerIDWithDetails retrieves offers by a specific engineer with request and machine details
func (r *OfferRepository) GetByEngineerIDWithDetails(ctx context.Context, engineerID int64, limit, offset int64) ([]*entities.Offer, error) {
	query := `
		SELECT
			o.id, o.request_id, o.engineer_id, o.price, o.description, o.status,
			o.estimated_duration, o.start_date, o.attachments, o.created_at, o.updated_at,
			r.title as request_title, r.status as request_status, r.location as request_location,
			r.budget as request_budget, r.deadline as request_deadline,
			m.manufacturer as machine_manufacturer, m.model as machine_model, m.country as machine_country
		FROM offers o
		JOIN requests r ON o.request_id = r.id
		JOIN machines m ON r.machine_id = m.id
		WHERE o.engineer_id = $1
		ORDER BY o.created_at DESC
		LIMIT $2 OFFSET $3`

	var dbOffers []offerWithDetailsDB
	err := r.db.SelectContext(ctx, &dbOffers, query, engineerID, limit, offset)
	if err != nil {
		r.logger.Errorf("Failed to get offers with details by engineer ID %d: %v", engineerID, err)
		return nil, fmt.Errorf("failed to get offers with details by engineer ID: %w", err)
	}

	offers := make([]*entities.Offer, len(dbOffers))
	for i, dbOffer := range dbOffers {
		offer, err := r.convertToEntityWithDetails(&dbOffer)
		if err != nil {
			r.logger.Errorf("Failed to convert offer with details %d: %v", dbOffer.ID, err)
			continue
		}
		offers[i] = offer
	}

	return offers, nil
}

// GetPendingOffersForRequest retrieves all pending offers for a request
func (r *OfferRepository) GetPendingOffersForRequest(ctx context.Context, requestID int64) ([]*entities.Offer, error) {
	query := `
		SELECT id, request_id, engineer_id, price, description, status, estimated_duration, start_date, attachments, created_at, updated_at
		FROM offers
		WHERE request_id = $1 AND status = 'pending'
		ORDER BY created_at ASC`

	var dbOffers []offerDB
	err := r.db.SelectContext(ctx, &dbOffers, query, requestID)
	if err != nil {
		r.logger.Errorf("Failed to get pending offers for request %d: %v", requestID, err)
		return nil, fmt.Errorf("failed to get pending offers for request: %w", err)
	}

	offers := make([]*entities.Offer, len(dbOffers))
	for i, dbOffer := range dbOffers {
		offer, err := r.convertToEntity(&dbOffer)
		if err != nil {
			r.logger.Errorf("Failed to convert offer %d: %v", dbOffer.ID, err)
			continue
		}
		offers[i] = offer
	}

	return offers, nil
}

// GetAcceptedOfferForRequest retrieves the accepted offer for a request
func (r *OfferRepository) GetAcceptedOfferForRequest(ctx context.Context, requestID int64) (*entities.Offer, error) {
	query := `
		SELECT id, request_id, engineer_id, price, description, status, estimated_duration, start_date, attachments, created_at, updated_at
		FROM offers
		WHERE request_id = $1 AND status = 'accepted'
		LIMIT 1`

	var dbOffer offerDB
	err := r.db.GetContext(ctx, &dbOffer, query, requestID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		r.logger.Errorf("Failed to get accepted offer for request %d: %v", requestID, err)
		return nil, fmt.Errorf("failed to get accepted offer for request: %w", err)
	}

	return r.convertToEntity(&dbOffer)
}

// RejectAllOtherOffers rejects all other offers for a request when one is accepted
func (r *OfferRepository) RejectAllOtherOffers(ctx context.Context, requestID int64, acceptedOfferID int64) error {
	query := `
		UPDATE offers
		SET status = 'rejected', updated_at = $3
		WHERE request_id = $1 AND id != $2 AND status = 'pending'`

	result, err := r.db.ExecContext(ctx, query, requestID, acceptedOfferID, time.Now())
	if err != nil {
		r.logger.Errorf("Failed to reject other offers for request %d: %v", requestID, err)
		return fmt.Errorf("failed to reject other offers: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	r.logger.Infof("Rejected %d other offers for request %d", rowsAffected, requestID)
	return nil
}

// GetOfferStats retrieves offer statistics for an engineer or overall
func (r *OfferRepository) GetOfferStats(ctx context.Context, engineerID *int64) (map[entities.OfferStatus]int64, error) {
	query := `
		SELECT status, COUNT(*) as count
		FROM offers`

	args := []interface{}{}
	if engineerID != nil {
		query += " WHERE engineer_id = $1"
		args = append(args, *engineerID)
	}

	query += " GROUP BY status"

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		r.logger.Errorf("Failed to get offer stats: %v", err)
		return nil, fmt.Errorf("failed to get offer stats: %w", err)
	}
	defer rows.Close()

	stats := make(map[entities.OfferStatus]int64)
	for rows.Next() {
		var status string
		var count int64
		if err := rows.Scan(&status, &count); err != nil {
			r.logger.Errorf("Failed to scan offer stats row: %v", err)
			continue
		}
		stats[entities.OfferStatus(status)] = count
	}

	return stats, nil
}

// GetAveragePriceByRequest calculates the average price of offers for a request
func (r *OfferRepository) GetAveragePriceByRequest(ctx context.Context, requestID int64) (float64, error) {
	query := `
		SELECT COALESCE(AVG(price), 0) as avg_price
		FROM offers
		WHERE request_id = $1 AND status != 'withdrawn'`

	var avgPrice float64
	err := r.db.GetContext(ctx, &avgPrice, query, requestID)
	if err != nil {
		r.logger.Errorf("Failed to get average price for request %d: %v", requestID, err)
		return 0, fmt.Errorf("failed to get average price: %w", err)
	}

	return avgPrice, nil
}
