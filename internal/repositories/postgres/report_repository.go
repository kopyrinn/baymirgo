package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/Olzzhas/baimir-go/internal/entities"
	"github.com/Olzzhas/baimir-go/pkg/logger"
)

// reportDB represents report data structure for database operations
type reportDB struct {
	ID          int64  `db:"id"`
	Name        string `db:"name"`
	Description string `db:"description"`
	Type        string `db:"type"`
	Status      string `db:"status"`
	Format      string `db:"format"`
	CreatedBy   int64  `db:"created_by"`
	Parameters  string `db:"parameters"`
	Query       string `db:"query"`
	FilePath    string `db:"file_path"`
	FileSize    int64  `db:"file_size"`
	RecordCount int64  `db:"record_count"`
	StartedAt   *string `db:"started_at"`
	CompletedAt *string `db:"completed_at"`
	ErrorMsg    string `db:"error_msg"`
	ExpiresAt   *string `db:"expires_at"`
	CreatedAt   string `db:"created_at"`
	UpdatedAt   string `db:"updated_at"`
}

// ReportRepository implements entities.ReportRepository for PostgreSQL
type ReportRepository struct {
	db     *sqlx.DB
	logger *logger.Logger
}

// NewReportRepository creates a new PostgreSQL report repository
func NewReportRepository(db *sqlx.DB, logger *logger.Logger) *ReportRepository {
	return &ReportRepository{
		db:     db,
		logger: logger,
	}
}

// convertToEntity converts reportDB to entities.Report
func (r *ReportRepository) convertToEntity(dbReport *reportDB) (*entities.Report, error) {
	// Parse timestamps
	createdAt, _ := time.Parse(time.RFC3339, dbReport.CreatedAt)
	updatedAt, _ := time.Parse(time.RFC3339, dbReport.UpdatedAt)
	
	var startedAt *time.Time
	if dbReport.StartedAt != nil {
		if t, err := time.Parse(time.RFC3339, *dbReport.StartedAt); err == nil {
			startedAt = &t
		}
	}
	
	var completedAt *time.Time
	if dbReport.CompletedAt != nil {
		if t, err := time.Parse(time.RFC3339, *dbReport.CompletedAt); err == nil {
			completedAt = &t
		}
	}
	
	var expiresAt *time.Time
	if dbReport.ExpiresAt != nil {
		if t, err := time.Parse(time.RFC3339, *dbReport.ExpiresAt); err == nil {
			expiresAt = &t
		}
	}

	return &entities.Report{
		ID:          dbReport.ID,
		Name:        dbReport.Name,
		Description: dbReport.Description,
		Type:        entities.ReportType(dbReport.Type),
		Status:      entities.ReportStatus(dbReport.Status),
		Format:      entities.ReportFormat(dbReport.Format),
		CreatedBy:   dbReport.CreatedBy,
		Parameters:  dbReport.Parameters,
		Query:       dbReport.Query,
		FilePath:    dbReport.FilePath,
		FileSize:    dbReport.FileSize,
		RecordCount: dbReport.RecordCount,
		StartedAt:   startedAt,
		CompletedAt: completedAt,
		ErrorMsg:    dbReport.ErrorMsg,
		ExpiresAt:   expiresAt,
		CreatedAt:   createdAt,
		UpdatedAt:   updatedAt,
	}, nil
}

