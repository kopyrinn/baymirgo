package handlers

import (
	"fmt"
	"mime/multipart"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Olzzhas/baimir-go/internal/entities"
	"github.com/Olzzhas/baimir-go/internal/middleware"
	"github.com/Olzzhas/baimir-go/internal/usecases"
	"github.com/Olzzhas/baimir-go/pkg/logger"
	"github.com/gin-gonic/gin"
)

// RequestHandler handles request-related HTTP requests
type RequestHandler struct {
	requestUseCase *usecases.RequestUseCaseImpl
	machineUseCase *usecases.MachineUseCaseImpl
	fileUseCase    usecases.FileUseCase
	logger         *logger.Logger
}

// NewRequestHandler creates a new request handler
func NewRequestHandler(requestUseCase *usecases.RequestUseCaseImpl, machineUseCase *usecases.MachineUseCaseImpl, logger *logger.Logger) *RequestHandler {
	return &RequestHandler{
		requestUseCase: requestUseCase,
		machineUseCase: machineUseCase,
		logger:         logger,
	}
}

// NewRequestHandlerWithFiles creates a new request handler with file support
func NewRequestHandlerWithFiles(requestUseCase *usecases.RequestUseCaseImpl, machineUseCase *usecases.MachineUseCaseImpl, fileUseCase usecases.FileUseCase, logger *logger.Logger) *RequestHandler {
	return &RequestHandler{
		requestUseCase: requestUseCase,
		machineUseCase: machineUseCase,
		fileUseCase:    fileUseCase,
		logger:         logger,
	}
}

// RequestResponse represents request response
type RequestResponse struct {
	ID                             int64                    `json:"id"`
	CustomerID                     int64                    `json:"customer_id"`
	MachineID                      int64                    `json:"machine_id"`
	TargetEngineerID               *int64                   `json:"target_engineer_id,omitempty"`
	SourceAvailabilitySlotID       *int64                   `json:"source_availability_slot_id,omitempty"`
	RequestSource                  entities.RequestSource   `json:"request_source"`
	Title                          string                   `json:"title"`
	Description                    string                   `json:"description"`
	Status                         entities.RequestStatus   `json:"status"`
	Priority                       entities.RequestPriority `json:"priority"`
	Location                       string                   `json:"location"`
	Attachments                    []string                 `json:"attachments"`
	Budget                         *float64                 `json:"budget,omitempty"`
	Deadline                       *time.Time               `json:"deadline,omitempty"`
	EngineerResponseMessage        string                   `json:"engineer_response_message,omitempty"`
	EngineerProposedPrice          *float64                 `json:"engineer_proposed_price,omitempty"`
	EngineerEstimatedDurationHours *int                     `json:"engineer_estimated_duration_hours,omitempty"`
	EngineerProposedStartDate      *time.Time               `json:"engineer_proposed_start_date,omitempty"`
	EngineerResponseAt             *time.Time               `json:"engineer_response_at,omitempty"`
	CreatedAt                      time.Time                `json:"created_at"`
	UpdatedAt                      time.Time                `json:"updated_at"`
	Customer                       *UserResponse            `json:"customer,omitempty"`
	Machine                        *MachineResponse         `json:"machine,omitempty"`
}

// RequestListResponse represents paginated request list response
type RequestListResponse struct {
	Requests   []*RequestResponse `json:"requests"`
	Total      int64              `json:"total"`
	Page       int                `json:"page"`
	PageSize   int                `json:"page_size"`
	TotalPages int                `json:"total_pages"`
}

// UpdateStatusRequest represents request to update status
type UpdateStatusRequest struct {
	Status entities.RequestStatus `json:"status" validate:"required"`
}

type AvailabilityResponseRequest struct {
	Status                 entities.RequestStatus `json:"status" validate:"required"`
	Message                string                 `json:"message"`
	ProposedPrice          *float64               `json:"proposed_price,omitempty"`
	EstimatedDurationHours *int                   `json:"estimated_duration_hours,omitempty"`
	ProposedStartDate      *time.Time             `json:"proposed_start_date,omitempty"`
}

