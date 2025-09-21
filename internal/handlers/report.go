package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/Olzzhas/baimir-go/internal/entities"
	"github.com/Olzzhas/baimir-go/internal/usecases"
	"github.com/Olzzhas/baimir-go/pkg/logger"
)

// ReportHandler handles HTTP requests for reports
type ReportHandler struct {
	reportUseCase usecases.ReportUseCase
	logger        *logger.Logger
}

// NewReportHandler creates a new report handler
func NewReportHandler(reportUseCase usecases.ReportUseCase, logger *logger.Logger) *ReportHandler {
	return &ReportHandler{
		reportUseCase: reportUseCase,
		logger:        logger,
	}
}

// CreateReportRequest represents the request body for creating a report
type CreateReportRequest struct {
	Name        string                   `json:"name" binding:"required"`
	Description string                   `json:"description"`
	Type        entities.ReportType      `json:"type" binding:"required"`
	Format      entities.ReportFormat    `json:"format" binding:"required"`
	Parameters  string                   `json:"parameters"`
	Query       string                   `json:"query"`
	ExpiresAt   *time.Time               `json:"expires_at,omitempty"`
}

// UpdateReportRequest represents the request body for updating a report
type UpdateReportRequest struct {
	Name        string                   `json:"name"`
	Description string                   `json:"description"`
	Type        entities.ReportType      `json:"type"`
	Format      entities.ReportFormat    `json:"format"`
	Parameters  string                   `json:"parameters"`
	Query       string                   `json:"query"`
	ExpiresAt   *time.Time               `json:"expires_at,omitempty"`
}

// CreatePredefinedReportRequest represents the request for creating predefined reports
type CreatePredefinedReportRequest struct {
	DateFrom *time.Time               `json:"date_from,omitempty"`
	DateTo   *time.Time               `json:"date_to,omitempty"`
	Format   entities.ReportFormat    `json:"format" binding:"required"`
}

// UpdateReportStatusRequest represents the request for updating report status
type UpdateReportStatusRequest struct {
	Status   entities.ReportStatus `json:"status" binding:"required"`
	ErrorMsg string                `json:"error_msg"`
}

// CreateReport creates a new report
func (h *ReportHandler) CreateReport(c *gin.Context) {
	var req CreateReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body", "details": err.Error()})
		return
	}

	// Get user info from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userRole, exists := c.Get("user_role")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User role not found"})
		return
	}

	// Create report entity
	report := &entities.Report{
		Name:        req.Name,
		Description: req.Description,
		Type:        req.Type,
		Format:      req.Format,
		Parameters:  req.Parameters,
		Query:       req.Query,
		ExpiresAt:   req.ExpiresAt,
	}

	// Create report
	createdReport, err := h.reportUseCase.CreateReport(c.Request.Context(), report, userID.(int64), userRole.(string))
	if err != nil {
		h.logger.Errorf("Failed to create report: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to create report", "details": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"report": createdReport})
}

// GetReport retrieves a report by ID
func (h *ReportHandler) GetReport(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid report ID"})
		return
	}

	// Get user info from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userRole, exists := c.Get("user_role")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User role not found"})
		return
	}

	// Get report
	report, err := h.reportUseCase.GetReport(c.Request.Context(), id, userID.(int64), userRole.(string))
	if err != nil {
		h.logger.Errorf("Failed to get report %d: %v", id, err)
		c.JSON(http.StatusNotFound, gin.H{"error": "Report not found", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"report": report})
}

// UpdateReport updates an existing report
func (h *ReportHandler) UpdateReport(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid report ID"})
		return
	}

	var req UpdateReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body", "details": err.Error()})
		return
	}

	// Get user info from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userRole, exists := c.Get("user_role")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User role not found"})
		return
	}

	// Create report entity with updated fields
	report := &entities.Report{
		ID:          id,
		Name:        req.Name,
		Description: req.Description,
		Type:        req.Type,
		Format:      req.Format,
		Parameters:  req.Parameters,
		Query:       req.Query,
		ExpiresAt:   req.ExpiresAt,
	}

	// Update report
	updatedReport, err := h.reportUseCase.UpdateReport(c.Request.Context(), report, userID.(int64), userRole.(string))
	if err != nil {
		h.logger.Errorf("Failed to update report %d: %v", id, err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to update report", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"report": updatedReport})
}

// DeleteReport deletes a report
func (h *ReportHandler) DeleteReport(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid report ID"})
		return
	}

	// Get user info from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userRole, exists := c.Get("user_role")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User role not found"})
		return
	}

	// Delete report
	err = h.reportUseCase.DeleteReport(c.Request.Context(), id, userID.(int64), userRole.(string))
	if err != nil {
		h.logger.Errorf("Failed to delete report %d: %v", id, err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to delete report", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Report deleted successfully"})
}

