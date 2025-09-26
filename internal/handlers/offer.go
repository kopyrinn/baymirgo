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

// OfferHandler handles HTTP requests for offers
type OfferHandler struct {
	offerUseCase usecases.OfferUseCaseInterface
	fileUseCase  usecases.FileUseCase
	logger       *logger.Logger
}

// NewOfferHandler creates a new offer handler
func NewOfferHandler(offerUseCase usecases.OfferUseCaseInterface, fileUseCase usecases.FileUseCase, logger *logger.Logger) *OfferHandler {
	return &OfferHandler{
		offerUseCase: offerUseCase,
		fileUseCase:  fileUseCase,
		logger:       logger,
	}
}

// parseFlexibleDate parses date string in multiple formats
func parseFlexibleDate(dateStr string) (*time.Time, error) {
	if dateStr == "" {
		return nil, nil
	}

	// Try multiple date formats
	dateFormats := []string{
		time.RFC3339,           // "2006-01-02T15:04:05Z07:00"
		"2006-01-02T15:04:05Z", // "2006-01-02T15:04:05Z"
		"2006-01-02T15:04:05",  // "2006-01-02T15:04:05"
		"2006-01-02T15:04Z",    // "2006-01-02T15:04Z"
		"2006-01-02T15:04",     // "2006-01-02T15:04"
		"2006-01-02 15:04:05",  // "2006-01-02 15:04:05"
		"2006-01-02 15:04",     // "2006-01-02 15:04"
		"2006-01-02",           // "2006-01-02"
	}

	for _, format := range dateFormats {
		if parsed, err := time.Parse(format, dateStr); err == nil {
			return &parsed, nil
		}
	}

	return nil, fmt.Errorf("invalid date format '%s'. Supported formats: RFC3339 (2006-01-02T15:04:05Z07:00), ISO with seconds (2006-01-02T15:04:05), ISO with minutes (2006-01-02T15:04), or date only (2006-01-02)", dateStr)
}

// CreateOfferRequest represents the request body for creating an offer
type CreateOfferRequest struct {
	RequestID         int64    `json:"request_id" binding:"required"`
	Price             float64  `json:"price" binding:"required,min=0"`
	Description       string   `json:"description" binding:"required,min=10,max=2000"`
	EstimatedDuration int      `json:"estimated_duration" binding:"required,min=1,max=8760"`
	StartDate         *string  `json:"start_date,omitempty"`
	Attachments       []string `json:"attachments,omitempty"`
}

// UpdateOfferRequest represents the request body for updating an offer
type UpdateOfferRequest struct {
	Price             float64  `json:"price" binding:"required,min=0"`
	Description       string   `json:"description" binding:"required,min=10,max=2000"`
	EstimatedDuration int      `json:"estimated_duration" binding:"required,min=1,max=8760"`
	StartDate         *string  `json:"start_date,omitempty"`
	Attachments       []string `json:"attachments,omitempty"`
}

// UpdateOfferStatusRequest represents the request body for updating offer status
type UpdateOfferStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

// CreateOffer creates a new offer
func (h *OfferHandler) CreateOffer(c *gin.Context) {
	var req CreateOfferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "Invalid request data: " + err.Error(),
		})
		return
	}

	// Get user from context
	userID, _ := middleware.GetCurrentUserID(c)
	userRole, _ := middleware.GetCurrentUserRole(c)

	// Only engineers can create offers
	if userRole != "engineer" && userRole != "admin" {
		c.JSON(http.StatusForbidden, Response{
			Success: false,
			Error:   "Only engineers can create offers",
		})
		return
	}

	// Parse start date if provided
	var startDate *time.Time
	if req.StartDate != nil && *req.StartDate != "" {
		parsed, err := parseFlexibleDate(*req.StartDate)
		if err != nil {
			c.JSON(http.StatusBadRequest, Response{
				Success: false,
				Error:   err.Error(),
			})
			return
		}
		startDate = parsed
	}

	// Create offer entity
	offer := &entities.Offer{
		RequestID:         req.RequestID,
		EngineerID:        userID,
		Price:             req.Price,
		Description:       req.Description,
		EstimatedDuration: req.EstimatedDuration,
		StartDate:         startDate,
		Attachments:       req.Attachments,
		Status:            entities.OfferStatusPending,
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}

	// Create offer
	createdOffer, err := h.offerUseCase.CreateOffer(c.Request.Context(), offer)
	if err != nil {
		h.logger.Errorf("Failed to create offer: %v", err)
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "Failed to create offer: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success":        true,
		"message":        "Offer created successfully",
		"offer":          createdOffer,
		"files_count":    0,
		"uploaded_files": []interface{}{},
	})
}

