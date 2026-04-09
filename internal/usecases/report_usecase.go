package usecases

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Olzzhas/baimir-go/internal/entities"
	"github.com/Olzzhas/baimir-go/pkg/logger"
	"github.com/jmoiron/sqlx"
)

const generatedReportsDir = "generated_reports"

// ReportUseCaseImpl implements ReportUseCase
type ReportUseCaseImpl struct {
	reportRepo entities.ReportRepository
	userRepo   entities.UserRepository
	db         *sqlx.DB
	logger     *logger.Logger
}

// NewReportUseCase creates a new report use case
func NewReportUseCase(reportRepo entities.ReportRepository, userRepo entities.UserRepository, db *sqlx.DB, logger *logger.Logger) *ReportUseCaseImpl {
	return &ReportUseCaseImpl{
		reportRepo: reportRepo,
		userRepo:   userRepo,
		db:         db,
		logger:     logger,
	}
}

// canAccessReport checks if user can access a report
func (uc *ReportUseCaseImpl) canAccessReport(report *entities.Report, userID int64, userRole string) bool {
	// Admin can access all reports
	if userRole == "admin" {
		return true
	}
	
	// Users can only access their own reports
	return report.CreatedBy == userID
}

// canCreateReport checks if user can create reports
func (uc *ReportUseCaseImpl) canCreateReport(userID int64, userRole string) bool {
	// All authenticated users can create reports
	return userID > 0
}

// CreateReport creates a new report
func (uc *ReportUseCaseImpl) CreateReport(ctx context.Context, report *entities.Report, userID int64, userRole string) (*entities.Report, error) {
	return uc.createReport(ctx, report, userID, userRole, false)
}

func (uc *ReportUseCaseImpl) createReport(ctx context.Context, report *entities.Report, userID int64, userRole string, allowPresetQuery bool) (*entities.Report, error) {
	// Check permissions
	if !uc.canCreateReport(userID, userRole) {
		return nil, fmt.Errorf("access denied: user cannot create reports")
	}

	// Set creator
	report.CreatedBy = userID

	// Set timestamps and defaults
	now := time.Now()
	report.CreatedAt = now
	report.UpdatedAt = now

	// Set default status if not provided
	if report.Status == "" {
		report.Status = entities.ReportStatusPending
	}

	// Set default format if not provided
	if report.Format == "" {
		report.Format = entities.ReportFormatJSON
	}

	// Set default parameters if not provided
	if report.Parameters == "" {
		report.Parameters = "{}"
	}

	if err := validateReportDefinition(report, userRole, allowPresetQuery); err != nil {
		return nil, err
	}

	// Set default error message
	report.ErrorMsg = ""

	// Validate report
	if err := report.Validate(); err != nil {
		return nil, fmt.Errorf("report validation failed: %w", err)
	}
	
	// Create report
	createdReport, err := uc.reportRepo.Create(ctx, report)
	if err != nil {
		return nil, fmt.Errorf("failed to create report: %w", err)
	}
	
	uc.logger.Infof("Report created successfully: ID=%d, Name=%s, Type=%s", 
		createdReport.ID, createdReport.Name, createdReport.Type)
	
	return createdReport, nil
}

// GetReport retrieves a report by ID
func (uc *ReportUseCaseImpl) GetReport(ctx context.Context, id int64, userID int64, userRole string) (*entities.Report, error) {
	report, err := uc.reportRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get report: %w", err)
	}
	
	if report == nil {
		return nil, fmt.Errorf("report not found")
	}
	
	// Check permissions
	if !uc.canAccessReport(report, userID, userRole) {
		return nil, fmt.Errorf("access denied: user cannot access this report")
	}
	
	return report, nil
}