// Create creates a new report record
func (r *ReportRepository) Create(ctx context.Context, report *entities.Report) (*entities.Report, error) {
	query := `
		INSERT INTO reports (
			name, description, type, status, format, created_by, parameters, query,
			file_path, file_size, record_count, started_at, completed_at, error_msg,
			expires_at, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17)
		RETURNING id, created_at, updated_at`

	var createdReport entities.Report = *report
	
	var startedAtStr *string
	if report.StartedAt != nil {
		str := report.StartedAt.Format(time.RFC3339)
		startedAtStr = &str
	}
	
	var completedAtStr *string
	if report.CompletedAt != nil {
		str := report.CompletedAt.Format(time.RFC3339)
		completedAtStr = &str
	}
	
	var expiresAtStr *string
	if report.ExpiresAt != nil {
		str := report.ExpiresAt.Format(time.RFC3339)
		expiresAtStr = &str
	}

	err := r.db.QueryRowContext(ctx, query,
		report.Name, report.Description, string(report.Type), string(report.Status),
		string(report.Format), report.CreatedBy, report.Parameters, report.Query,
		report.FilePath, report.FileSize, report.RecordCount, startedAtStr,
		completedAtStr, report.ErrorMsg, expiresAtStr,
		report.CreatedAt.Format(time.RFC3339), report.UpdatedAt.Format(time.RFC3339),
	).Scan(&createdReport.ID, &createdReport.CreatedAt, &createdReport.UpdatedAt)

	if err != nil {
		r.logger.Errorf("Failed to create report: %v", err)
		return nil, fmt.Errorf("failed to create report: %w", err)
	}

	r.logger.Infof("Report created successfully: ID=%d, Name=%s, Type=%s", 
		createdReport.ID, createdReport.Name, createdReport.Type)
	return &createdReport, nil
}

// GetByID retrieves a report record by ID
func (r *ReportRepository) GetByID(ctx context.Context, id int64) (*entities.Report, error) {
	query := `
		SELECT id, name, description, type, status, format, created_by, parameters,
		       query, file_path, file_size, record_count, started_at, completed_at,
		       error_msg, expires_at, created_at, updated_at
		FROM reports 
		WHERE id = $1`

	var dbReport reportDB
	err := r.db.GetContext(ctx, &dbReport, query, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		r.logger.Errorf("Failed to get report by ID %d: %v", id, err)
		return nil, fmt.Errorf("failed to get report by ID: %w", err)
	}

	return r.convertToEntity(&dbReport)
}

// Update updates an existing report record
func (r *ReportRepository) Update(ctx context.Context, report *entities.Report) (*entities.Report, error) {
	query := `
		UPDATE reports 
		SET name = $2, description = $3, type = $4, status = $5, format = $6,
		    created_by = $7, parameters = $8, query = $9, file_path = $10,
		    file_size = $11, record_count = $12, started_at = $13, completed_at = $14,
		    error_msg = $15, expires_at = $16, updated_at = $17
		WHERE id = $1
		RETURNING created_at, updated_at`

	var startedAtStr *string
	if report.StartedAt != nil {
		str := report.StartedAt.Format(time.RFC3339)
		startedAtStr = &str
	}
	
	var completedAtStr *string
	if report.CompletedAt != nil {
		str := report.CompletedAt.Format(time.RFC3339)
		completedAtStr = &str
	}
	
	var expiresAtStr *string
	if report.ExpiresAt != nil {
		str := report.ExpiresAt.Format(time.RFC3339)
		expiresAtStr = &str
	}

	err := r.db.QueryRowContext(ctx, query,
		report.ID, report.Name, report.Description, string(report.Type),
		string(report.Status), string(report.Format), report.CreatedBy,
		report.Parameters, report.Query, report.FilePath, report.FileSize,
		report.RecordCount, startedAtStr, completedAtStr, report.ErrorMsg,
		expiresAtStr, report.UpdatedAt.Format(time.RFC3339),
	).Scan(&report.CreatedAt, &report.UpdatedAt)

	if err != nil {
		r.logger.Errorf("Failed to update report %d: %v", report.ID, err)
		return nil, fmt.Errorf("failed to update report: %w", err)
	}

	r.logger.Infof("Report updated successfully: ID=%d", report.ID)
	return report, nil
}

// Delete deletes a report record by ID
func (r *ReportRepository) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM reports WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		r.logger.Errorf("Failed to delete report %d: %v", id, err)
		return fmt.Errorf("failed to delete report: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("report with ID %d not found", id)
	}

	r.logger.Infof("Report deleted successfully: ID=%d", id)
	return nil
}

