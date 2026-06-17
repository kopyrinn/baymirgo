package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/Olzzhas/baimir-go/internal/entities"
	"github.com/Olzzhas/baimir-go/internal/middleware"
	"github.com/Olzzhas/baimir-go/internal/usecases"
	"github.com/Olzzhas/baimir-go/pkg/logger"
	"github.com/gin-gonic/gin"
)

// EngineerAvailabilityHandler handles engineer availability slot HTTP requests.
type EngineerAvailabilityHandler struct {
	useCase *usecases.EngineerAvailabilityUseCaseImpl
	logger  *logger.Logger
}

type engineerAvailabilityRequest struct {
	StartDate    string   `json:"start_date" binding:"required"`
	EndDate      string   `json:"end_date" binding:"required"`
	ServiceTypes []string `json:"service_types" binding:"required"`
	MachineIDs   []int64  `json:"machine_ids" binding:"required"`
	Note         string   `json:"note"`
}

type engineerAvailabilityMachineResponse struct {
	ID             int64  `json:"id"`
	Manufacturer   string `json:"manufacturer"`
	Country        string `json:"country"`
	Model          string `json:"model"`
	Year           int    `json:"year"`
	SerialNumber   string `json:"serial_number"`
	ApprovalStatus string `json:"approval_status"`
}

type engineerAvailabilityResponse struct {
	ID           int64                                  `json:"id"`
	EngineerID   int64                                  `json:"engineer_id"`
	StartDate    string                                 `json:"start_date"`
	EndDate      string                                 `json:"end_date"`
	ServiceTypes []string                               `json:"service_types"`
	MachineIDs   []int64                                `json:"machine_ids"`
	Machines     []*engineerAvailabilityMachineResponse `json:"machines"`
	Note         string                                 `json:"note"`
	CreatedAt    string                                 `json:"created_at"`
	UpdatedAt    string                                 `json:"updated_at"`
}

// NewEngineerAvailabilityHandler creates a new engineer availability handler.
func NewEngineerAvailabilityHandler(useCase *usecases.EngineerAvailabilityUseCaseImpl, logger *logger.Logger) *EngineerAvailabilityHandler {
	return &EngineerAvailabilityHandler{
		useCase: useCase,
		logger:  logger,
	}
}

// CreateMyAvailability handles POST /engineers/me/availability.
func (h *EngineerAvailabilityHandler) CreateMyAvailability(c *gin.Context) {
	engineerID, exists := middleware.GetCurrentUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, Response{Success: false, Error: "authentication required"})
		return
	}

	var req engineerAvailabilityRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{Success: false, Error: "invalid request data"})
		return
	}

	startDate, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{Success: false, Error: "invalid start_date"})
		return
	}

	endDate, err := time.Parse("2006-01-02", req.EndDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{Success: false, Error: "invalid end_date"})
		return
	}

	slot, err := h.useCase.Create(c.Request.Context(), engineerID, &usecases.CreateEngineerAvailabilityRequest{
		StartDate:    startDate,
		EndDate:      endDate,
		ServiceTypes: req.ServiceTypes,
		MachineIDs:   req.MachineIDs,
		Note:         req.Note,
	})
	if err != nil {
		h.logger.Errorf("Failed to create engineer availability slot: %v", err)
		c.JSON(http.StatusBadRequest, Response{Success: false, Error: err.Error(), Message: err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"slot":    buildEngineerAvailabilityResponse(slot),
		"message": "Engineer availability slot created successfully",
	})
}

// ListMyAvailability handles GET /engineers/me/availability.
func (h *EngineerAvailabilityHandler) ListMyAvailability(c *gin.Context) {
	engineerID, exists := middleware.GetCurrentUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, Response{Success: false, Error: "authentication required"})
		return
	}

	slots, err := h.useCase.ListMySlots(c.Request.Context(), engineerID)
	if err != nil {
		h.logger.Errorf("Failed to list engineer availability slots: %v", err)
		c.JSON(http.StatusInternalServerError, Response{Success: false, Error: "failed to list availability slots"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"slots":       buildEngineerAvailabilityResponses(slots),
		"engineer_id": engineerID,
		"count":       len(slots),
	})
}