// UpdateReport updates an existing report
func (uc *ReportUseCaseImpl) UpdateReport(ctx context.Context, report *entities.Report, userID int64, userRole string) (*entities.Report, error) {
	// Get existing report
	existingReport, err := uc.reportRepo.GetByID(ctx, report.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get existing report: %w", err)
	}
	
	if existingReport == nil {
		return nil, fmt.Errorf("report not found")
	}
	
	// Check permissions
	if !uc.canAccessReport(existingReport, userID, userRole) {
		return nil, fmt.Errorf("access denied: user cannot update this report")
	}
	
	// Only allow updates to pending reports
	if existingReport.Status != entities.ReportStatusPending {
		return nil, fmt.Errorf("cannot update report with status: %s", existingReport.Status)
	}

	// Preserve existing values unless the caller provided a concrete update.
	if strings.TrimSpace(report.Name) != "" {
		existingReport.Name = report.Name
	}
	if report.Description != "" {
		existingReport.Description = report.Description
	}
	if report.Type != "" {
		existingReport.Type = report.Type
	}
	if report.Format != "" {
		existingReport.Format = report.Format
	}
	if report.Parameters != "" {
		existingReport.Parameters = report.Parameters
	}
	if strings.TrimSpace(report.Query) != "" {
		if userRole != "admin" {
			return nil, fmt.Errorf("only admin can modify report query")
		}
		existingReport.Query = report.Query
	}
	if report.ExpiresAt != nil {
		existingReport.ExpiresAt = report.ExpiresAt
	}
	existingReport.UpdatedAt = time.Now()

	if err := validateReportDefinition(existingReport, userRole, true); err != nil {
		return nil, err
	}
	
	// Validate updated report
	if err := existingReport.Validate(); err != nil {
		return nil, fmt.Errorf("report validation failed: %w", err)
	}
	
	// Update report
	updatedReport, err := uc.reportRepo.Update(ctx, existingReport)
	if err != nil {
		return nil, fmt.Errorf("failed to update report: %w", err)
	}
	
	uc.logger.Infof("Report updated successfully: ID=%d", updatedReport.ID)
	return updatedReport, nil
}

// DeleteReport deletes a report
func (uc *ReportUseCaseImpl) DeleteReport(ctx context.Context, id int64, userID int64, userRole string) error {
	// Get existing report
	report, err := uc.reportRepo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get report: %w", err)
	}
	
	if report == nil {
		return fmt.Errorf("report not found")
	}
	
	// Check permissions
	if !uc.canAccessReport(report, userID, userRole) {
		return fmt.Errorf("access denied: user cannot delete this report")
	}
	
	// Delete report
	err = uc.reportRepo.Delete(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to delete report: %w", err)
	}
	
	uc.logger.Infof("Report deleted successfully: ID=%d", id)
	return nil
}

// ListReports lists reports with filtering and pagination
func (uc *ReportUseCaseImpl) ListReports(ctx context.Context, filter entities.ReportFilter, userID int64, userRole string) ([]*entities.Report, int64, error) {
	// Apply role-based filtering
	if userRole != "admin" {
		// Non-admin users can only see their own reports
		if filter.CreatedBy == nil {
			filter.CreatedBy = &userID
		} else if *filter.CreatedBy != userID {
			return nil, 0, fmt.Errorf("access denied: user cannot list other users' reports")
		}
	}
	
	// Get reports
	reports, err := uc.reportRepo.List(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list reports: %w", err)
	}
	
	// Get total count
	total, err := uc.reportRepo.Count(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count reports: %w", err)
	}
	
	return reports, total, nil
}

// GetUserReports gets reports for a specific user
func (uc *ReportUseCaseImpl) GetUserReports(ctx context.Context, targetUserID int64, userID int64, userRole string, limit, offset int64) ([]*entities.Report, error) {
	// Check permissions
	if userRole != "admin" && targetUserID != userID {
		return nil, fmt.Errorf("access denied: user cannot access other users' reports")
	}
	
	reports, err := uc.reportRepo.GetByUser(ctx, targetUserID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get user reports: %w", err)
	}
	
	return reports, nil
}

