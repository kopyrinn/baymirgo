package usecases

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/Olzzhas/baimir-go/internal/entities"
	"github.com/Olzzhas/baimir-go/pkg/logger"
)

// CreateMachineRequest represents request to create a machine
type CreateMachineRequest struct {
	Manufacturer string   `json:"manufacturer" validate:"required,min=2,max=100"`
	Country      string   `json:"country" validate:"required,min=2,max=100"`
	Model        string   `json:"model" validate:"required,min=1,max=100"`
	Year         int      `json:"year" validate:"required,gte=1900"`
	Description  string   `json:"description,omitempty" validate:"omitempty,max=1000"`
	SerialNumber string   `json:"serial_number" validate:"required,min=1,max=100"`
	Attachments  []string `json:"attachments,omitempty"`
}

// Validate validates create machine request
func (r *CreateMachineRequest) Validate() error {
	if strings.TrimSpace(r.Manufacturer) == "" {
		return fmt.Errorf("manufacturer is required")
	}
	if strings.TrimSpace(r.Country) == "" {
		return fmt.Errorf("country is required")
	}
	if strings.TrimSpace(r.Model) == "" {
		return fmt.Errorf("model is required")
	}
	if r.Year < 1900 || r.Year > time.Now().Year()+1 {
		return fmt.Errorf("year must be between 1900 and %d", time.Now().Year()+1)
	}
	if strings.TrimSpace(r.SerialNumber) == "" {
		return fmt.Errorf("serial number is required")
	}
	return nil
}

// UpdateMachineRequest represents request to update a machine
type UpdateMachineRequest struct {
	Manufacturer string   `json:"manufacturer,omitempty" validate:"omitempty,min=2,max=100"`
	Country      string   `json:"country,omitempty" validate:"omitempty,min=2,max=100"`
	Model        string   `json:"model,omitempty" validate:"omitempty,min=1,max=100"`
	Year         int      `json:"year,omitempty" validate:"omitempty,gte=1900"`
	Description  string   `json:"description,omitempty" validate:"omitempty,max=1000"`
	SerialNumber string   `json:"serial_number,omitempty" validate:"omitempty,min=1,max=100"`
	Attachments  []string `json:"attachments,omitempty"`
}

// Validate validates update machine request
func (r *UpdateMachineRequest) Validate() error {
	if r.Year != 0 && (r.Year < 1900 || r.Year > time.Now().Year()+1) {
		return fmt.Errorf("year must be between 1900 and %d", time.Now().Year()+1)
	}
	return nil
}

// MachineUseCaseImpl implements machine business logic
type MachineUseCaseImpl struct {
	machineRepository entities.MachineRepository
	logger            *logger.Logger
}

// NewMachineUseCase creates a new machine use case
func NewMachineUseCase(machineRepo entities.MachineRepository, logger *logger.Logger) *MachineUseCaseImpl {
	return &MachineUseCaseImpl{
		machineRepository: machineRepo,
		logger:            logger,
	}
}

// CreateMachine creates a new machine with validation
func (uc *MachineUseCaseImpl) CreateMachine(ctx context.Context, req *CreateMachineRequest) (*entities.Machine, error) {
	// Validate request
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("validation error: %w", err)
	}

	// Check if machine with same serial number already exists
	existingMachine, err := uc.machineRepository.GetBySerialNumber(ctx, req.SerialNumber)
	if err != nil {
		return nil, fmt.Errorf("failed to check existing machine: %w", err)
	}
	if existingMachine != nil {
		return nil, fmt.Errorf("machine with serial number %s already exists", req.SerialNumber)
	}

	// Create machine entity
	machine := &entities.Machine{
		Manufacturer: strings.TrimSpace(req.Manufacturer),
		Country:      strings.TrimSpace(req.Country),
		Model:        strings.TrimSpace(req.Model),
		Year:         req.Year,
		Description:  strings.TrimSpace(req.Description),
		SerialNumber: strings.TrimSpace(req.SerialNumber),
		Attachments:  req.Attachments,
		Archived:     false,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	// Validate machine entity
	if err := machine.Validate(); err != nil {
		return nil, fmt.Errorf("machine validation error: %w", err)
	}

	// Create machine in repository
	createdMachine, err := uc.machineRepository.Create(ctx, machine)
	if err != nil {
		return nil, fmt.Errorf("failed to create machine: %w", err)
	}

	uc.logger.Infof("Machine created successfully: ID=%d, Model=%s %s", 
		createdMachine.ID, createdMachine.Manufacturer, createdMachine.Model)

	return createdMachine, nil
}

// GetMachineByID retrieves machine by ID
func (uc *MachineUseCaseImpl) GetMachineByID(ctx context.Context, id int64) (*entities.Machine, error) {
	if id <= 0 {
		return nil, fmt.Errorf("invalid machine ID: %d", id)
	}

	machine, err := uc.machineRepository.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get machine by ID: %w", err)
	}

	if machine == nil {
		return nil, fmt.Errorf("machine with ID %d not found", id)
	}

	return machine, nil
}