// convertMachineToResponse converts entities.Machine to MachineResponse
func convertMachineToResponse(machine *entities.Machine) *MachineResponse {
	if machine == nil {
		return nil
	}
	return &MachineResponse{
		ID:           machine.ID,
		OwnerID:      machine.OwnerID,
		Manufacturer: machine.Manufacturer,
		Country:      machine.Country,
		Model:        machine.Model,
		Year:         machine.Year,
		Description:  machine.Description,
		SerialNumber: machine.SerialNumber,
		Attachments:  machine.Attachments,
		Archived:     machine.Archived,
		CreatedAt:    machine.CreatedAt,
		UpdatedAt:    machine.UpdatedAt,
	}
}

func convertRequestToResponse(request *entities.Request, machine *MachineResponse) *RequestResponse {
	if request == nil {
		return nil
	}

	return &RequestResponse{
		ID:                             request.ID,
		CustomerID:                     request.CustomerID,
		MachineID:                      request.MachineID,
		TargetEngineerID:               request.TargetEngineerID,
		SourceAvailabilitySlotID:       request.SourceAvailabilitySlotID,
		RequestSource:                  request.RequestSource,
		Title:                          request.Title,
		Description:                    request.Description,
		Status:                         request.Status,
		Priority:                       request.Priority,
		Location:                       request.Location,
		Attachments:                    request.Attachments,
		Budget:                         request.Budget,
		Deadline:                       request.Deadline,
		EngineerResponseMessage:        request.EngineerResponseMessage,
		EngineerProposedPrice:          request.EngineerProposedPrice,
		EngineerEstimatedDurationHours: request.EngineerEstimatedDurationHours,
		EngineerProposedStartDate:      request.EngineerProposedStartDate,
		EngineerResponseAt:             request.EngineerResponseAt,
		CreatedAt:                      request.CreatedAt,
		UpdatedAt:                      request.UpdatedAt,
		Machine:                        machine,
	}
}

// CreateRequest handles POST /requests
func (h *RequestHandler) CreateRequest(c *gin.Context) {
	var req usecases.CreateRequestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warnf("Invalid create request request: %v", err)
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "Invalid request data: " + err.Error(),
		})
		return
	}

	// Get user from context
	userID, _ := middleware.GetCurrentUserID(c)
	userRole, _ := middleware.GetCurrentUserRole(c)

	// Only customers can create requests (or admins for testing)
	if userRole != "customer" && userRole != "admin" {
		c.JSON(http.StatusForbidden, Response{
			Success: false,
			Error:   "Only customers can create repair requests",
		})
		return
	}

	// Set customer ID from authenticated user (unless admin)
	if userRole == "customer" {
		req.CustomerID = userID
	}

	// Create request
	request, err := h.requestUseCase.CreateRequest(c.Request.Context(), &req)
	if err != nil {
		h.logger.Errorf("Failed to create request: %v", err)
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	// Return created request
	c.JSON(http.StatusCreated, gin.H{
		"request": convertRequestToResponse(request, nil),
		"message": "Request created successfully",
	})
}