// GenerateReport starts report generation process
func (uc *ReportUseCaseImpl) GenerateReport(ctx context.Context, id int64, userID int64, userRole string) error {
	// Get report
	report, err := uc.reportRepo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get report: %w", err)
	}

	if report == nil {
		return fmt.Errorf("report not found")
	}

	// Check permissions
	if !uc.canAccessReport(report, userID, userRole) {
		return fmt.Errorf("access denied: user cannot generate this report")
	}

	// Only allow generation of pending reports
	if report.Status != entities.ReportStatusPending {
		return fmt.Errorf("cannot generate report with status: %s", report.Status)
	}

	// Mark as started
	err = uc.reportRepo.MarkAsStarted(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to mark report as started: %w", err)
	}

	uc.logger.Infof("Report generation started: ID=%d", id)

	rows, columns, err := uc.executeQuery(ctx, report.Query)
	if err != nil {
		uc.failReport(ctx, id, err)
		return fmt.Errorf("failed to execute report query: %w", err)
	}

	content, extension, err := uc.renderReportContent(report, columns, rows)
	if err != nil {
		uc.failReport(ctx, id, err)
		return fmt.Errorf("failed to render report: %w", err)
	}

	if err := os.MkdirAll(generatedReportsDir, 0755); err != nil {
		uc.failReport(ctx, id, err)
		return fmt.Errorf("failed to create reports directory: %w", err)
	}

	filePath := filepath.Join(generatedReportsDir, fmt.Sprintf("report_%d_%d.%s", report.ID, time.Now().Unix(), extension))
	if err := os.WriteFile(filePath, content, 0644); err != nil {
		uc.failReport(ctx, id, err)
		return fmt.Errorf("failed to save report file: %w", err)
	}

	if err := uc.reportRepo.MarkAsCompleted(ctx, id, filePath, int64(len(content)), int64(len(rows))); err != nil {
		uc.failReport(ctx, id, err)
		return fmt.Errorf("failed to mark report as completed: %w", err)
	}

	uc.logger.Infof("Report generated successfully: ID=%d, Records=%d, File=%s", id, len(rows), filePath)

	return nil
}

func (uc *ReportUseCaseImpl) executeQuery(ctx context.Context, query string) ([]map[string]interface{}, []string, error) {
	trimmedQuery := strings.TrimSpace(query)
	if trimmedQuery == "" {
		return nil, nil, fmt.Errorf("report query is empty")
	}

	if !isAllowedReportQuery(trimmedQuery) {
		return nil, nil, fmt.Errorf("only SELECT queries are allowed for report generation")
	}

	rows, err := uc.db.QueryxContext(ctx, query)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		return nil, nil, err
	}

	result := make([]map[string]interface{}, 0)
	for rows.Next() {
		rowData := make(map[string]interface{})
		if err := rows.MapScan(rowData); err != nil {
			return nil, nil, err
		}

		normalizedRow := make(map[string]interface{}, len(columns))
		for _, column := range columns {
			normalizedRow[column] = normalizeReportValue(rowData[column])
		}

		result = append(result, normalizedRow)
	}

	if err := rows.Err(); err != nil {
		return nil, nil, err
	}

	return result, columns, nil
}

func (uc *ReportUseCaseImpl) renderReportContent(report *entities.Report, columns []string, rows []map[string]interface{}) ([]byte, string, error) {
	switch report.Format {
	case entities.ReportFormatJSON:
		payload := map[string]interface{}{
			"report_id":     report.ID,
			"name":          report.Name,
			"type":          report.Type,
			"generated_at":  time.Now().UTC().Format(time.RFC3339),
			"record_count":  len(rows),
			"columns":       columns,
			"data":          rows,
			"parameters":    parseReportParameters(report.Parameters),
		}
		content, err := json.MarshalIndent(payload, "", "  ")
		return content, "json", err
	case entities.ReportFormatCSV:
		buffer := &bytes.Buffer{}
		writer := csv.NewWriter(buffer)

		if err := writer.Write(columns); err != nil {
			return nil, "", err
		}

		for _, row := range rows {
			record := make([]string, len(columns))
			for index, column := range columns {
				record[index] = reportValueToString(row[column])
			}

			if err := writer.Write(record); err != nil {
				return nil, "", err
			}
		}

		writer.Flush()
		if err := writer.Error(); err != nil {
			return nil, "", err
		}

		return buffer.Bytes(), "csv", nil
	default:
		return nil, "", fmt.Errorf("report format %s is not supported for server-side generation yet", report.Format)
	}
}