// CreateOfferWithFiles creates a new offer with file attachments
func (h *OfferHandler) CreateOfferWithFiles(c *gin.Context) {
	// Get user from context
	userID, _ := middleware.GetCurrentUserID(c)
	userRole, _ := middleware.GetCurrentUserRole(c)

	// Only engineers can create offers
	if userRole != "engineer" && userRole != "admin" {
		c.JSON(http.StatusForbidden, Response{
			Success: false,
			Error:   "Only engineers can create offers",
		})
		return
	}

	// Parse form data
	requestIDStr := c.PostForm("request_id")
	if requestIDStr == "" {
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "request_id is required",
		})
		return
	}

	requestID, err := strconv.ParseInt(requestIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "Invalid request_id format",
		})
		return
	}

	priceStr := c.PostForm("price")
	if priceStr == "" {
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "price is required",
		})
		return
	}

	price, err := strconv.ParseFloat(priceStr, 64)
	if err != nil || price < 0 {
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "Invalid price format or negative price",
		})
		return
	}

	description := c.PostForm("description")
	if strings.TrimSpace(description) == "" {
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "description is required",
		})
		return
	}

	if len(description) < 10 || len(description) > 2000 {
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "description must be between 10 and 2000 characters",
		})
		return
	}

	estimatedDurationStr := c.PostForm("estimated_duration")
	if estimatedDurationStr == "" {
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "estimated_duration is required",
		})
		return
	}

	estimatedDuration, err := strconv.Atoi(estimatedDurationStr)
	if err != nil || estimatedDuration < 1 || estimatedDuration > 8760 {
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "estimated_duration must be between 1 and 8760 hours",
		})
		return
	}

	// Parse optional start date
	startDateStr := c.PostForm("start_date")
	startDate, err := parseFlexibleDate(startDateStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	// Create offer entity first
	offer := &entities.Offer{
		RequestID:         requestID,
		EngineerID:        userID,
		Price:             price,
		Description:       description,
		EstimatedDuration: estimatedDuration,
		StartDate:         startDate,
		Attachments:       []string{}, // Will be updated after file uploads
		Status:            entities.OfferStatusPending,
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}

	// Create offer
	createdOffer, err := h.offerUseCase.CreateOffer(c.Request.Context(), offer)
	if err != nil {
		h.logger.Errorf("Failed to create offer: %v", err)
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "Failed to create offer: " + err.Error(),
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
			file, err := h.uploadFileForOffer(c, fileHeader, createdOffer.ID, userID, userRole)
			if err != nil {
				h.logger.Warnf("Failed to upload file %s: %v", fileHeader.Filename, err)
				// Continue with other files, don't fail the whole offer
				continue
			}
			uploadedFiles = append(uploadedFiles, file)
			// Add file path to attachments
			attachmentPaths = append(attachmentPaths, file.StoragePath)
		}
	}

	// Update offer with attachment paths if files were uploaded
	if len(attachmentPaths) > 0 {
		// Create updated offer entity with attachments
		updatedOfferEntity := &entities.Offer{
			ID:                createdOffer.ID,
			RequestID:         createdOffer.RequestID,
			EngineerID:        createdOffer.EngineerID,
			Price:             createdOffer.Price,
			Description:       createdOffer.Description,
			EstimatedDuration: createdOffer.EstimatedDuration,
			StartDate:         createdOffer.StartDate,
			Attachments:       attachmentPaths,
			Status:            createdOffer.Status,
			CreatedAt:         createdOffer.CreatedAt,
			UpdatedAt:         time.Now(),
		}

		updatedOffer, err := h.offerUseCase.UpdateOffer(c.Request.Context(), updatedOfferEntity, userID, userRole)
		if err != nil {
			h.logger.Warnf("Failed to update offer with attachments: %v", err)
			// Don't fail the request, offer was created successfully
		} else {
			createdOffer = updatedOffer
		}
	}

	c.JSON(http.StatusCreated, gin.H{
		"success":            true,
		"message":            "Offer created successfully",
		"files_count":        len(uploadedFiles),
		"offer":              createdOffer,
		"uploaded_files":     uploadedFiles,
		"action":             "offer_created",
		"should_close_modal": true,
		"show_notification":  true,
	})
}