// CreateRequestWithFiles handles POST /requests/with-files (multipart form)
func (h *RequestHandler) CreateRequestWithFiles(c *gin.Context) {
	// Parse multipart form
	err := c.Request.ParseMultipartForm(100 << 20) // 100MB max
	if err != nil {
		h.logger.Warnf("Failed to parse multipart form: %v", err)
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "Failed to parse form data: " + err.Error(),
		})
		return
	}

	// Get user from context
	userID, _ := middleware.GetCurrentUserID(c)
	userRole, _ := middleware.GetCurrentUserRole(c)

	// Only customers can create requests (or admins for testing)
	if userRole != "customer" && userRole != "admin" {
		c.JSON(http.StatusForbidden, Response{
			Success: false,
			Error:   "Only customers can create repair requests",
		})
		return
	}

	// Parse form fields
	machineIDStr := c.PostForm("machine_id")
	if machineIDStr == "" {
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "machine_id is required",
		})
		return
	}

	machineID, err := strconv.ParseInt(machineIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "Invalid machine_id",
		})
		return
	}

	title := strings.TrimSpace(c.PostForm("title"))
	if title == "" {
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "title is required",
		})
		return
	}

	description := strings.TrimSpace(c.PostForm("description"))
	if description == "" {
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "description is required",
		})
		return
	}

	priority := c.PostForm("priority")
	if priority == "" {
		priority = "medium" // default
	}

	location := strings.TrimSpace(c.PostForm("location"))
	if location == "" {
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "location is required",
		})
		return
	}

	// Parse optional fields
	var budget *float64
	if budgetStr := c.PostForm("budget"); budgetStr != "" {
		if parsedBudget, err := strconv.ParseFloat(budgetStr, 64); err == nil {
			budget = &parsedBudget
		}
	}

	var deadline *time.Time
	if deadlineStr := c.PostForm("deadline"); deadlineStr != "" {
		if parsedDeadline, err := time.Parse(time.RFC3339, deadlineStr); err == nil {
			deadline = &parsedDeadline
		}
	}

	var targetEngineerID *int64
	if targetEngineerIDStr := c.PostForm("target_engineer_id"); targetEngineerIDStr != "" {
		if parsedTargetEngineerID, err := strconv.ParseInt(targetEngineerIDStr, 10, 64); err == nil {
			targetEngineerID = &parsedTargetEngineerID
		}
	}

	var sourceAvailabilitySlotID *int64
	if sourceAvailabilitySlotIDStr := c.PostForm("source_availability_slot_id"); sourceAvailabilitySlotIDStr != "" {
		if parsedSlotID, err := strconv.ParseInt(sourceAvailabilitySlotIDStr, 10, 64); err == nil {
			sourceAvailabilitySlotID = &parsedSlotID
		}
	}

	requestSource := entities.RequestSource(strings.TrimSpace(c.PostForm("request_source")))

	// Create request first
	req := usecases.CreateRequestRequest{
		CustomerID:               userID,
		MachineID:                machineID,
		TargetEngineerID:         targetEngineerID,
		SourceAvailabilitySlotID: sourceAvailabilitySlotID,
		RequestSource:            requestSource,
		Title:                    title,
		Description:              description,
		Priority:                 entities.RequestPriority(priority),
		Location:                 location,
		Budget:                   budget,
		Deadline:                 deadline,
	}

	// Create request
	createdRequest, err := h.requestUseCase.CreateRequest(c.Request.Context(), &req)
	if err != nil {
		h.logger.Errorf("Failed to create request: %v", err)
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "Failed to create request: " + err.Error(),
		})
		return
	}

	// Handle file uploads if any
	var uploadedFiles []*entities.File
	var attachmentPaths []string
	form := c.Request.MultipartForm
	if form != nil && form.File != nil {
		files := form.File["files"]
		for _, fileHeader := range files {
			// Upload each file
			file, err := h.uploadFileForRequest(c, fileHeader, createdRequest.ID, userID, userRole)
			if err != nil {
				h.logger.Warnf("Failed to upload file %s: %v", fileHeader.Filename, err)
				// Continue with other files, don't fail the whole request
				continue
			}
			uploadedFiles = append(uploadedFiles, file)
			// Add file path to attachments
			attachmentPaths = append(attachmentPaths, file.StoragePath)
		}
	}

	// Update request with attachment paths if files were uploaded
	if len(attachmentPaths) > 0 {
		updateReq := &usecases.UpdateRequestRequest{
			Attachments: attachmentPaths,
		}
		updatedRequest, err := h.requestUseCase.UpdateRequest(c.Request.Context(), createdRequest.ID, updateReq)
		if err != nil {
			h.logger.Warnf("Failed to update request with attachments: %v", err)
			// Don't fail the whole request, just log the warning
		} else {
			createdRequest = updatedRequest
		}
	}

	c.JSON(http.StatusCreated, gin.H{
		"request":        convertRequestToResponse(createdRequest, nil),
		"message":        "Request created successfully",
		"uploaded_files": uploadedFiles,
		"files_count":    len(uploadedFiles),
	})
}

// GetRequest handles GET /requests/:id
func (h *RequestHandler) GetRequest(c *gin.Context) {
	idStr := c.Param("id")
	requestID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "Invalid request ID",
		})
		return
	}

	// Get request
	request, err := h.requestUseCase.GetRequestByID(c.Request.Context(), requestID)
	if err != nil {
		h.logger.Errorf("Failed to get request %d: %v", requestID, err)
		c.JSON(http.StatusNotFound, Response{
			Success: false,
			Error:   "Request not found",
		})
		return
	}

	// Check permissions
	userID, _ := middleware.GetCurrentUserID(c)
	userRole, _ := middleware.GetCurrentUserRole(c)

	if userRole == "customer" && request.CustomerID != userID {
		c.JSON(http.StatusForbidden, Response{
			Success: false,
			Error:   "You can only view your own requests",
		})
		return
	}

	// Return request
	c.JSON(http.StatusOK, gin.H{"request": convertRequestToResponse(request, nil)})
}