func (uc *ReportUseCaseImpl) failReport(ctx context.Context, reportID int64, generationErr error) {
	if err := uc.reportRepo.MarkAsFailed(ctx, reportID, generationErr.Error()); err != nil {
		uc.logger.Errorf("Failed to mark report %d as failed after generation error: %v", reportID, err)
	}
}

func normalizeReportValue(value interface{}) interface{} {
	switch typed := value.(type) {
	case nil:
		return nil
	case []byte:
		return string(typed)
	case time.Time:
		return typed.UTC().Format(time.RFC3339)
	case *time.Time:
		if typed == nil {
			return nil
		}
		return typed.UTC().Format(time.RFC3339)
	default:
		return typed
	}
}

func parseReportParameters(parameters string) interface{} {
	if strings.TrimSpace(parameters) == "" {
		return map[string]interface{}{}
	}

	var decoded interface{}
	if err := json.Unmarshal([]byte(parameters), &decoded); err != nil {
		return parameters
	}

	return decoded
}

func reportValueToString(value interface{}) string {
	if value == nil {
		return ""
	}

	switch typed := value.(type) {
	case string:
		return typed
	case fmt.Stringer:
		return typed.String()
	default:
		return fmt.Sprintf("%v", typed)
	}
}

func isAllowedReportQuery(query string) bool {
	trimmedQuery := strings.TrimSpace(query)
	if trimmedQuery == "" {
		return false
	}

	if strings.Contains(trimmedQuery, ";") || strings.Contains(trimmedQuery, "--") ||
		strings.Contains(trimmedQuery, "/*") || strings.Contains(trimmedQuery, "*/") {
		return false
	}

	normalizedQuery := strings.Join(strings.Fields(trimmedQuery), " ")
	upperQuery := strings.ToUpper(normalizedQuery)
	if !strings.HasPrefix(upperQuery, "SELECT") && !strings.HasPrefix(upperQuery, "WITH") {
		return false
	}

	paddedQuery := " " + upperQuery + " "
	disallowedKeywords := []string{
		" INSERT ",
		" UPDATE ",
		" DELETE ",
		" DROP ",
		" ALTER ",
		" CREATE ",
		" TRUNCATE ",
		" EXECUTE ",
		" CALL ",
		" GRANT ",
		" REVOKE ",
		" COPY ",
		" VACUUM ",
		" ANALYZE ",
		" REFRESH ",
		" MERGE ",
		" DO ",
	}

	for _, keyword := range disallowedKeywords {
		if strings.Contains(paddedQuery, keyword) {
			return false
		}
	}

	return true
}

func validateReportDefinition(report *entities.Report, userRole string, allowPresetQuery bool) error {
	if !isSupportedGeneratedReportFormat(report.Format) {
		return fmt.Errorf("report format %s is not supported for server-side generation yet", report.Format)
	}

	trimmedQuery := strings.TrimSpace(report.Query)
	if report.Type == entities.ReportTypeCustom {
		if userRole != "admin" {
			return fmt.Errorf("access denied: only admin can create or manage custom reports")
		}
		if trimmedQuery == "" {
			return fmt.Errorf("custom reports require a query")
		}
	}

	if trimmedQuery == "" {
		if !allowPresetQuery {
			return fmt.Errorf("report query is required; use a predefined report endpoint if you do not want to provide SQL")
		}
		return nil
	}

	if userRole != "admin" && !allowPresetQuery {
		return fmt.Errorf("custom SQL queries are admin-only; use predefined report endpoints instead")
	}

	if !isAllowedReportQuery(trimmedQuery) {
		return fmt.Errorf("report query must be a single read-only SELECT or WITH query")
	}

	return nil
}

func isSupportedGeneratedReportFormat(format entities.ReportFormat) bool {
	return format == entities.ReportFormatJSON || format == entities.ReportFormatCSV
}

