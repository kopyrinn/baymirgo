package usecases

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/Olzzhas/baimir-go/internal/entities"
	"github.com/Olzzhas/baimir-go/pkg/logger"
)


// ReportUseCaseImpl implements ReportUseCase
type ReportUseCaseImpl struct {
	reportRepo entities.ReportRepository
	userRepo   entities.UserRepository
	logger     *logger.Logger
}

// NewReportUseCase creates a new report use case
func NewReportUseCase(reportRepo entities.ReportRepository, userRepo entities.UserRepository, logger *logger.Logger) *ReportUseCaseImpl {
	return &ReportUseCaseImpl{
		reportRepo: reportRepo,
		userRepo:   userRepo,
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

	// Set default query if not provided
	if report.Query == "" {
		report.Query = ""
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
	
	// Update allowed fields
	existingReport.Name = report.Name
	existingReport.Description = report.Description
	existingReport.Type = report.Type
	existingReport.Format = report.Format
	existingReport.Parameters = report.Parameters
	existingReport.Query = report.Query
	existingReport.ExpiresAt = report.ExpiresAt
	existingReport.UpdatedAt = time.Now()
	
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

	// TODO: Implement actual report generation logic
	// This would typically involve:
	// 1. Querying data based on report type and parameters
	// 2. Formatting data according to report format
	// 3. Saving file to storage
	// 4. Marking report as completed or failed

	return nil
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

	return uc.CreateReport(ctx, report, userID, userRole)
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

	return uc.CreateReport(ctx, report, userID, userRole)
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
		Query:       "SELECT * FROM repair_histories WHERE 1=1",
	}

	// Add date filters to query
	if dateFrom != nil {
		report.Query += " AND created_at >= '" + dateFrom.Format(time.RFC3339) + "'"
	}
	if dateTo != nil {
		report.Query += " AND created_at <= '" + dateTo.Format(time.RFC3339) + "'"
	}

	report.Query += " ORDER BY created_at DESC"

	return uc.CreateReport(ctx, report, userID, userRole)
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
				SUM(rh.total_cost) as total_revenue,
				AVG(rh.total_cost) as avg_repair_cost,
				COUNT(DISTINCT rh.engineer_id) as active_engineers,
				COUNT(DISTINCT r.customer_id) as active_customers
			FROM repair_histories rh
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

	return uc.CreateReport(ctx, report, userID, userRole)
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

	return uc.CreateReport(ctx, report, userID, userRole)
}