// GetByUser retrieves reports for a specific user
func (r *ReportRepository) GetByUser(ctx context.Context, userID int64, limit, offset int64) ([]*entities.Report, error) {
	query := `
		SELECT id, name, description, type, status, format, created_by, parameters,
		       query, file_path, file_size, record_count, started_at, completed_at,
		       error_msg, expires_at, created_at, updated_at
		FROM reports 
		WHERE created_by = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3`

	var dbReports []reportDB
	err := r.db.SelectContext(ctx, &dbReports, query, userID, limit, offset)
	if err != nil {
		r.logger.Errorf("Failed to get reports by user %d: %v", userID, err)
		return nil, fmt.Errorf("failed to get reports by user: %w", err)
	}

	reports := make([]*entities.Report, len(dbReports))
	for i, dbReport := range dbReports {
		report, err := r.convertToEntity(&dbReport)
		if err != nil {
			r.logger.Errorf("Failed to convert report %d: %v", dbReport.ID, err)
			continue
		}
		reports[i] = report
	}

	return reports, nil
}

// GetPendingReports retrieves pending reports for processing
func (r *ReportRepository) GetPendingReports(ctx context.Context, limit int64) ([]*entities.Report, error) {
	query := `
		SELECT id, name, description, type, status, format, created_by, parameters,
		       query, file_path, file_size, record_count, started_at, completed_at,
		       error_msg, expires_at, created_at, updated_at
		FROM reports 
		WHERE status = 'pending'
		ORDER BY created_at ASC
		LIMIT $1`

	var dbReports []reportDB
	err := r.db.SelectContext(ctx, &dbReports, query, limit)
	if err != nil {
		r.logger.Errorf("Failed to get pending reports: %v", err)
		return nil, fmt.Errorf("failed to get pending reports: %w", err)
	}

	reports := make([]*entities.Report, len(dbReports))
	for i, dbReport := range dbReports {
		report, err := r.convertToEntity(&dbReport)
		if err != nil {
			r.logger.Errorf("Failed to convert report %d: %v", dbReport.ID, err)
			continue
		}
		reports[i] = report
	}

	return reports, nil
}