// ListReports lists reports with filtering and pagination
func (h *ReportHandler) ListReports(c *gin.Context) {
	// Get user info from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userRole, exists := c.Get("user_role")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User role not found"})
		return
	}

	// Parse query parameters
	filter := entities.ReportFilter{}

	if createdByStr := c.Query("created_by"); createdByStr != "" {
		if createdBy, err := strconv.ParseInt(createdByStr, 10, 64); err == nil {
			filter.CreatedBy = &createdBy
		}
	}

	if typeStr := c.Query("type"); typeStr != "" {
		reportType := entities.ReportType(typeStr)
		filter.Type = &reportType
	}

	if statusStr := c.Query("status"); statusStr != "" {
		status := entities.ReportStatus(statusStr)
		filter.Status = &status
	}

	if formatStr := c.Query("format"); formatStr != "" {
		format := entities.ReportFormat(formatStr)
		filter.Format = &format
	}

	if dateFromStr := c.Query("date_from"); dateFromStr != "" {
		if dateFrom, err := time.Parse(time.RFC3339, dateFromStr); err == nil {
			filter.DateFrom = &dateFrom
		}
	}

	if dateToStr := c.Query("date_to"); dateToStr != "" {
		if dateTo, err := time.Parse(time.RFC3339, dateToStr); err == nil {
			filter.DateTo = &dateTo
		}
	}

	filter.Search = c.Query("search")

	// Parse pagination
	limit := int64(20) // default
	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := strconv.ParseInt(limitStr, 10, 64); err == nil && l > 0 {
			limit = l
		}
	}
	filter.Limit = limit

	offset := int64(0) // default
	if offsetStr := c.Query("offset"); offsetStr != "" {
		if o, err := strconv.ParseInt(offsetStr, 10, 64); err == nil && o >= 0 {
			offset = o
		}
	}
	filter.Offset = offset

	// Get reports
	reports, total, err := h.reportUseCase.ListReports(c.Request.Context(), filter, userID.(int64), userRole.(string))
	if err != nil {
		h.logger.Errorf("Failed to list reports: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list reports", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"reports": reports,
		"total":   total,
		"limit":   limit,
		"offset":  offset,
	})
}

// GetUserReports gets reports for a specific user
func (h *ReportHandler) GetUserReports(c *gin.Context) {
	targetUserIDStr := c.Param("user_id")
	targetUserID, err := strconv.ParseInt(targetUserIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	// Get user info from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userRole, exists := c.Get("user_role")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User role not found"})
		return
	}

	// Parse pagination
	limit := int64(20) // default
	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := strconv.ParseInt(limitStr, 10, 64); err == nil && l > 0 {
			limit = l
		}
	}

	offset := int64(0) // default
	if offsetStr := c.Query("offset"); offsetStr != "" {
		if o, err := strconv.ParseInt(offsetStr, 10, 64); err == nil && o >= 0 {
			offset = o
		}
	}

	// Get user reports
	reports, err := h.reportUseCase.GetUserReports(c.Request.Context(), targetUserID, userID.(int64), userRole.(string), limit, offset)
	if err != nil {
		h.logger.Errorf("Failed to get user reports: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to get user reports", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"reports": reports,
		"limit":   limit,
		"offset":  offset,
	})
}

// GenerateReport starts report generation
func (h *ReportHandler) GenerateReport(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid report ID"})
		return
	}

	// Get user info from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userRole, exists := c.Get("user_role")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User role not found"})
		return
	}

	// Generate report
	err = h.reportUseCase.GenerateReport(c.Request.Context(), id, userID.(int64), userRole.(string))
	if err != nil {
		h.logger.Errorf("Failed to generate report %d: %v", id, err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to generate report", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Report generation started"})
}

// CancelReport cancels a report
func (h *ReportHandler) CancelReport(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid report ID"})
		return
	}

	// Get user info from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userRole, exists := c.Get("user_role")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User role not found"})
		return
	}

	// Cancel report
	err = h.reportUseCase.CancelReport(c.Request.Context(), id, userID.(int64), userRole.(string))
	if err != nil {
		h.logger.Errorf("Failed to cancel report %d: %v", id, err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to cancel report", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Report cancelled successfully"})
}

// DownloadReport provides download URL for a completed report
func (h *ReportHandler) DownloadReport(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid report ID"})
		return
	}

	// Get user info from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userRole, exists := c.Get("user_role")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User role not found"})
		return
	}

	// Get download path
	filePath, err := h.reportUseCase.DownloadReport(c.Request.Context(), id, userID.(int64), userRole.(string))
	if err != nil {
		h.logger.Errorf("Failed to get download path for report %d: %v", id, err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to get download path", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"download_url": filePath})
}

// UpdateReportStatus updates the status of a report (admin only)
func (h *ReportHandler) UpdateReportStatus(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid report ID"})
		return
	}

	var req UpdateReportStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body", "details": err.Error()})
		return
	}

	// Get user info from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userRole, exists := c.Get("user_role")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User role not found"})
		return
	}

	// Update status
	err = h.reportUseCase.UpdateReportStatus(c.Request.Context(), id, req.Status, req.ErrorMsg, userID.(int64), userRole.(string))
	if err != nil {
		h.logger.Errorf("Failed to update report status %d: %v", id, err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to update report status", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Report status updated successfully"})
}