// CancelReport cancels a report
func (uc *ReportUseCaseImpl) CancelReport(ctx context.Context, id int64, userID int64, userRole string) error {
	// Get report
	report, err := uc.reportRepo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get report: %w", err)
	}

	if report == nil {
		return fmt.Errorf("report not found")
	}

	// Check permissions
	if !uc.canAccessReport(report, userID, userRole) {
		return fmt.Errorf("access denied: user cannot cancel this report")
	}

	// Only allow cancellation of pending or processing reports
	if report.Status != entities.ReportStatusPending && report.Status != entities.ReportStatusProcessing {
		return fmt.Errorf("cannot cancel report with status: %s", report.Status)
	}

	// Update status to cancelled
	err = uc.reportRepo.UpdateStatus(ctx, id, entities.ReportStatusCancelled, "")
	if err != nil {
		return fmt.Errorf("failed to cancel report: %w", err)
	}

	uc.logger.Infof("Report cancelled: ID=%d", id)
	return nil
}

// DownloadReport returns the file path for downloading a completed report
func (uc *ReportUseCaseImpl) DownloadReport(ctx context.Context, id int64, userID int64, userRole string) (string, error) {
	// Get report
	report, err := uc.reportRepo.GetByID(ctx, id)
	if err != nil {
		return "", fmt.Errorf("failed to get report: %w", err)
	}

	if report == nil {
		return "", fmt.Errorf("report not found")
	}

	// Check permissions
	if !uc.canAccessReport(report, userID, userRole) {
		return "", fmt.Errorf("access denied: user cannot download this report")
	}

	// Check if report can be downloaded
	if !report.CanDownload() {
		return "", fmt.Errorf("report is not available for download: status=%s, expired=%v",
			report.Status, report.IsExpired())
	}

	return report.FilePath, nil
}

// UpdateReportStatus updates the status of a report
func (uc *ReportUseCaseImpl) UpdateReportStatus(ctx context.Context, id int64, status entities.ReportStatus, errorMsg string, userID int64, userRole string) error {
	// Only admin can update report status directly
	if userRole != "admin" {
		return fmt.Errorf("access denied: only admin can update report status")
	}

	// Get report
	report, err := uc.reportRepo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get report: %w", err)
	}

	if report == nil {
		return fmt.Errorf("report not found")
	}

	// Update status
	err = uc.reportRepo.UpdateStatus(ctx, id, status, errorMsg)
	if err != nil {
		return fmt.Errorf("failed to update report status: %w", err)
	}

	uc.logger.Infof("Report status updated: ID=%d, Status=%s", id, status)
	return nil
}

// CleanupExpiredReports removes expired reports
func (uc *ReportUseCaseImpl) CleanupExpiredReports(ctx context.Context, userID int64, userRole string) (int64, error) {
	// Only admin can cleanup reports
	if userRole != "admin" {
		return 0, fmt.Errorf("access denied: only admin can cleanup reports")
	}

	count, err := uc.reportRepo.DeleteExpired(ctx)
	if err != nil {
		return 0, fmt.Errorf("failed to cleanup expired reports: %w", err)
	}

	uc.logger.Infof("Cleaned up %d expired reports", count)
	return count, nil
}

// CleanupOldReports removes old reports
func (uc *ReportUseCaseImpl) CleanupOldReports(ctx context.Context, olderThan time.Time, userID int64, userRole string) (int64, error) {
	// Only admin can cleanup reports
	if userRole != "admin" {
		return 0, fmt.Errorf("access denied: only admin can cleanup reports")
	}

	count, err := uc.reportRepo.DeleteOldReports(ctx, olderThan)
	if err != nil {
		return 0, fmt.Errorf("failed to cleanup old reports: %w", err)
	}

	uc.logger.Infof("Cleaned up %d old reports", count)
	return count, nil
}