// UpdateMyAvailability handles PUT /engineers/me/availability/:id.
func (h *EngineerAvailabilityHandler) UpdateMyAvailability(c *gin.Context) {
	engineerID, exists := middleware.GetCurrentUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, Response{Success: false, Error: "authentication required"})
		return
	}

	slotID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{Success: false, Error: "invalid availability slot ID"})
		return
	}

	var req engineerAvailabilityRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{Success: false, Error: "invalid request data"})
		return
	}

	startDate, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{Success: false, Error: "invalid start_date"})
		return
	}

	endDate, err := time.Parse("2006-01-02", req.EndDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{Success: false, Error: "invalid end_date"})
		return
	}

	slot, err := h.useCase.Update(c.Request.Context(), engineerID, slotID, &usecases.UpdateEngineerAvailabilityRequest{
		StartDate:    startDate,
		EndDate:      endDate,
		ServiceTypes: req.ServiceTypes,
		MachineIDs:   req.MachineIDs,
		Note:         req.Note,
	})
	if err != nil {
		h.logger.Errorf("Failed to update engineer availability slot %d: %v", slotID, err)
		c.JSON(http.StatusBadRequest, Response{Success: false, Error: err.Error(), Message: err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"slot":    buildEngineerAvailabilityResponse(slot),
		"message": "Engineer availability slot updated successfully",
	})
}

// ListEngineerAvailability handles GET /engineers/:id/availability.
func (h *EngineerAvailabilityHandler) ListEngineerAvailability(c *gin.Context) {
	engineerID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{Success: false, Error: "invalid engineer ID"})
		return
	}

	slots, err := h.useCase.ListPublicSlots(c.Request.Context(), engineerID)
	if err != nil {
		h.logger.Errorf("Failed to list public engineer availability slots: %v", err)
		c.JSON(http.StatusBadRequest, Response{Success: false, Error: err.Error(), Message: err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"slots":       buildEngineerAvailabilityResponses(slots),
		"engineer_id": engineerID,
		"count":       len(slots),
	})
}

// DeleteMyAvailability handles DELETE /engineers/me/availability/:id.
func (h *EngineerAvailabilityHandler) DeleteMyAvailability(c *gin.Context) {
	engineerID, exists := middleware.GetCurrentUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, Response{Success: false, Error: "authentication required"})
		return
	}

	slotID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{Success: false, Error: "invalid availability slot ID"})
		return
	}

	if err := h.useCase.Delete(c.Request.Context(), engineerID, slotID); err != nil {
		h.logger.Errorf("Failed to delete engineer availability slot: %v", err)
		c.JSON(http.StatusBadRequest, Response{Success: false, Error: err.Error(), Message: err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Engineer availability slot deleted successfully",
	})
}

func buildEngineerAvailabilityResponse(slot *entities.EngineerAvailabilitySlot) *engineerAvailabilityResponse {
	if slot == nil {
		return nil
	}

	return &engineerAvailabilityResponse{
		ID:           slot.ID,
		EngineerID:   slot.EngineerID,
		StartDate:    slot.StartDate.Format("2006-01-02"),
		EndDate:      slot.EndDate.Format("2006-01-02"),
		ServiceTypes: []string(slot.ServiceTypes),
		MachineIDs:   []int64(slot.MachineIDs),
		Machines:     buildEngineerAvailabilityMachineResponses(slot.Machines),
		Note:         slot.Note,
		CreatedAt:    slot.CreatedAt.Format(time.RFC3339),
		UpdatedAt:    slot.UpdatedAt.Format(time.RFC3339),
	}
}

func buildEngineerAvailabilityMachineResponses(machines []*entities.Machine) []*engineerAvailabilityMachineResponse {
	responses := make([]*engineerAvailabilityMachineResponse, 0, len(machines))
	for _, machine := range machines {
		if machine == nil {
			continue
		}

		responses = append(responses, &engineerAvailabilityMachineResponse{
			ID:             machine.ID,
			Manufacturer:   machine.Manufacturer,
			Country:        machine.Country,
			Model:          machine.Model,
			Year:           machine.Year,
			SerialNumber:   machine.SerialNumber,
			ApprovalStatus: machine.ApprovalStatus,
		})
	}

	return responses
}

func buildEngineerAvailabilityResponses(slots []*entities.EngineerAvailabilitySlot) []*engineerAvailabilityResponse {
	responses := make([]*engineerAvailabilityResponse, 0, len(slots))
	for _, slot := range slots {
		if response := buildEngineerAvailabilityResponse(slot); response != nil {
			responses = append(responses, response)
		}
	}

	return responses
}