// UpdateRequest handles PUT /requests/:id
func (h *RequestHandler) UpdateRequest(c *gin.Context) {
	idStr := c.Param("id")
	requestID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "Invalid request ID",
		})
		return
	}

	var req usecases.UpdateRequestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warnf("Invalid update request request: %v", err)
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "Invalid request data: " + err.Error(),
		})
		return
	}

	// Get current request for permission check
	currentRequest, err := h.requestUseCase.GetRequestByID(c.Request.Context(), requestID)
	if err != nil {
		h.logger.Errorf("Failed to get request %d: %v", requestID, err)
		c.JSON(http.StatusNotFound, Response{
			Success: false,
			Error:   "Request not found",
		})
		return
	}

	// Check permissions
	userID, _ := middleware.GetCurrentUserID(c)
	userRole, _ := middleware.GetCurrentUserRole(c)

	if userRole == "customer" && currentRequest.CustomerID != userID {
		c.JSON(http.StatusForbidden, Response{
			Success: false,
			Error:   "You can only update your own requests",
		})
		return
	}

	// Update request
	request, err := h.requestUseCase.UpdateRequest(c.Request.Context(), requestID, &req)
	if err != nil {
		h.logger.Errorf("Failed to update request %d: %v", requestID, err)
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	// Return updated request
	c.JSON(http.StatusOK, gin.H{
		"request": convertRequestToResponse(request, nil),
		"message": "Request updated successfully",
	})
}

// UpdateRequestStatus handles PUT /requests/:id/status
func (h *RequestHandler) UpdateRequestStatus(c *gin.Context) {
	idStr := c.Param("id")
	requestID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "Invalid request ID",
		})
		return
	}

	var req UpdateStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warnf("Invalid update status request: %v", err)
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "Invalid request data: " + err.Error(),
		})
		return
	}

	// Get user from context
	userID, _ := middleware.GetCurrentUserID(c)

	// Update status
	if err := h.requestUseCase.UpdateRequestStatus(c.Request.Context(), requestID, req.Status, userID); err != nil {
		h.logger.Errorf("Failed to update request status %d: %v", requestID, err)
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Request status updated successfully",
	})
}

// RespondToAvailabilityRequest handles POST /requests/:id/availability-response
func (h *RequestHandler) RespondToAvailabilityRequest(c *gin.Context) {
	idStr := c.Param("id")
	requestID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "Invalid request ID",
		})
		return
	}

	var req AvailabilityResponseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warnf("Invalid availability response request: %v", err)
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "Invalid request data: " + err.Error(),
		})
		return
	}

	userID, _ := middleware.GetCurrentUserID(c)
	request, err := h.requestUseCase.RespondToAvailabilityRequest(c.Request.Context(), requestID, userID, &usecases.RespondToAvailabilityRequest{
		Status:                 req.Status,
		Message:                req.Message,
		ProposedPrice:          req.ProposedPrice,
		EstimatedDurationHours: req.EstimatedDurationHours,
		ProposedStartDate:      req.ProposedStartDate,
	})
	if err != nil {
		h.logger.Errorf("Failed to respond to availability request %d: %v", requestID, err)
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Availability request response saved successfully",
		"request": convertRequestToResponse(request, nil),
	})
}

// DeleteRequest handles DELETE /requests/:id
func (h *RequestHandler) DeleteRequest(c *gin.Context) {
	idStr := c.Param("id")
	requestID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "Invalid request ID",
		})
		return
	}

	// Get user from context
	userID, _ := middleware.GetCurrentUserID(c)

	// Delete request
	if err := h.requestUseCase.DeleteRequest(c.Request.Context(), requestID, userID); err != nil {
		h.logger.Errorf("Failed to delete request %d: %v", requestID, err)
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Request deleted successfully",
	})
}

