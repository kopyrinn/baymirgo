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

// MachineHandler handles machine-related HTTP requests
type MachineHandler struct {
	machineUseCase *usecases.MachineUseCaseImpl
	logger         *logger.Logger
}

// NewMachineHandler creates a new machine handler
func NewMachineHandler(machineUseCase *usecases.MachineUseCaseImpl, logger *logger.Logger) *MachineHandler {
	return &MachineHandler{
		machineUseCase: machineUseCase,
		logger:         logger,
	}
}

// MachineResponse represents machine response
type MachineResponse struct {
	ID           int64     `json:"id"`
	Manufacturer string    `json:"manufacturer"`
	Country      string    `json:"country"`
	Model        string    `json:"model"`
	Year         int       `json:"year"`
	Description  string    `json:"description"`
	SerialNumber string    `json:"serial_number"`
	Attachments  []string  `json:"attachments"`
	Archived     bool      `json:"archived"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// MachineListResponse represents paginated machine list response
type MachineListResponse struct {
	Machines   []*MachineResponse `json:"machines"`
	Total      int64              `json:"total"`
	Page       int                `json:"page"`
	PageSize   int                `json:"page_size"`
	TotalPages int                `json:"total_pages"`
}

// CreateMachine handles POST /machines
func (h *MachineHandler) CreateMachine(c *gin.Context) {
	var req usecases.CreateMachineRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warnf("Invalid create machine request: %v", err)
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "Invalid request data: " + err.Error(),
		})
		return
	}

	// Create machine
	machine, err := h.machineUseCase.CreateMachine(c.Request.Context(), &req)
	if err != nil {
		h.logger.Errorf("Failed to create machine: %v", err)
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	// Return created machine
	c.JSON(http.StatusCreated, gin.H{
		"machine": &MachineResponse{
			ID:           machine.ID,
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
		},
		"message": "Machine created successfully",
	})
}

// GetMachine handles GET /machines/:id
func (h *MachineHandler) GetMachine(c *gin.Context) {
	idStr := c.Param("id")
	machineID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "Invalid machine ID",
		})
		return
	}

	// Get machine
	machine, err := h.machineUseCase.GetMachineByID(c.Request.Context(), machineID)
	if err != nil {
		h.logger.Errorf("Failed to get machine %d: %v", machineID, err)
		c.JSON(http.StatusNotFound, Response{
			Success: false,
			Error:   "Machine not found",
		})
		return
	}

	// Return machine
	c.JSON(http.StatusOK, gin.H{
		"machine": &MachineResponse{
			ID:           machine.ID,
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
		},
	})
}

// UpdateMachine handles PUT /machines/:id
func (h *MachineHandler) UpdateMachine(c *gin.Context) {
	idStr := c.Param("id")
	machineID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "Invalid machine ID",
		})
		return
	}

	var req usecases.UpdateMachineRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warnf("Invalid update machine request: %v", err)
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "Invalid request data: " + err.Error(),
		})
		return
	}

	// Update machine
	machine, err := h.machineUseCase.UpdateMachine(c.Request.Context(), machineID, &req)
	if err != nil {
		h.logger.Errorf("Failed to update machine %d: %v", machineID, err)
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	// Return updated machine
	c.JSON(http.StatusOK, gin.H{
		"machine": &MachineResponse{
			ID:           machine.ID,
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
		},
		"message": "Machine updated successfully",
	})
}

// DeleteMachine handles DELETE /machines/:id
func (h *MachineHandler) DeleteMachine(c *gin.Context) {
	idStr := c.Param("id")
	machineID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "Invalid machine ID",
		})
		return
	}

	// Only admins can delete machines
	if !middleware.IsAdmin(c) {
		c.JSON(http.StatusForbidden, Response{
			Success: false,
			Error:   "Only administrators can delete machines",
		})
		return
	}

	// Delete machine
	if err := h.machineUseCase.DeleteMachine(c.Request.Context(), machineID); err != nil {
		h.logger.Errorf("Failed to delete machine %d: %v", machineID, err)
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Machine deleted successfully",
	})
}

// ArchiveMachine handles POST /machines/:id/archive
func (h *MachineHandler) ArchiveMachine(c *gin.Context) {
	idStr := c.Param("id")
	machineID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "Invalid machine ID",
		})
		return
	}

	// Archive machine
	if err := h.machineUseCase.ArchiveMachine(c.Request.Context(), machineID); err != nil {
		h.logger.Errorf("Failed to archive machine %d: %v", machineID, err)
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Machine archived successfully",
	})
}

// RestoreMachine handles POST /machines/:id/restore
func (h *MachineHandler) RestoreMachine(c *gin.Context) {
	idStr := c.Param("id")
	machineID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "Invalid machine ID",
		})
		return
	}

	// Restore machine
	if err := h.machineUseCase.RestoreMachine(c.Request.Context(), machineID); err != nil {
		h.logger.Errorf("Failed to restore machine %d: %v", machineID, err)
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Machine restored successfully",
	})
}

// ListMachines handles GET /machines
func (h *MachineHandler) ListMachines(c *gin.Context) {
	// Parse query parameters
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	manufacturer := c.Query("manufacturer")
	country := c.Query("country")
	model := c.Query("model")
	yearStr := c.Query("year")
	yearFromStr := c.Query("year_from")
	yearToStr := c.Query("year_to")
	search := c.Query("search")
	archivedStr := c.Query("archived")

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	// Parse year filters
	var year, yearFrom, yearTo int
	if yearStr != "" {
		year, _ = strconv.Atoi(yearStr)
	}
	if yearFromStr != "" {
		yearFrom, _ = strconv.Atoi(yearFromStr)
	}
	if yearToStr != "" {
		yearTo, _ = strconv.Atoi(yearToStr)
	}

	// Parse archived filter
	var archived *bool
	if archivedStr != "" {
		if archivedStr == "true" {
			archivedVal := true
			archived = &archivedVal
		} else if archivedStr == "false" {
			archivedVal := false
			archived = &archivedVal
		}
	}

	// Create filter
	filter := entities.MachineFilter{
		Manufacturer: manufacturer,
		Country:      country,
		Model:        model,
		Year:         year,
		YearFrom:     yearFrom,
		YearTo:       yearTo,
		Search:       search,
		Archived:     archived,
		Limit:        int64(pageSize),
		Offset:       int64((page - 1) * pageSize),
	}

	// Get machines
	machines, total, err := h.machineUseCase.ListMachines(c.Request.Context(), filter)
	if err != nil {
		h.logger.Errorf("Failed to list machines: %v", err)
		c.JSON(http.StatusInternalServerError, Response{
			Success: false,
			Error:   "Failed to retrieve machines",
		})
		return
	}

	// Convert to response format
	machineResponses := make([]*MachineResponse, len(machines))
	for i, machine := range machines {
		machineResponses[i] = &MachineResponse{
			ID:           machine.ID,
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

	totalPages := int((total + int64(pageSize) - 1) / int64(pageSize))

	c.JSON(http.StatusOK, MachineListResponse{
		Machines:   machineResponses,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	})
}

// SearchMachines handles GET /machines/search
func (h *MachineHandler) SearchMachines(c *gin.Context) {
	query := c.Query("q")
	if query == "" {
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "Search query is required",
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

	// Search machines
	machines, err := h.machineUseCase.SearchMachines(c.Request.Context(), query, limit, offset)
	if err != nil {
		h.logger.Errorf("Failed to search machines: %v", err)
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	// Convert to response format
	machineResponses := make([]*MachineResponse, len(machines))
	for i, machine := range machines {
		machineResponses[i] = &MachineResponse{
			ID:           machine.ID,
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

	c.JSON(http.StatusOK, gin.H{
		"machines": machineResponses,
		"query":    query,
		"page":     page,
		"page_size": pageSize,
		"count":    len(machineResponses),
	})
}