// uploadFileForOffer uploads a file and associates it with an offer
func (h *OfferHandler) uploadFileForOffer(c *gin.Context, fileHeader *multipart.FileHeader, offerID int64, userID int64, userRole string) (*entities.File, error) {
	if h.fileUseCase == nil {
		return nil, fmt.Errorf("file upload not supported")
	}

	// Validate file size (100MB limit)
	if fileHeader.Size > 100*1024*1024 {
		return nil, fmt.Errorf("file size exceeds 100MB limit")
	}

	if fileHeader.Size <= 0 {
		return nil, fmt.Errorf("file is empty")
	}

	// Define allowed file types for offers
	allowedTypes := map[string]bool{
		"image/jpeg":         true,
		"image/png":          true,
		"image/gif":          true,
		"image/webp":         true,
		"application/pdf":    true,
		"text/plain":         true,
		"application/msword": true,
		"application/vnd.openxmlformats-officedocument.wordprocessingml.document": true,
		"application/vnd.ms-excel": true,
		"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet": true,
	}

	// Open file to check content type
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
		"offer",
		&offerID,
		"Offer attachment",
		[]string{"offer", "attachment"},
		userID,
		userRole,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to upload file: %w", err)
	}

	return uploadedFile, nil
}

// GetOffer retrieves an offer by ID
func (h *OfferHandler) GetOffer(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "Invalid offer ID",
		})
		return
	}

	// Get user from context
	userID, _ := middleware.GetCurrentUserID(c)
	userRole, _ := middleware.GetCurrentUserRole(c)

	// Get offer
	offer, err := h.offerUseCase.GetOfferByID(c.Request.Context(), id, userID, userRole)
	if err != nil {
		if err.Error() == "offer not found" {
			c.JSON(http.StatusNotFound, Response{
				Success: false,
				Error:   "Offer not found",
			})
			return
		}
		if err.Error() == "access denied" {
			c.JSON(http.StatusForbidden, Response{
				Success: false,
				Error:   "Access denied",
			})
			return
		}
		h.logger.Errorf("Failed to get offer: %v", err)
		c.JSON(http.StatusInternalServerError, Response{
			Success: false,
			Error:   "Failed to get offer",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"offer": offer,
	})
}

// ListOffers lists offers with filtering and pagination
func (h *OfferHandler) ListOffers(c *gin.Context) {
	// Get user from context
	userID, _ := middleware.GetCurrentUserID(c)
	userRole, _ := middleware.GetCurrentUserRole(c)

	// Parse query parameters
	var filter entities.OfferFilter

	if requestIDStr := c.Query("request_id"); requestIDStr != "" {
		if requestID, err := strconv.ParseInt(requestIDStr, 10, 64); err == nil {
			filter.RequestID = &requestID
		}
	}

	if engineerIDStr := c.Query("engineer_id"); engineerIDStr != "" {
		if engineerID, err := strconv.ParseInt(engineerIDStr, 10, 64); err == nil {
			filter.EngineerID = &engineerID
		}
	}

	if statusStr := c.Query("status"); statusStr != "" {
		status := entities.OfferStatus(statusStr)
		if status.IsValid() {
			filter.Status = &status
		}
	}

	if priceMinStr := c.Query("price_min"); priceMinStr != "" {
		if priceMin, err := strconv.ParseFloat(priceMinStr, 64); err == nil {
			filter.PriceMin = &priceMin
		}
	}

	if priceMaxStr := c.Query("price_max"); priceMaxStr != "" {
		if priceMax, err := strconv.ParseFloat(priceMaxStr, 64); err == nil {
			filter.PriceMax = &priceMax
		}
	}

	// Parse pagination
	limit := int64(20) // default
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

	// Get offers
	offers, total, err := h.offerUseCase.ListOffers(c.Request.Context(), filter, userID, userRole)
	if err != nil {
		h.logger.Errorf("Failed to list offers: %v", err)
		c.JSON(http.StatusInternalServerError, Response{
			Success: false,
			Error:   "Failed to list offers",
		})
		return
	}

	// Calculate pagination info
	page := (offset / limit) + 1
	totalPages := (total + limit - 1) / limit

	c.JSON(http.StatusOK, gin.H{
		"offers":      offers,
		"total":       total,
		"page":        page,
		"page_size":   limit,
		"total_pages": totalPages,
	})
}