// GetReportStats gets report statistics
func (uc *ReportUseCaseImpl) GetReportStats(ctx context.Context, targetUserID *int64, userID int64, userRole string) (map[string]interface{}, error) {
	// Check permissions
	if userRole != "admin" {
		// Non-admin users can only get their own stats
		if targetUserID == nil {
			targetUserID = &userID
		} else if *targetUserID != userID {
			return nil, fmt.Errorf("access denied: user cannot access other users' stats")
		}
	}

	stats, err := uc.reportRepo.GetReportStats(ctx, targetUserID)
	if err != nil {
		return nil, fmt.Errorf("failed to get report stats: %w", err)
	}

	return stats, nil
}

// CreateRequestsReport creates a requests report
func (uc *ReportUseCaseImpl) CreateRequestsReport(ctx context.Context, dateFrom, dateTo *time.Time, format entities.ReportFormat, userID int64, userRole string) (*entities.Report, error) {
	// Build parameters
	params := map[string]interface{}{}
	if dateFrom != nil {
		params["date_from"] = dateFrom.Format(time.RFC3339)
	}
	if dateTo != nil {
		params["date_to"] = dateTo.Format(time.RFC3339)
	}

	paramsJSON, _ := json.Marshal(params)

	// Create report
	report := &entities.Report{
		Name:        "Requests Report",
		Description: "Report of all repair requests",
		Type:        entities.ReportTypeRequests,
		Format:      format,
		Parameters:  string(paramsJSON),
		Query:       "SELECT * FROM requests WHERE 1=1",
	}

	// Add date filters to query
	if dateFrom != nil {
		report.Query += " AND created_at >= '" + dateFrom.Format(time.RFC3339) + "'"
	}
	if dateTo != nil {
		report.Query += " AND created_at <= '" + dateTo.Format(time.RFC3339) + "'"
	}

	report.Query += " ORDER BY created_at DESC"

	return uc.createReport(ctx, report, userID, userRole, true)
}

// CreateOffersReport creates an offers report
func (uc *ReportUseCaseImpl) CreateOffersReport(ctx context.Context, dateFrom, dateTo *time.Time, format entities.ReportFormat, userID int64, userRole string) (*entities.Report, error) {
	// Build parameters
	params := map[string]interface{}{}
	if dateFrom != nil {
		params["date_from"] = dateFrom.Format(time.RFC3339)
	}
	if dateTo != nil {
		params["date_to"] = dateTo.Format(time.RFC3339)
	}

	paramsJSON, _ := json.Marshal(params)

	// Create report
	report := &entities.Report{
		Name:        "Offers Report",
		Description: "Report of all repair offers",
		Type:        entities.ReportTypeOffers,
		Format:      format,
		Parameters:  string(paramsJSON),
		Query:       "SELECT * FROM offers WHERE 1=1",
	}

	// Add date filters to query
	if dateFrom != nil {
		report.Query += " AND created_at >= '" + dateFrom.Format(time.RFC3339) + "'"
	}
	if dateTo != nil {
		report.Query += " AND created_at <= '" + dateTo.Format(time.RFC3339) + "'"
	}

	report.Query += " ORDER BY created_at DESC"

	return uc.createReport(ctx, report, userID, userRole, true)
}

// CreateRepairsReport creates a repairs report
func (uc *ReportUseCaseImpl) CreateRepairsReport(ctx context.Context, dateFrom, dateTo *time.Time, format entities.ReportFormat, userID int64, userRole string) (*entities.Report, error) {
	// Build parameters
	params := map[string]interface{}{}
	if dateFrom != nil {
		params["date_from"] = dateFrom.Format(time.RFC3339)
	}
	if dateTo != nil {
		params["date_to"] = dateTo.Format(time.RFC3339)
	}

	paramsJSON, _ := json.Marshal(params)

	// Create report
	report := &entities.Report{
		Name:        "Repairs Report",
		Description: "Report of all completed repairs",
		Type:        entities.ReportTypeRepairs,
		Format:      format,
		Parameters:  string(paramsJSON),
		Query:       "SELECT * FROM repair_history WHERE 1=1",
	}

	// Add date filters to query
	if dateFrom != nil {
		report.Query += " AND created_at >= '" + dateFrom.Format(time.RFC3339) + "'"
	}
	if dateTo != nil {
		report.Query += " AND created_at <= '" + dateTo.Format(time.RFC3339) + "'"
	}

	report.Query += " ORDER BY created_at DESC"

	return uc.createReport(ctx, report, userID, userRole, true)
}

