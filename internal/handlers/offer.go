package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/Olzzhas/baimir-go/internal/entities"
	"github.com/Olzzhas/baimir-go/internal/middleware"
	"github.com/Olzzhas/baimir-go/internal/usecases"
	"github.com/Olzzhas/baimir-go/pkg/logger"
)

// OfferHandler handles HTTP requests for offers
type OfferHandler struct {
	offerUseCase usecases.OfferUseCaseInterface
	logger       *logger.Logger
}

// NewOfferHandler creates a new offer handler
func NewOfferHandler(offerUseCase usecases.OfferUseCaseInterface, logger *logger.Logger) *OfferHandler {
	return &OfferHandler{
		offerUseCase: offerUseCase,
		logger:       logger,
	}
}

// CreateOfferRequest represents the request body for creating an offer
type CreateOfferRequest struct {
	RequestID         int64     `json:"request_id" binding:"required"`
	Price             float64   `json:"price" binding:"required,min=0"`
	Description       string    `json:"description" binding:"required,min=10,max=2000"`
	EstimatedDuration int       `json:"estimated_duration" binding:"required,min=1,max=8760"`
	StartDate         *string   `json:"start_date,omitempty"`
	Attachments       []string  `json:"attachments,omitempty"`
}

// UpdateOfferRequest represents the request body for updating an offer
type UpdateOfferRequest struct {
	Price             float64   `json:"price" binding:"required,min=0"`
	Description       string    `json:"description" binding:"required,min=10,max=2000"`
	EstimatedDuration int       `json:"estimated_duration" binding:"required,min=1,max=8760"`
	StartDate         *string   `json:"start_date,omitempty"`
	Attachments       []string  `json:"attachments,omitempty"`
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
		if parsed, err := time.Parse(time.RFC3339, *req.StartDate); err == nil {
			startDate = &parsed
		} else {
			c.JSON(http.StatusBadRequest, Response{
				Success: false,
				Error:   "Invalid start date format. Use RFC3339 format",
			})
			return
		}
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
		"message": "Offer created successfully",
		"offer":   createdOffer,
	})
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
		if parsed, err := time.Parse(time.RFC3339, *req.StartDate); err == nil {
			startDate = &parsed
		} else {
			c.JSON(http.StatusBadRequest, Response{
				Success: false,
				Error:   "Invalid start date format. Use RFC3339 format",
			})
			return
		}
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
