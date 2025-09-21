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

// RepairHistoryHandler handles HTTP requests for repair history operations
type RepairHistoryHandler struct {
	repairHistoryUseCase usecases.RepairHistoryUseCase
	logger               *logger.Logger
}

// NewRepairHistoryHandler creates a new repair history handler
func NewRepairHistoryHandler(repairHistoryUseCase usecases.RepairHistoryUseCase, logger *logger.Logger) *RepairHistoryHandler {
	return &RepairHistoryHandler{
		repairHistoryUseCase: repairHistoryUseCase,
		logger:               logger,
	}
}

// CreateRepairHistoryRequest represents the request body for creating repair history
type CreateRepairHistoryRequest struct {
	RequestID         int64                      `json:"request_id" binding:"required"`
	MachineID         int64                      `json:"machine_id" binding:"required"`
	OfferID           *int64                     `json:"offer_id,omitempty"`
	Title             string                     `json:"title" binding:"required"`
	Description       string                     `json:"description"`
	Priority          entities.RepairPriority    `json:"priority" binding:"required"`
	StartDate         time.Time                  `json:"start_date" binding:"required"`
	EstimatedDuration int                        `json:"estimated_duration" binding:"required"`
	Cost              float64                    `json:"cost"`
	PartsUsed         []string                   `json:"parts_used"`
	WorkPerformed     string                     `json:"work_performed"`
	Issues            string                     `json:"issues"`
	Resolution        string                     `json:"resolution"`
	Attachments       []string                   `json:"attachments"`
}

// UpdateRepairHistoryRequest represents the request body for updating repair history
type UpdateRepairHistoryRequest struct {
	Title             string                     `json:"title"`
	Description       string                     `json:"description"`
	Priority          entities.RepairPriority    `json:"priority"`
	StartDate         *time.Time                 `json:"start_date,omitempty"`
	EndDate           *time.Time                 `json:"end_date,omitempty"`
	EstimatedDuration *int                       `json:"estimated_duration,omitempty"`
	ActualDuration    *int                       `json:"actual_duration,omitempty"`
	Cost              *float64                   `json:"cost,omitempty"`
	PartsUsed         []string                   `json:"parts_used"`
	WorkPerformed     string                     `json:"work_performed"`
	Issues            string                     `json:"issues"`
	Resolution        string                     `json:"resolution"`
	QualityRating     *int                       `json:"quality_rating,omitempty"`
	CustomerFeedback  string                     `json:"customer_feedback"`
	Attachments       []string                   `json:"attachments"`
}

// UpdateRepairStatusRequest represents the request body for updating repair status
type UpdateRepairStatusRequest struct {
	Status entities.RepairStatus `json:"status" binding:"required"`
}

// CompleteRepairRequest represents the request body for completing a repair
type CompleteRepairRequest struct {
	ActualDuration   *int   `json:"actual_duration,omitempty"`
	QualityRating    *int   `json:"quality_rating,omitempty"`
	CustomerFeedback string `json:"customer_feedback"`
}

// CreateRepairHistory creates a new repair history record
func (h *RepairHistoryHandler) CreateRepairHistory(c *gin.Context) {
	var req CreateRepairHistoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warnf("Invalid request body for create repair history: %v", err)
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

	// Create repair history entity
	repairHistory := &entities.RepairHistory{
		RequestID:         req.RequestID,
		MachineID:         req.MachineID,
		OfferID:           req.OfferID,
		Title:             req.Title,
		Description:       req.Description,
		Status:            entities.RepairStatusInProgress, // Default status
		Priority:          req.Priority,
		StartDate:         req.StartDate,
		EstimatedDuration: req.EstimatedDuration,
		Cost:              req.Cost,
		PartsUsed:         req.PartsUsed,
		WorkPerformed:     req.WorkPerformed,
		Issues:            req.Issues,
		Resolution:        req.Resolution,
		Attachments:       req.Attachments,
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}

	// Create repair history
	createdHistory, err := h.repairHistoryUseCase.CreateRepairHistory(c.Request.Context(), repairHistory, userID.(int64), userRole.(string))
	if err != nil {
		h.logger.Errorf("Failed to create repair history: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create repair history", "details": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"repair_history": createdHistory})
}

// GetRepairHistory retrieves a repair history record by ID
func (h *RepairHistoryHandler) GetRepairHistory(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid repair history ID"})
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

	repairHistory, err := h.repairHistoryUseCase.GetRepairHistory(c.Request.Context(), id, userID.(int64), userRole.(string))
	if err != nil {
		h.logger.Errorf("Failed to get repair history %d: %v", id, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get repair history", "details": err.Error()})
		return
	}

	if repairHistory == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Repair history not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"repair_history": repairHistory})
}