// GetOffersByRequest gets offers for a specific request
func (h *OfferHandler) GetOffersByRequest(c *gin.Context) {
	requestIDStr := c.Param("id")
	requestID, err := strconv.ParseInt(requestIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "Invalid request ID",
		})
		return
	}

	// Get user from context
	userID, _ := middleware.GetCurrentUserID(c)
	userRole, _ := middleware.GetCurrentUserRole(c)

	// Get offers
	offers, err := h.offerUseCase.GetOffersByRequest(c.Request.Context(), requestID, userID, userRole)
	if err != nil {
		if err.Error() == "access denied" {
			c.JSON(http.StatusForbidden, Response{
				Success: false,
				Error:   "Access denied",
			})
			return
		}
		h.logger.Errorf("Failed to get offers by request: %v", err)
		c.JSON(http.StatusInternalServerError, Response{
			Success: false,
			Error:   "Failed to get offers",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"offers":     offers,
		"request_id": requestID,
		"count":      len(offers),
	})
}

// GetOffersByEngineer gets offers by a specific engineer
func (h *OfferHandler) GetOffersByEngineer(c *gin.Context) {
	engineerIDStr := c.Param("id")
	engineerID, err := strconv.ParseInt(engineerIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "Invalid engineer ID",
		})
		return
	}

	// Get user from context
	userID, _ := middleware.GetCurrentUserID(c)
	userRole, _ := middleware.GetCurrentUserRole(c)

	// Get offers
	offers, err := h.offerUseCase.GetOffersByEngineer(c.Request.Context(), engineerID, userID, userRole)
	if err != nil {
		if err.Error() == "access denied" {
			c.JSON(http.StatusForbidden, Response{
				Success: false,
				Error:   "Access denied",
			})
			return
		}
		h.logger.Errorf("Failed to get offers by engineer: %v", err)
		c.JSON(http.StatusInternalServerError, Response{
			Success: false,
			Error:   "Failed to get offers",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"offers":      offers,
		"engineer_id": engineerID,
		"count":       len(offers),
	})
}

// GetMyOffers gets offers for the current engineer with request and machine details
func (h *OfferHandler) GetMyOffers(c *gin.Context) {
	// Get user from context
	userID, _ := middleware.GetCurrentUserID(c)
	userRole, _ := middleware.GetCurrentUserRole(c)

	// Only engineers can access this endpoint
	if userRole != "engineer" {
		c.JSON(http.StatusForbidden, Response{
			Success: false,
			Error:   "Only engineers can access this endpoint",
		})
		return
	}

	// Get offers for current engineer with details
	offers, err := h.offerUseCase.GetOffersByEngineerWithDetails(c.Request.Context(), userID, userID, userRole)
	if err != nil {
		h.logger.Errorf("Failed to get my offers with details: %v", err)
		c.JSON(http.StatusInternalServerError, Response{
			Success: false,
			Error:   "Failed to get offers",
		})
		return
	}

	// Group offers by status for better overview
	offersByStatus := make(map[string][]*entities.Offer)
	for _, offer := range offers {
		status := string(offer.Status)
		offersByStatus[status] = append(offersByStatus[status], offer)
	}

	c.JSON(http.StatusOK, gin.H{
		"offers":           offers,
		"offers_by_status": offersByStatus,
		"total_count":      len(offers),
		"engineer_id":      userID,
	})
}

// UpdateOffer updates an existing offer
func (h *OfferHandler) UpdateOffer(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "Invalid offer ID",
		})
		return
	}

	var req UpdateOfferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "Invalid request data: " + err.Error(),
		})
		return
	}

	// Get user from context
	userID, _ := middleware.GetCurrentUserID(c)
	userRole, _ := middleware.GetCurrentUserRole(c)

	// Parse start date if provided
	var startDate *time.Time
	if req.StartDate != nil && *req.StartDate != "" {
		parsed, err := parseFlexibleDate(*req.StartDate)
		if err != nil {
			c.JSON(http.StatusBadRequest, Response{
				Success: false,
				Error:   err.Error(),
			})
			return
		}
		startDate = parsed
	}

	// Create updated offer entity
	offer := &entities.Offer{
		ID:                id,
		Price:             req.Price,
		Description:       req.Description,
		EstimatedDuration: req.EstimatedDuration,
		StartDate:         startDate,
		Attachments:       req.Attachments,
		UpdatedAt:         time.Now(),
	}

	// Update offer
	updatedOffer, err := h.offerUseCase.UpdateOffer(c.Request.Context(), offer, userID, userRole)
	if err != nil {
		if err.Error() == "offer not found" {
			c.JSON(http.StatusNotFound, Response{
				Success: false,
				Error:   "Offer not found",
			})
			return
		}
		if err.Error() == "access denied" {
			c.JSON(http.StatusForbidden, Response{
				Success: false,
				Error:   "Access denied",
			})
			return
		}
		h.logger.Errorf("Failed to update offer: %v", err)
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "Failed to update offer: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Offer updated successfully",
		"offer":   updatedOffer,
	})
}

