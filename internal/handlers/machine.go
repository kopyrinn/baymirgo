package handlers

import (
	"fmt"
	"mime/multipart"
	"net/http"
	"strconv"
	"time"

	"github.com/Olzzhas/baimir-go/internal/entities"
	"github.com/Olzzhas/baimir-go/internal/middleware"
	"github.com/Olzzhas/baimir-go/internal/usecases"
	"github.com/Olzzhas/baimir-go/pkg/logger"
	"github.com/gin-gonic/gin"
)

// MachineHandler handles machine-related HTTP requests
type MachineHandler struct {
	machineUseCase *usecases.MachineUseCaseImpl
	fileUseCase    usecases.FileUseCase
	logger         *logger.Logger
}

// NewMachineHandler creates a new machine handler
func NewMachineHandler(machineUseCase *usecases.MachineUseCaseImpl, fileUseCase usecases.FileUseCase, logger *logger.Logger) *MachineHandler {
	return &MachineHandler{
		machineUseCase: machineUseCase,
		fileUseCase:    fileUseCase,
		logger:         logger,
	}
}

// MachineResponse represents machine response
type MachineResponse struct {
	ID             int64     `json:"id"`
	OwnerID        int64     `json:"owner_id"`
	Manufacturer   string    `json:"manufacturer"`
	Country        string    `json:"country"`
	Model          string    `json:"model"`
	Year           int       `json:"year"`
	Description    string    `json:"description"`
	SerialNumber   string    `json:"serial_number"`
	Attachments    []string  `json:"attachments"`
	Archived       bool      `json:"archived"`
	ApprovalStatus string    `json:"approval_status"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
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
	// Get user from context
	userID, _ := middleware.GetCurrentUserID(c)
	userRole, _ := middleware.GetCurrentUserRole(c)

	// Only customers and admins can create machines
	if userRole != "customer" && userRole != "admin" {
		c.JSON(http.StatusForbidden, Response{
			Success: false,
			Error:   "Only customers and administrators can create machines",
		})
		return
	}

	var req usecases.CreateMachineRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warnf("Invalid create machine request: %v", err)
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "Invalid request data: " + err.Error(),
		})
		return
	}

	// Set owner ID from authenticated user (unless admin)
	if userRole == "customer" {
		req.OwnerID = userID
		req.ApprovalStatus = "pending"
	} else {
		req.ApprovalStatus = "approved"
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
			ID:             machine.ID,
			Manufacturer:   machine.Manufacturer,
			Country:        machine.Country,
			Model:          machine.Model,
			Year:           machine.Year,
			Description:    machine.Description,
			SerialNumber:   machine.SerialNumber,
			Attachments:    machine.Attachments,
			Archived:       machine.Archived,
			ApprovalStatus: machine.ApprovalStatus,
			CreatedAt:      machine.CreatedAt,
			UpdatedAt:      machine.UpdatedAt,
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

	// Get user from context for access control
	userID, _ := middleware.GetCurrentUserID(c)
	userRole, _ := middleware.GetCurrentUserRole(c)

	// Check if user can access this machine
	canAccess, err := h.machineUseCase.CanUserAccessMachine(c.Request.Context(), machineID, userID, userRole)
	if err != nil {
		h.logger.Errorf("Failed to check machine access %d: %v", machineID, err)
		c.JSON(http.StatusInternalServerError, Response{
			Success: false,
			Error:   "Failed to check access",
		})
		return
	}

	if !canAccess {
		c.JSON(http.StatusForbidden, Response{
			Success: false,
			Error:   "You don't have permission to access this machine",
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
			ID:             machine.ID,
			OwnerID:        machine.OwnerID,
			Manufacturer:   machine.Manufacturer,
			Country:        machine.Country,
			Model:          machine.Model,
			Year:           machine.Year,
			Description:    machine.Description,
			SerialNumber:   machine.SerialNumber,
			Attachments:    machine.Attachments,
			Archived:       machine.Archived,
			ApprovalStatus: machine.ApprovalStatus,
			CreatedAt:      machine.CreatedAt,
			UpdatedAt:      machine.UpdatedAt,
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
			ID:             machine.ID,
			Manufacturer:   machine.Manufacturer,
			Country:        machine.Country,
			Model:          machine.Model,
			Year:           machine.Year,
			Description:    machine.Description,
			SerialNumber:   machine.SerialNumber,
			Attachments:    machine.Attachments,
			Archived:       machine.Archived,
			ApprovalStatus: machine.ApprovalStatus,
			CreatedAt:      machine.CreatedAt,
			UpdatedAt:      machine.UpdatedAt,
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

// ApproveMachine handles POST /machines/:id/approve
func (h *MachineHandler) ApproveMachine(c *gin.Context) {
	idStr := c.Param("id")
	machineID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "Invalid machine ID",
		})
		return
	}

	if !middleware.IsAdmin(c) {
		c.JSON(http.StatusForbidden, Response{
			Success: false,
			Error:   "Only administrators can approve machines",
		})
		return
	}

	if err := h.machineUseCase.ApproveMachine(c.Request.Context(), machineID); err != nil {
		h.logger.Errorf("Failed to approve machine %d: %v", machineID, err)
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Machine approved successfully",
	})
}

// CreateMachineWithFiles creates a new machine with file attachments
func (h *MachineHandler) CreateMachineWithFiles(c *gin.Context) {
	// Get user from context
	userID, _ := middleware.GetCurrentUserID(c)
	userRole, _ := middleware.GetCurrentUserRole(c)

	// Only customers and admins can create machines
	if userRole != "customer" && userRole != "admin" {
		c.JSON(http.StatusForbidden, Response{
			Success: false,
			Error:   "Only customers and administrators can create machines",
		})
		return
	}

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

	// Parse required fields
	manufacturer := c.PostForm("manufacturer")
	if manufacturer == "" {
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "manufacturer is required",
		})
		return
	}

	country := c.PostForm("country")
	if country == "" {
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "country is required",
		})
		return
	}

	model := c.PostForm("model")
	if model == "" {
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "model is required",
		})
		return
	}

	yearStr := c.PostForm("year")
	if yearStr == "" {
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "year is required",
		})
		return
	}

	year, err := strconv.Atoi(yearStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "Invalid year format",
		})
		return
	}

	serialNumber := c.PostForm("serial_number")
	if serialNumber == "" {
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "serial_number is required",
		})
		return
	}

	// Parse optional fields
	description := c.PostForm("description")

	// Create machine request
	req := &usecases.CreateMachineRequest{
		OwnerID:        userID, // Set owner to current user (customer or admin)
		Manufacturer:   manufacturer,
		Country:        country,
		Model:          model,
		Year:           year,
		Description:    description,
		SerialNumber:   serialNumber,
		Attachments:    []string{}, // Will be updated after file uploads
		ApprovalStatus: "pending",
	}

	// If admin, allow setting different owner via form parameter
	if userRole == "admin" {
		req.ApprovalStatus = "approved"
		if ownerIDStr := c.PostForm("owner_id"); ownerIDStr != "" {
			if ownerID, err := strconv.ParseInt(ownerIDStr, 10, 64); err == nil {
				req.OwnerID = ownerID
			}
		}
	}

	// Create machine first
	createdMachine, err := h.machineUseCase.CreateMachine(c.Request.Context(), req)
	if err != nil {
		h.logger.Errorf("Failed to create machine: %v", err)
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   err.Error(),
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
			file, err := h.uploadFileForMachine(c, fileHeader, createdMachine.ID, userID, userRole)
			if err != nil {
				h.logger.Warnf("Failed to upload file %s: %v", fileHeader.Filename, err)
				// Continue with other files, don't fail the whole machine creation
				continue
			}
			uploadedFiles = append(uploadedFiles, file)
			// Add file path to attachments
			attachmentPaths = append(attachmentPaths, file.StoragePath)
		}
	}

	// Update machine with attachment paths if files were uploaded
	if len(attachmentPaths) > 0 {
		updateReq := &usecases.UpdateMachineRequest{
			Attachments: attachmentPaths,
		}
		updatedMachine, err := h.machineUseCase.UpdateMachine(c.Request.Context(), createdMachine.ID, updateReq)
		if err != nil {
			h.logger.Warnf("Failed to update machine with attachments: %v", err)
			// Don't fail the whole request, just log the warning
		} else {
			createdMachine = updatedMachine
		}
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":        "Machine created successfully",
		"files_count":    len(uploadedFiles),
		"machine":        createdMachine,
		"uploaded_files": uploadedFiles,
	})
}

// uploadFileForMachine uploads a file and associates it with a machine
func (h *MachineHandler) uploadFileForMachine(c *gin.Context, fileHeader *multipart.FileHeader, machineID int64, userID int64, userRole string) (*entities.File, error) {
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
		"machine",
		&machineID,
		"Machine attachment",
		[]string{"machine", "attachment"},
		userID,
		userRole,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to upload file: %w", err)
	}

	return uploadedFile, nil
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
	approvalStatus := c.Query("approval_status")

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
		Manufacturer:   manufacturer,
		Country:        country,
		Model:          model,
		Year:           year,
		YearFrom:       yearFrom,
		YearTo:         yearTo,
		Search:         search,
		Archived:       archived,
		ApprovalStatus: approvalStatus,
		Limit:          int64(pageSize),
		Offset:         int64((page - 1) * pageSize),
	}

	// Get user from context for role-based filtering
	userID, _ := middleware.GetCurrentUserID(c)
	userRole, _ := middleware.GetCurrentUserRole(c)

	// Get machines with role-based filtering
	machines, total, err := h.machineUseCase.ListMachinesWithRoleFilter(c.Request.Context(), filter, userID, userRole)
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
			ID:             machine.ID,
			OwnerID:        machine.OwnerID,
			Manufacturer:   machine.Manufacturer,
			Country:        machine.Country,
			Model:          machine.Model,
			Year:           machine.Year,
			Description:    machine.Description,
			SerialNumber:   machine.SerialNumber,
			Attachments:    machine.Attachments,
			Archived:       machine.Archived,
			ApprovalStatus: machine.ApprovalStatus,
			CreatedAt:      machine.CreatedAt,
			UpdatedAt:      machine.UpdatedAt,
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
		"machines":  machineResponses,
		"query":     query,
		"page":      page,
		"page_size": pageSize,
		"count":     len(machineResponses),
	})
}