// UpdateStatus updates the status of a report
func (r *ReportRepository) UpdateStatus(ctx context.Context, id int64, status entities.ReportStatus, errorMsg string) error {
	now := time.Now()
	var (
		query  string
		result sql.Result
		err    error
	)

	switch status {
	case entities.ReportStatusPending, entities.ReportStatusCancelled, entities.ReportStatusFailed:
		query = `
			UPDATE reports
			SET status = $2, error_msg = $3, file_path = '', file_size = 0, record_count = 0,
			    started_at = NULL, completed_at = NULL, updated_at = $4
			WHERE id = $1`
		result, err = r.db.ExecContext(ctx, query, id, string(status), errorMsg, now.Format(time.RFC3339))
	case entities.ReportStatusProcessing:
		query = `
			UPDATE reports
			SET status = $2, error_msg = $3, completed_at = NULL,
			    started_at = COALESCE(started_at, $4), updated_at = $5
			WHERE id = $1`
		result, err = r.db.ExecContext(ctx, query, id, string(status), errorMsg, now.Format(time.RFC3339), now.Format(time.RFC3339))
	case entities.ReportStatusCompleted:
		return fmt.Errorf("use MarkAsCompleted to complete reports")
	default:
		return fmt.Errorf("unsupported report status: %s", status)
	}

	if err != nil {
		r.logger.Errorf("Failed to update report status %d: %v", id, err)
		return fmt.Errorf("failed to update report status: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("report with ID %d not found", id)
	}

	r.logger.Infof("Report status updated: ID=%d, Status=%s", id, status)
	return nil
}

// MarkAsStarted marks a report as started processing
func (r *ReportRepository) MarkAsStarted(ctx context.Context, id int64) error {
	query := `
		UPDATE reports
		SET status = 'processing', started_at = $2, updated_at = $3
		WHERE id = $1`

	now := time.Now()
	result, err := r.db.ExecContext(ctx, query, id, now.Format(time.RFC3339), now.Format(time.RFC3339))
	if err != nil {
		r.logger.Errorf("Failed to mark report as started %d: %v", id, err)
		return fmt.Errorf("failed to mark report as started: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("report with ID %d not found", id)
	}

	r.logger.Infof("Report marked as started: ID=%d", id)
	return nil
}

// MarkAsCompleted marks a report as completed
func (r *ReportRepository) MarkAsCompleted(ctx context.Context, id int64, filePath string, fileSize, recordCount int64) error {
	query := `
		UPDATE reports
		SET status = 'completed', file_path = $2, file_size = $3, record_count = $4,
		    completed_at = $5, updated_at = $6, error_msg = ''
		WHERE id = $1`

	now := time.Now()
	result, err := r.db.ExecContext(ctx, query, id, filePath, fileSize, recordCount,
		now.Format(time.RFC3339), now.Format(time.RFC3339))
	if err != nil {
		r.logger.Errorf("Failed to mark report as completed %d: %v", id, err)
		return fmt.Errorf("failed to mark report as completed: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("report with ID %d not found", id)
	}

	r.logger.Infof("Report marked as completed: ID=%d, Records=%d, Size=%d", id, recordCount, fileSize)
	return nil
}

// MarkAsFailed marks a report as failed
func (r *ReportRepository) MarkAsFailed(ctx context.Context, id int64, errorMsg string) error {
	query := `
		UPDATE reports
		SET status = 'failed', error_msg = $2, file_path = '', file_size = 0, record_count = 0,
		    started_at = NULL, completed_at = NULL, updated_at = $3
		WHERE id = $1`

	now := time.Now()
	result, err := r.db.ExecContext(ctx, query, id, errorMsg, now.Format(time.RFC3339))
	if err != nil {
		r.logger.Errorf("Failed to mark report as failed %d: %v", id, err)
		return fmt.Errorf("failed to mark report as failed: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("report with ID %d not found", id)
	}

	r.logger.Infof("Report marked as failed: ID=%d, Error=%s", id, errorMsg)
	return nil
}

// List retrieves report records with filtering and pagination
func (r *ReportRepository) List(ctx context.Context, filter entities.ReportFilter) ([]*entities.Report, error) {
	query := `
		SELECT id, name, description, type, status, format, created_by, parameters,
		       query, file_path, file_size, record_count, started_at, completed_at,
		       error_msg, expires_at, created_at, updated_at
		FROM reports
		WHERE 1=1`

	args := []interface{}{}
	argIndex := 1

	// Apply filters
	if filter.CreatedBy != nil {
		query += fmt.Sprintf(" AND created_by = $%d", argIndex)
		args = append(args, *filter.CreatedBy)
		argIndex++
	}

	if filter.Type != nil {
		query += fmt.Sprintf(" AND type = $%d", argIndex)
		args = append(args, string(*filter.Type))
		argIndex++
	}

	if filter.Status != nil {
		query += fmt.Sprintf(" AND status = $%d", argIndex)
		args = append(args, string(*filter.Status))
		argIndex++
	}

	if filter.Format != nil {
		query += fmt.Sprintf(" AND format = $%d", argIndex)
		args = append(args, string(*filter.Format))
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

	if filter.Search != "" {
		query += fmt.Sprintf(" AND (name ILIKE $%d OR description ILIKE $%d)", argIndex, argIndex+1)
		searchTerm := "%" + filter.Search + "%"
		args = append(args, searchTerm, searchTerm)
		argIndex += 2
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

	var dbReports []reportDB
	err := r.db.SelectContext(ctx, &dbReports, query, args...)
	if err != nil {
		r.logger.Errorf("Failed to list reports: %v", err)
		return nil, fmt.Errorf("failed to list reports: %w", err)
	}

	reports := make([]*entities.Report, len(dbReports))
	for i, dbReport := range dbReports {
		report, err := r.convertToEntity(&dbReport)
		if err != nil {
			r.logger.Errorf("Failed to convert report %d: %v", dbReport.ID, err)
			continue
		}
		reports[i] = report
	}

	return reports, nil
}

// Count counts report records with filtering
func (r *ReportRepository) Count(ctx context.Context, filter entities.ReportFilter) (int64, error) {
	query := `SELECT COUNT(*) FROM reports WHERE 1=1`

	args := []interface{}{}
	argIndex := 1

	// Apply same filters as List method
	if filter.CreatedBy != nil {
		query += fmt.Sprintf(" AND created_by = $%d", argIndex)
		args = append(args, *filter.CreatedBy)
		argIndex++
	}

	if filter.Type != nil {
		query += fmt.Sprintf(" AND type = $%d", argIndex)
		args = append(args, string(*filter.Type))
		argIndex++
	}

	if filter.Status != nil {
		query += fmt.Sprintf(" AND status = $%d", argIndex)
		args = append(args, string(*filter.Status))
		argIndex++
	}

	if filter.Format != nil {
		query += fmt.Sprintf(" AND format = $%d", argIndex)
		args = append(args, string(*filter.Format))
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

	if filter.Search != "" {
		query += fmt.Sprintf(" AND (name ILIKE $%d OR description ILIKE $%d)", argIndex, argIndex+1)
		searchTerm := "%" + filter.Search + "%"
		args = append(args, searchTerm, searchTerm)
	}

	var count int64
	err := r.db.GetContext(ctx, &count, query, args...)
	if err != nil {
		r.logger.Errorf("Failed to count reports: %v", err)
		return 0, fmt.Errorf("failed to count reports: %w", err)
	}

	return count, nil
}

// DeleteExpired deletes expired reports
func (r *ReportRepository) DeleteExpired(ctx context.Context) (int64, error) {
	query := `DELETE FROM reports WHERE expires_at IS NOT NULL AND expires_at < NOW()`

	result, err := r.db.ExecContext(ctx, query)
	if err != nil {
		r.logger.Errorf("Failed to delete expired reports: %v", err)
		return 0, fmt.Errorf("failed to delete expired reports: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected > 0 {
		r.logger.Infof("Deleted %d expired reports", rowsAffected)
	}

	return rowsAffected, nil
}

// DeleteOldReports deletes reports older than specified time
func (r *ReportRepository) DeleteOldReports(ctx context.Context, olderThan time.Time) (int64, error) {
	query := `DELETE FROM reports WHERE created_at < $1`

	result, err := r.db.ExecContext(ctx, query, olderThan.Format(time.RFC3339))
	if err != nil {
		r.logger.Errorf("Failed to delete old reports: %v", err)
		return 0, fmt.Errorf("failed to delete old reports: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected > 0 {
		r.logger.Infof("Deleted %d old reports", rowsAffected)
	}

	return rowsAffected, nil
}

// GetReportStats gets report statistics
func (r *ReportRepository) GetReportStats(ctx context.Context, userID *int64) (map[string]interface{}, error) {
	query := `
		SELECT
			COUNT(*) as total_reports,
			COUNT(CASE WHEN status = 'pending' THEN 1 END) as pending_reports,
			COUNT(CASE WHEN status = 'processing' THEN 1 END) as processing_reports,
			COUNT(CASE WHEN status = 'completed' THEN 1 END) as completed_reports,
			COUNT(CASE WHEN status = 'failed' THEN 1 END) as failed_reports,
			COUNT(CASE WHEN status = 'cancelled' THEN 1 END) as cancelled_reports,
			COUNT(CASE WHEN type = 'requests' THEN 1 END) as request_reports,
			COUNT(CASE WHEN type = 'offers' THEN 1 END) as offer_reports,
			COUNT(CASE WHEN type = 'repairs' THEN 1 END) as repair_reports,
			COUNT(CASE WHEN type = 'machines' THEN 1 END) as machine_reports,
			COUNT(CASE WHEN type = 'users' THEN 1 END) as user_reports,
			COUNT(CASE WHEN type = 'revenue' THEN 1 END) as revenue_reports,
			COUNT(CASE WHEN type = 'performance' THEN 1 END) as performance_reports,
			COUNT(CASE WHEN type = 'custom' THEN 1 END) as custom_reports,
			COUNT(CASE WHEN format = 'json' THEN 1 END) as json_reports,
			COUNT(CASE WHEN format = 'csv' THEN 1 END) as csv_reports,
			COUNT(CASE WHEN format = 'pdf' THEN 1 END) as pdf_reports,
			COUNT(CASE WHEN format = 'xlsx' THEN 1 END) as xlsx_reports,
			COALESCE(SUM(file_size), 0) as total_file_size,
			COALESCE(SUM(record_count), 0) as total_records,
			COALESCE(AVG(EXTRACT(EPOCH FROM (completed_at - started_at))), 0) as avg_generation_time
		FROM reports
		WHERE 1=1`

	args := []interface{}{}
	if userID != nil {
		query += " AND created_by = $1"
		args = append(args, *userID)
	}

	var stats struct {
		TotalReports        int64   `db:"total_reports"`
		PendingReports      int64   `db:"pending_reports"`
		ProcessingReports   int64   `db:"processing_reports"`
		CompletedReports    int64   `db:"completed_reports"`
		FailedReports       int64   `db:"failed_reports"`
		CancelledReports    int64   `db:"cancelled_reports"`
		RequestReports      int64   `db:"request_reports"`
		OfferReports        int64   `db:"offer_reports"`
		RepairReports       int64   `db:"repair_reports"`
		MachineReports      int64   `db:"machine_reports"`
		UserReports         int64   `db:"user_reports"`
		RevenueReports      int64   `db:"revenue_reports"`
		PerformanceReports  int64   `db:"performance_reports"`
		CustomReports       int64   `db:"custom_reports"`
		JSONReports         int64   `db:"json_reports"`
		CSVReports          int64   `db:"csv_reports"`
		PDFReports          int64   `db:"pdf_reports"`
		XLSXReports         int64   `db:"xlsx_reports"`
		TotalFileSize       int64   `db:"total_file_size"`
		TotalRecords        int64   `db:"total_records"`
		AvgGenerationTime   float64 `db:"avg_generation_time"`
	}

	err := r.db.GetContext(ctx, &stats, query, args...)
	if err != nil {
		r.logger.Errorf("Failed to get report stats: %v", err)
		return nil, fmt.Errorf("failed to get report stats: %w", err)
	}

	result := map[string]interface{}{
		"total_reports":        stats.TotalReports,
		"pending_reports":      stats.PendingReports,
		"processing_reports":   stats.ProcessingReports,
		"completed_reports":    stats.CompletedReports,
		"failed_reports":       stats.FailedReports,
		"cancelled_reports":    stats.CancelledReports,
		"request_reports":      stats.RequestReports,
		"offer_reports":        stats.OfferReports,
		"repair_reports":       stats.RepairReports,
		"machine_reports":      stats.MachineReports,
		"user_reports":         stats.UserReports,
		"revenue_reports":      stats.RevenueReports,
		"performance_reports":  stats.PerformanceReports,
		"custom_reports":       stats.CustomReports,
		"json_reports":         stats.JSONReports,
		"csv_reports":          stats.CSVReports,
		"pdf_reports":          stats.PDFReports,
		"xlsx_reports":         stats.XLSXReports,
		"total_file_size":      stats.TotalFileSize,
		"total_records":        stats.TotalRecords,
		"avg_generation_time":  stats.AvgGenerationTime,
	}

	return result, nil
}