// UpdateRepairHistory updates an existing repair history record
func (h *RepairHistoryHandler) UpdateRepairHistory(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid repair history ID"})
		return
	}

	var req UpdateRepairHistoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warnf("Invalid request body for update repair history: %v", err)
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

	// Get existing repair history
	existingHistory, err := h.repairHistoryUseCase.GetRepairHistory(c.Request.Context(), id, userID.(int64), userRole.(string))
	if err != nil {
		h.logger.Errorf("Failed to get existing repair history %d: %v", id, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get repair history", "details": err.Error()})
		return
	}

	if existingHistory == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Repair history not found"})
		return
	}

	// Update fields
	if req.Title != "" {
		existingHistory.Title = req.Title
	}
	if req.Description != "" {
		existingHistory.Description = req.Description
	}
	if req.Priority != "" {
		existingHistory.Priority = req.Priority
	}
	if req.StartDate != nil {
		existingHistory.StartDate = *req.StartDate
	}
	if req.EndDate != nil {
		existingHistory.EndDate = req.EndDate
	}
	if req.EstimatedDuration != nil {
		existingHistory.EstimatedDuration = *req.EstimatedDuration
	}
	if req.ActualDuration != nil {
		existingHistory.ActualDuration = req.ActualDuration
	}
	if req.Cost != nil {
		existingHistory.Cost = *req.Cost
	}
	if req.PartsUsed != nil {
		existingHistory.PartsUsed = req.PartsUsed
	}
	if req.WorkPerformed != "" {
		existingHistory.WorkPerformed = req.WorkPerformed
	}
	if req.Issues != "" {
		existingHistory.Issues = req.Issues
	}
	if req.Resolution != "" {
		existingHistory.Resolution = req.Resolution
	}
	if req.QualityRating != nil {
		existingHistory.QualityRating = req.QualityRating
	}
	if req.CustomerFeedback != "" {
		existingHistory.CustomerFeedback = req.CustomerFeedback
	}
	if req.Attachments != nil {
		existingHistory.Attachments = req.Attachments
	}

	// Update repair history
	updatedHistory, err := h.repairHistoryUseCase.UpdateRepairHistory(c.Request.Context(), existingHistory, userID.(int64), userRole.(string))
	if err != nil {
		h.logger.Errorf("Failed to update repair history %d: %v", id, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update repair history", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"repair_history": updatedHistory})
}

// DeleteRepairHistory deletes a repair history record
func (h *RepairHistoryHandler) DeleteRepairHistory(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid repair history ID"})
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

	err = h.repairHistoryUseCase.DeleteRepairHistory(c.Request.Context(), id, userID.(int64), userRole.(string))
	if err != nil {
		h.logger.Errorf("Failed to delete repair history %d: %v", id, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete repair history", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Repair history deleted successfully"})
}

// ListRepairHistories lists repair histories with filtering and pagination
func (h *RepairHistoryHandler) ListRepairHistories(c *gin.Context) {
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
	var filter entities.RepairHistoryFilter

	if requestIDStr := c.Query("request_id"); requestIDStr != "" {
		if requestID, err := strconv.ParseInt(requestIDStr, 10, 64); err == nil {
			filter.RequestID = &requestID
		}
	}

	if machineIDStr := c.Query("machine_id"); machineIDStr != "" {
		if machineID, err := strconv.ParseInt(machineIDStr, 10, 64); err == nil {
			filter.MachineID = &machineID
		}
	}

	if engineerIDStr := c.Query("engineer_id"); engineerIDStr != "" {
		if engineerID, err := strconv.ParseInt(engineerIDStr, 10, 64); err == nil {
			filter.EngineerID = &engineerID
		}
	}

	if customerIDStr := c.Query("customer_id"); customerIDStr != "" {
		if customerID, err := strconv.ParseInt(customerIDStr, 10, 64); err == nil {
			filter.CustomerID = &customerID
		}
	}

	if statusStr := c.Query("status"); statusStr != "" {
		status := entities.RepairStatus(statusStr)
		if status.IsValid() {
			filter.Status = &status
		}
	}

	if priorityStr := c.Query("priority"); priorityStr != "" {
		priority := entities.RepairPriority(priorityStr)
		if priority.IsValid() {
			filter.Priority = &priority
		}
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

	if minCostStr := c.Query("min_cost"); minCostStr != "" {
		if minCost, err := strconv.ParseFloat(minCostStr, 64); err == nil {
			filter.MinCost = &minCost
		}
	}

	if maxCostStr := c.Query("max_cost"); maxCostStr != "" {
		if maxCost, err := strconv.ParseFloat(maxCostStr, 64); err == nil {
			filter.MaxCost = &maxCost
		}
	}

	if minRatingStr := c.Query("min_rating"); minRatingStr != "" {
		if minRating, err := strconv.Atoi(minRatingStr); err == nil {
			filter.MinRating = &minRating
		}
	}

	filter.Search = c.Query("search")

	// Parse pagination
	limit := int64(10) // default
	if limitStr := c.Query("limit"); limitStr != "" {
		if parsedLimit, err := strconv.ParseInt(limitStr, 10, 64); err == nil && parsedLimit > 0 {
			limit = parsedLimit
		}
	}

	offset := int64(0) // default
	if offsetStr := c.Query("offset"); offsetStr != "" {
		if parsedOffset, err := strconv.ParseInt(offsetStr, 10, 64); err == nil && parsedOffset >= 0 {
			offset = parsedOffset
		}
	}

	filter.Limit = limit
	filter.Offset = offset

	// Get repair histories
	histories, total, err := h.repairHistoryUseCase.ListRepairHistories(c.Request.Context(), filter, userID.(int64), userRole.(string))
	if err != nil {
		h.logger.Errorf("Failed to list repair histories: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list repair histories", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"repair_histories": histories,
		"total":            total,
		"limit":            limit,
		"offset":           offset,
	})
}

// GetRepairHistoriesByRequest gets repair histories for a specific request
func (h *RepairHistoryHandler) GetRepairHistoriesByRequest(c *gin.Context) {
	requestIDStr := c.Param("id")
	requestID, err := strconv.ParseInt(requestIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request ID"})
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

	histories, err := h.repairHistoryUseCase.GetRepairHistoriesByRequest(c.Request.Context(), requestID, userID.(int64), userRole.(string))
	if err != nil {
		h.logger.Errorf("Failed to get repair histories by request %d: %v", requestID, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get repair histories", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"repair_histories": histories})
}

// UpdateRepairStatus updates the status of a repair history
func (h *RepairHistoryHandler) UpdateRepairStatus(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid repair history ID"})
		return
	}

	var req UpdateRepairStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warnf("Invalid request body for update repair status: %v", err)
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

	err = h.repairHistoryUseCase.UpdateRepairStatus(c.Request.Context(), id, req.Status, userID.(int64), userRole.(string))
	if err != nil {
		h.logger.Errorf("Failed to update repair history status %d: %v", id, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update repair status", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Repair status updated successfully"})
}

// CompleteRepair completes a repair with additional details
func (h *RepairHistoryHandler) CompleteRepair(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid repair history ID"})
		return
	}

	var req CompleteRepairRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warnf("Invalid request body for complete repair: %v", err)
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

	err = h.repairHistoryUseCase.CompleteRepair(c.Request.Context(), id, req.ActualDuration, req.QualityRating, req.CustomerFeedback, userID.(int64), userRole.(string))
	if err != nil {
		h.logger.Errorf("Failed to complete repair %d: %v", id, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to complete repair", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Repair completed successfully"})
}

// GetRepairStats gets repair statistics
func (h *RepairHistoryHandler) GetRepairStats(c *gin.Context) {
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
	var engineerID *int64
	if engineerIDStr := c.Query("engineer_id"); engineerIDStr != "" {
		if id, err := strconv.ParseInt(engineerIDStr, 10, 64); err == nil {
			engineerID = &id
		}
	}

	var customerID *int64
	if customerIDStr := c.Query("customer_id"); customerIDStr != "" {
		if id, err := strconv.ParseInt(customerIDStr, 10, 64); err == nil {
			customerID = &id
		}
	}

	stats, err := h.repairHistoryUseCase.GetRepairStats(c.Request.Context(), engineerID, customerID, userID.(int64), userRole.(string))
	if err != nil {
		h.logger.Errorf("Failed to get repair stats: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get repair stats", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"stats": stats})
}

// GetCostSummary gets cost summary for a date range
func (h *RepairHistoryHandler) GetCostSummary(c *gin.Context) {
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
	var dateFrom *time.Time
	if dateFromStr := c.Query("date_from"); dateFromStr != "" {
		if parsed, err := time.Parse(time.RFC3339, dateFromStr); err == nil {
			dateFrom = &parsed
		}
	}

	var dateTo *time.Time
	if dateToStr := c.Query("date_to"); dateToStr != "" {
		if parsed, err := time.Parse(time.RFC3339, dateToStr); err == nil {
			dateTo = &parsed
		}
	}

	summary, err := h.repairHistoryUseCase.GetCostSummary(c.Request.Context(), dateFrom, dateTo, userID.(int64), userRole.(string))
	if err != nil {
		h.logger.Errorf("Failed to get cost summary: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get cost summary", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"summary": summary})
}