// DeleteOffer deletes an offer
func (h *OfferHandler) DeleteOffer(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "Invalid offer ID",
		})
		return
	}

	// Get user from context
	userID, _ := middleware.GetCurrentUserID(c)
	userRole, _ := middleware.GetCurrentUserRole(c)

	// Delete offer
	err = h.offerUseCase.DeleteOffer(c.Request.Context(), id, userID, userRole)
	if err != nil {
		if err.Error() == "offer not found" {
			c.JSON(http.StatusNotFound, Response{
				Success: false,
				Error:   "Offer not found",
			})
			return
		}
		if err.Error() == "access denied" {
			c.JSON(http.StatusForbidden, Response{
				Success: false,
				Error:   "Access denied",
			})
			return
		}
		h.logger.Errorf("Failed to delete offer: %v", err)
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "Failed to delete offer: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Offer deleted successfully",
	})
}

// AcceptOffer accepts an offer
func (h *OfferHandler) AcceptOffer(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "Invalid offer ID",
		})
		return
	}

	// Get user from context
	userID, _ := middleware.GetCurrentUserID(c)

	// Accept offer
	err = h.offerUseCase.AcceptOffer(c.Request.Context(), id, userID)
	if err != nil {
		if err.Error() == "offer not found" {
			c.JSON(http.StatusNotFound, Response{
				Success: false,
				Error:   "Offer not found",
			})
			return
		}
		h.logger.Errorf("Failed to accept offer: %v", err)
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "Failed to accept offer: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Offer accepted successfully",
	})
}

// RejectOffer rejects an offer
func (h *OfferHandler) RejectOffer(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "Invalid offer ID",
		})
		return
	}

	// Get user from context
	userID, _ := middleware.GetCurrentUserID(c)

	// Reject offer
	err = h.offerUseCase.RejectOffer(c.Request.Context(), id, userID)
	if err != nil {
		if err.Error() == "offer not found" {
			c.JSON(http.StatusNotFound, Response{
				Success: false,
				Error:   "Offer not found",
			})
			return
		}
		h.logger.Errorf("Failed to reject offer: %v", err)
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "Failed to reject offer: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Offer rejected successfully",
	})
}

// WithdrawOffer withdraws an offer
func (h *OfferHandler) WithdrawOffer(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "Invalid offer ID",
		})
		return
	}

	// Get user from context
	userID, _ := middleware.GetCurrentUserID(c)

	// Withdraw offer
	err = h.offerUseCase.WithdrawOffer(c.Request.Context(), id, userID)
	if err != nil {
		if err.Error() == "offer not found" {
			c.JSON(http.StatusNotFound, Response{
				Success: false,
				Error:   "Offer not found",
			})
			return
		}
		h.logger.Errorf("Failed to withdraw offer: %v", err)
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "Failed to withdraw offer: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Offer withdrawn successfully",
	})
}

// GetOfferStats gets offer statistics
func (h *OfferHandler) GetOfferStats(c *gin.Context) {
	// Get user from context
	userID, _ := middleware.GetCurrentUserID(c)
	userRole, _ := middleware.GetCurrentUserRole(c)

	// Parse engineer ID if provided
	var engineerID *int64
	if engineerIDStr := c.Query("engineer_id"); engineerIDStr != "" {
		if parsedID, err := strconv.ParseInt(engineerIDStr, 10, 64); err == nil {
			engineerID = &parsedID
		}
	}

	// Get stats
	stats, err := h.offerUseCase.GetOfferStats(c.Request.Context(), engineerID, userID, userRole)
	if err != nil {
		if err.Error() == "access denied" {
			c.JSON(http.StatusForbidden, Response{
				Success: false,
				Error:   "Access denied",
			})
			return
		}
		h.logger.Errorf("Failed to get offer stats: %v", err)
		c.JSON(http.StatusInternalServerError, Response{
			Success: false,
			Error:   "Failed to get offer stats",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"stats":       stats,
		"engineer_id": engineerID,
	})
}