// CreateRevenueReport creates a revenue report
func (uc *ReportUseCaseImpl) CreateRevenueReport(ctx context.Context, dateFrom, dateTo *time.Time, format entities.ReportFormat, userID int64, userRole string) (*entities.Report, error) {
	// Only admin can create revenue reports
	if userRole != "admin" {
		return nil, fmt.Errorf("access denied: only admin can create revenue reports")
	}

	// Build parameters
	params := map[string]interface{}{}
	if dateFrom != nil {
		params["date_from"] = dateFrom.Format(time.RFC3339)
	}
	if dateTo != nil {
		params["date_to"] = dateTo.Format(time.RFC3339)
	}

	paramsJSON, _ := json.Marshal(params)

	// Create report
	report := &entities.Report{
		Name:        "Revenue Report",
		Description: "Report of platform revenue and financial metrics",
		Type:        entities.ReportTypeRevenue,
		Format:      format,
		Parameters:  string(paramsJSON),
		Query: `
			SELECT
				DATE_TRUNC('month', rh.created_at) as month,
				COUNT(*) as total_repairs,
				SUM(rh.cost) as total_revenue,
				AVG(rh.cost) as avg_repair_cost,
				COUNT(DISTINCT rh.engineer_id) as active_engineers,
				COUNT(DISTINCT r.customer_id) as active_customers
			FROM repair_history rh
			JOIN requests r ON rh.request_id = r.id
			WHERE 1=1`,
	}

	// Add date filters to query
	if dateFrom != nil {
		report.Query += " AND rh.created_at >= '" + dateFrom.Format(time.RFC3339) + "'"
	}
	if dateTo != nil {
		report.Query += " AND rh.created_at <= '" + dateTo.Format(time.RFC3339) + "'"
	}

	report.Query += " GROUP BY DATE_TRUNC('month', rh.created_at) ORDER BY month DESC"

	return uc.createReport(ctx, report, userID, userRole, true)
}

// CreatePerformanceReport creates a performance report
func (uc *ReportUseCaseImpl) CreatePerformanceReport(ctx context.Context, dateFrom, dateTo *time.Time, format entities.ReportFormat, userID int64, userRole string) (*entities.Report, error) {
	// Only admin can create performance reports
	if userRole != "admin" {
		return nil, fmt.Errorf("access denied: only admin can create performance reports")
	}

	// Build parameters
	params := map[string]interface{}{}
	if dateFrom != nil {
		params["date_from"] = dateFrom.Format(time.RFC3339)
	}
	if dateTo != nil {
		params["date_to"] = dateTo.Format(time.RFC3339)
	}

	paramsJSON, _ := json.Marshal(params)

	// Create report
	report := &entities.Report{
		Name:        "Performance Report",
		Description: "Report of platform performance metrics and KPIs",
		Type:        entities.ReportTypePerformance,
		Format:      format,
		Parameters:  string(paramsJSON),
		Query: `
			SELECT
				'requests' as metric_type,
				COUNT(*) as total_count,
				COUNT(CASE WHEN status = 'completed' THEN 1 END) as completed_count,
				COUNT(CASE WHEN status = 'cancelled' THEN 1 END) as cancelled_count,
				AVG(EXTRACT(EPOCH FROM (updated_at - created_at))/3600) as avg_processing_hours
			FROM requests
			WHERE 1=1`,
	}

	// Add date filters to query
	if dateFrom != nil {
		report.Query += " AND created_at >= '" + dateFrom.Format(time.RFC3339) + "'"
	}
	if dateTo != nil {
		report.Query += " AND created_at <= '" + dateTo.Format(time.RFC3339) + "'"
	}

	return uc.createReport(ctx, report, userID, userRole, true)
}