// ListRequests handles GET /requests
func (h *RequestHandler) ListRequests(c *gin.Context) {
	// Parse query parameters
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	customerIDStr := c.Query("customer_id")
	machineIDStr := c.Query("machine_id")
	targetEngineerIDStr := c.Query("target_engineer_id")
	sourceAvailabilitySlotIDStr := c.Query("source_availability_slot_id")
	statusStr := c.Query("status")
	priorityStr := c.Query("priority")
	requestSourceStr := strings.TrimSpace(c.Query("request_source"))
	search := c.Query("search")
	dateFromStr := c.Query("date_from")
	dateToStr := c.Query("date_to")

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	// Parse filters
	var customerID, machineID, targetEngineerID, sourceAvailabilitySlotID *int64
	if customerIDStr != "" {
		if id, err := strconv.ParseInt(customerIDStr, 10, 64); err == nil {
			customerID = &id
		}
	}
	if machineIDStr != "" {
		if id, err := strconv.ParseInt(machineIDStr, 10, 64); err == nil {
			machineID = &id
		}
	}
	if targetEngineerIDStr != "" {
		if id, err := strconv.ParseInt(targetEngineerIDStr, 10, 64); err == nil {
			targetEngineerID = &id
		}
	}
	if sourceAvailabilitySlotIDStr != "" {
		if id, err := strconv.ParseInt(sourceAvailabilitySlotIDStr, 10, 64); err == nil {
			sourceAvailabilitySlotID = &id
		}
	}

	var status *entities.RequestStatus
	if statusStr != "" {
		s := entities.RequestStatus(statusStr)
		if s.IsValid() {
			status = &s
		}
	}

	var priority *entities.RequestPriority
	if priorityStr != "" {
		p := entities.RequestPriority(priorityStr)
		if p.IsValid() {
			priority = &p
		}
	}

	var requestSource *entities.RequestSource
	if requestSourceStr != "" {
		source := entities.RequestSource(requestSourceStr)
		if source.IsValid() {
			requestSource = &source
		}
	}

	var dateFrom, dateTo *time.Time
	if dateFromStr != "" {
		if parsed, err := time.Parse("2006-01-02", dateFromStr); err == nil {
			dateFrom = &parsed
		}
	}
	if dateToStr != "" {
		if parsed, err := time.Parse("2006-01-02", dateToStr); err == nil {
			dateTo = &parsed
		}
	}

	// Create filter
	filter := entities.RequestFilter{
		CustomerID:               customerID,
		MachineID:                machineID,
		TargetEngineerID:         targetEngineerID,
		SourceAvailabilitySlotID: sourceAvailabilitySlotID,
		Status:                   status,
		Priority:                 priority,
		RequestSource:            requestSource,
		Search:                   search,
		DateFrom:                 dateFrom,
		DateTo:                   dateTo,
		Limit:                    int64(pageSize),
		Offset:                   int64((page - 1) * pageSize),
	}

	// Get user from context
	userID, _ := middleware.GetCurrentUserID(c)
	userRole, _ := middleware.GetCurrentUserRole(c)

	// Get requests
	requests, total, err := h.requestUseCase.ListRequests(c.Request.Context(), filter, userID, userRole)
	if err != nil {
		h.logger.Errorf("Failed to list requests: %v", err)
		c.JSON(http.StatusInternalServerError, Response{
			Success: false,
			Error:   "Failed to retrieve requests",
		})
		return
	}

	// Convert to response format with machine information
	requestResponses := make([]*RequestResponse, len(requests))
	for i, request := range requests {
		// Get machine information
		var machineResponse *MachineResponse
		if h.machineUseCase != nil {
			machine, err := h.machineUseCase.GetMachineByID(c.Request.Context(), request.MachineID)
			if err != nil {
				h.logger.Warnf("Failed to get machine %d for request %d: %v", request.MachineID, request.ID, err)
				// Continue without machine info rather than failing the whole request
			} else {
				machineResponse = convertMachineToResponse(machine)
			}
		}

		requestResponses[i] = convertRequestToResponse(request, machineResponse)
	}

	totalPages := int((total + int64(pageSize) - 1) / int64(pageSize))

	c.JSON(http.StatusOK, RequestListResponse{
		Requests:   requestResponses,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	})
}