// GetMachineBySerialNumber retrieves machine by serial number
func (uc *MachineUseCaseImpl) GetMachineBySerialNumber(ctx context.Context, serialNumber string) (*entities.Machine, error) {
	if serialNumber == "" {
		return nil, fmt.Errorf("serial number is required")
	}

	serialNumber = strings.TrimSpace(serialNumber)

	machine, err := uc.machineRepository.GetBySerialNumber(ctx, serialNumber)
	if err != nil {
		return nil, fmt.Errorf("failed to get machine by serial number: %w", err)
	}

	if machine == nil {
		return nil, fmt.Errorf("machine with serial number %s not found", serialNumber)
	}

	return machine, nil
}

// UpdateMachine updates an existing machine
func (uc *MachineUseCaseImpl) UpdateMachine(ctx context.Context, id int64, req *UpdateMachineRequest) (*entities.Machine, error) {
	// Get existing machine
	machine, err := uc.GetMachineByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Validate request
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("validation error: %w", err)
	}

	// Update fields if provided
	if req.Manufacturer != "" {
		machine.Manufacturer = strings.TrimSpace(req.Manufacturer)
	}
	if req.Country != "" {
		machine.Country = strings.TrimSpace(req.Country)
	}
	if req.Model != "" {
		machine.Model = strings.TrimSpace(req.Model)
	}
	if req.Year != 0 {
		machine.Year = req.Year
	}
	if req.Description != "" {
		machine.Description = strings.TrimSpace(req.Description)
	}
	if req.SerialNumber != "" {
		newSerialNumber := strings.TrimSpace(req.SerialNumber)
		if newSerialNumber != machine.SerialNumber {
			// Check if new serial number is already taken
			existingMachine, err := uc.machineRepository.GetBySerialNumber(ctx, newSerialNumber)
			if err != nil {
				return nil, fmt.Errorf("failed to check existing serial number: %w", err)
			}
			if existingMachine != nil && existingMachine.ID != machine.ID {
				return nil, fmt.Errorf("serial number %s is already taken", newSerialNumber)
			}
			machine.SerialNumber = newSerialNumber
		}
	}
	if req.Attachments != nil {
		machine.Attachments = req.Attachments
	}

	machine.UpdatedAt = time.Now()

	// Validate updated machine
	if err := machine.Validate(); err != nil {
		return nil, fmt.Errorf("machine validation error: %w", err)
	}

	// Update in repository
	updatedMachine, err := uc.machineRepository.Update(ctx, machine)
	if err != nil {
		return nil, fmt.Errorf("failed to update machine: %w", err)
	}

	uc.logger.Infof("Machine updated successfully: ID=%d", updatedMachine.ID)

	return updatedMachine, nil
}

// DeleteMachine deletes a machine by ID (hard delete)
func (uc *MachineUseCaseImpl) DeleteMachine(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("invalid machine ID: %d", id)
	}

	// Check if machine exists
	machine, err := uc.machineRepository.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get machine: %w", err)
	}
	if machine == nil {
		return fmt.Errorf("machine with ID %d not found", id)
	}

	// Delete machine
	if err := uc.machineRepository.Delete(ctx, id); err != nil {
		return fmt.Errorf("failed to delete machine: %w", err)
	}

	uc.logger.Infof("Machine deleted successfully: ID=%d", id)

	return nil
}

// ArchiveMachine archives a machine (soft delete)
func (uc *MachineUseCaseImpl) ArchiveMachine(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("invalid machine ID: %d", id)
	}

	// Archive machine
	if err := uc.machineRepository.Archive(ctx, id); err != nil {
		return fmt.Errorf("failed to archive machine: %w", err)
	}

	uc.logger.Infof("Machine archived successfully: ID=%d", id)

	return nil
}

// RestoreMachine restores a machine from archived state
func (uc *MachineUseCaseImpl) RestoreMachine(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("invalid machine ID: %d", id)
	}

	// Restore machine
	if err := uc.machineRepository.Restore(ctx, id); err != nil {
		return fmt.Errorf("failed to restore machine: %w", err)
	}

	uc.logger.Infof("Machine restored successfully: ID=%d", id)

	return nil
}

// ListMachines retrieves machines with filtering and pagination
func (uc *MachineUseCaseImpl) ListMachines(ctx context.Context, filter entities.MachineFilter) ([]*entities.Machine, int64, error) {
	// Validate filter
	if filter.Limit < 0 || filter.Offset < 0 {
		return nil, 0, fmt.Errorf("invalid pagination parameters")
	}

	// Set default limit if not provided
	if filter.Limit == 0 {
		filter.Limit = 20 // Default page size
	}

	// Maximum limit to prevent abuse
	if filter.Limit > 100 {
		filter.Limit = 100
	}

	// Get machines
	machines, err := uc.machineRepository.List(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list machines: %w", err)
	}

	// Get total count
	total, err := uc.machineRepository.Count(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count machines: %w", err)
	}

	return machines, total, nil
}

// SearchMachines performs full-text search on machines
func (uc *MachineUseCaseImpl) SearchMachines(ctx context.Context, query string, limit, offset int64) ([]*entities.Machine, error) {
	if strings.TrimSpace(query) == "" {
		return nil, fmt.Errorf("search query is required")
	}

	// Validate pagination
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}

	machines, err := uc.machineRepository.Search(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to search machines: %w", err)
	}

	return machines, nil
}