// GetReportStats gets report statistics
func (h *ReportHandler) GetReportStats(c *gin.Context) {
	// Get user info from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userRole, exists := c.Get("user_role")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User role not found"})
		return
	}

	// Parse target user ID (optional)
	var targetUserID *int64
	if targetUserIDStr := c.Query("user_id"); targetUserIDStr != "" {
		if id, err := strconv.ParseInt(targetUserIDStr, 10, 64); err == nil {
			targetUserID = &id
		}
	}

	// Get stats
	stats, err := h.reportUseCase.GetReportStats(c.Request.Context(), targetUserID, userID.(int64), userRole.(string))
	if err != nil {
		h.logger.Errorf("Failed to get report stats: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to get report stats", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"stats": stats})
}

// CleanupExpiredReports removes expired reports (admin only)
func (h *ReportHandler) CleanupExpiredReports(c *gin.Context) {
	// Get user info from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userRole, exists := c.Get("user_role")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User role not found"})
		return
	}

	// Cleanup expired reports
	count, err := h.reportUseCase.CleanupExpiredReports(c.Request.Context(), userID.(int64), userRole.(string))
	if err != nil {
		h.logger.Errorf("Failed to cleanup expired reports: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to cleanup expired reports", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Expired reports cleaned up successfully",
		"count":   count,
	})
}

// CleanupOldReports removes old reports (admin only)
func (h *ReportHandler) CleanupOldReports(c *gin.Context) {
	// Get user info from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userRole, exists := c.Get("user_role")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User role not found"})
		return
	}

	// Parse older_than parameter
	olderThanStr := c.Query("older_than")
	if olderThanStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "older_than parameter is required"})
		return
	}

	olderThan, err := time.Parse(time.RFC3339, olderThanStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid older_than format, use RFC3339"})
		return
	}

	// Cleanup old reports
	count, err := h.reportUseCase.CleanupOldReports(c.Request.Context(), olderThan, userID.(int64), userRole.(string))
	if err != nil {
		h.logger.Errorf("Failed to cleanup old reports: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to cleanup old reports", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Old reports cleaned up successfully",
		"count":   count,
	})
}

// CreateRequestsReport creates a requests report
func (h *ReportHandler) CreateRequestsReport(c *gin.Context) {
	var req CreatePredefinedReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body", "details": err.Error()})
		return
	}

	// Get user info from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userRole, exists := c.Get("user_role")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User role not found"})
		return
	}

	// Create requests report
	report, err := h.reportUseCase.CreateRequestsReport(c.Request.Context(), req.DateFrom, req.DateTo, req.Format, userID.(int64), userRole.(string))
	if err != nil {
		h.logger.Errorf("Failed to create requests report: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to create requests report", "details": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"report": report})
}

// CreateOffersReport creates an offers report
func (h *ReportHandler) CreateOffersReport(c *gin.Context) {
	var req CreatePredefinedReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body", "details": err.Error()})
		return
	}

	// Get user info from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userRole, exists := c.Get("user_role")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User role not found"})
		return
	}

	// Create offers report
	report, err := h.reportUseCase.CreateOffersReport(c.Request.Context(), req.DateFrom, req.DateTo, req.Format, userID.(int64), userRole.(string))
	if err != nil {
		h.logger.Errorf("Failed to create offers report: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to create offers report", "details": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"report": report})
}

// CreateRepairsReport creates a repairs report
func (h *ReportHandler) CreateRepairsReport(c *gin.Context) {
	var req CreatePredefinedReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body", "details": err.Error()})
		return
	}

	// Get user info from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userRole, exists := c.Get("user_role")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User role not found"})
		return
	}

	// Create repairs report
	report, err := h.reportUseCase.CreateRepairsReport(c.Request.Context(), req.DateFrom, req.DateTo, req.Format, userID.(int64), userRole.(string))
	if err != nil {
		h.logger.Errorf("Failed to create repairs report: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to create repairs report", "details": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"report": report})
}

// CreateRevenueReport creates a revenue report (admin only)
func (h *ReportHandler) CreateRevenueReport(c *gin.Context) {
	var req CreatePredefinedReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body", "details": err.Error()})
		return
	}

	// Get user info from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userRole, exists := c.Get("user_role")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User role not found"})
		return
	}

	// Create revenue report
	report, err := h.reportUseCase.CreateRevenueReport(c.Request.Context(), req.DateFrom, req.DateTo, req.Format, userID.(int64), userRole.(string))
	if err != nil {
		h.logger.Errorf("Failed to create revenue report: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to create revenue report", "details": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"report": report})
}

// CreatePerformanceReport creates a performance report (admin only)
func (h *ReportHandler) CreatePerformanceReport(c *gin.Context) {
	var req CreatePredefinedReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body", "details": err.Error()})
		return
	}

	// Get user info from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userRole, exists := c.Get("user_role")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User role not found"})
		return
	}

	// Create performance report
	report, err := h.reportUseCase.CreatePerformanceReport(c.Request.Context(), req.DateFrom, req.DateTo, req.Format, userID.(int64), userRole.(string))
	if err != nil {
		h.logger.Errorf("Failed to create performance report: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to create performance report", "details": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"report": report})
}