// GetRequestsByStatus handles GET /requests/status/:status
func (h *RequestHandler) GetRequestsByStatus(c *gin.Context) {
	statusStr := c.Param("status")
	status := entities.RequestStatus(statusStr)

	if !status.IsValid() {
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "Invalid status: " + statusStr,
		})
		return
	}

	// Parse pagination
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	limit := int64(pageSize)
	offset := int64((page - 1) * pageSize)

	// Get user from context
	userID, _ := middleware.GetCurrentUserID(c)
	userRole, _ := middleware.GetCurrentUserRole(c)

	// Get requests by status
	requests, err := h.requestUseCase.GetRequestsByStatus(c.Request.Context(), status, userID, userRole, limit, offset)
	if err != nil {
		h.logger.Errorf("Failed to get requests by status: %v", err)
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	// Convert to response format with machine information
	requestResponses := make([]*RequestResponse, len(requests))
	for i, request := range requests {
		// Get machine information
		var machineResponse *MachineResponse
		if h.machineUseCase != nil {
			machine, err := h.machineUseCase.GetMachineByID(c.Request.Context(), request.MachineID)
			if err != nil {
				h.logger.Warnf("Failed to get machine %d for request %d: %v", request.MachineID, request.ID, err)
				// Continue without machine info rather than failing the whole request
			} else {
				machineResponse = convertMachineToResponse(machine)
			}
		}

		requestResponses[i] = convertRequestToResponse(request, machineResponse)
	}

	c.JSON(http.StatusOK, gin.H{
		"requests":  requestResponses,
		"status":    status,
		"page":      page,
		"page_size": pageSize,
		"count":     len(requestResponses),
	})
}

// uploadFileForRequest uploads a file and associates it with a request
func (h *RequestHandler) uploadFileForRequest(c *gin.Context, fileHeader *multipart.FileHeader, requestID int64, userID int64, userRole string) (*entities.File, error) {
	if h.fileUseCase == nil {
		return nil, fmt.Errorf("file upload not supported")
	}

	// Validate file type
	allowedTypes := map[string]bool{
		"image/jpeg":         true,
		"image/png":          true,
		"image/gif":          true,
		"image/webp":         true,
		"application/pdf":    true,
		"application/msword": true,
		"application/vnd.openxmlformats-officedocument.wordprocessingml.document": true,
		"application/vnd.ms-excel": true,
		"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet": true,
		"text/plain":      true,
		"video/mp4":       true,
		"video/avi":       true,
		"video/quicktime": true,
	}

	// Open file to detect MIME type
	file, err := fileHeader.Open()
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	// Read first 512 bytes to detect content type
	buffer := make([]byte, 512)
	_, err = file.Read(buffer)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	mimeType := http.DetectContentType(buffer)
	if !allowedTypes[mimeType] {
		return nil, fmt.Errorf("file type not allowed: %s", mimeType)
	}

	// Upload file
	uploadedFile, err := h.fileUseCase.UploadFile(
		c.Request.Context(),
		fileHeader,
		"request",
		&requestID,
		"Request attachment",
		[]string{"request", "attachment"},
		userID,
		userRole,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to upload file: %w", err)
	}

	return uploadedFile, nil
}

// CompleteWork handles POST /requests/:id/complete-work
func (h *RequestHandler) CompleteWork(c *gin.Context) {
	// Parse request ID
	idStr := c.Param("id")
	requestID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "Invalid request ID",
		})
		return
	}

	// Parse request body
	var req usecases.CompleteWorkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warnf("Invalid complete work request: %v", err)
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "Invalid request data: " + err.Error(),
		})
		return
	}

	// Get user from context
	userID, _ := middleware.GetCurrentUserID(c)
	userRole, _ := middleware.GetCurrentUserRole(c)

	// Only engineers can complete work
	if userRole != "engineer" {
		c.JSON(http.StatusForbidden, Response{
			Success: false,
			Error:   "Only engineers can complete work",
		})
		return
	}

	// Complete work through use case
	repairHistory, err := h.requestUseCase.CompleteWork(c.Request.Context(), requestID, &req, userID, userRole)
	if err != nil {
		h.logger.Errorf("Failed to complete work for request %d: %v", requestID, err)
		c.JSON(http.StatusInternalServerError, Response{
			Success: false,
			Error:   "Failed to complete work: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success":        true,
		"message":        "Work completed successfully",
		"repair_history": repairHistory,
	})
}
