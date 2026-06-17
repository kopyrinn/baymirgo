package usecases

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/Olzzhas/baimir-go/internal/entities"
	"github.com/Olzzhas/baimir-go/pkg/logger"
	"github.com/lib/pq"
)

// CreateEngineerAvailabilityRequest represents a request to create an engineer availability slot.
type CreateEngineerAvailabilityRequest struct {
	StartDate    time.Time `json:"start_date"`
	EndDate      time.Time `json:"end_date"`
	ServiceTypes []string  `json:"service_types"`
	MachineIDs   []int64   `json:"machine_ids"`
	Note         string    `json:"note"`
}

// UpdateEngineerAvailabilityRequest represents a request to update an engineer availability slot.
type UpdateEngineerAvailabilityRequest struct {
	StartDate    time.Time `json:"start_date"`
	EndDate      time.Time `json:"end_date"`
	ServiceTypes []string  `json:"service_types"`
	MachineIDs   []int64   `json:"machine_ids"`
	Note         string    `json:"note"`
}

// EngineerAvailabilityUseCaseImpl implements business logic for engineer availability slots.
type EngineerAvailabilityUseCaseImpl struct {
	repository     entities.EngineerAvailabilityRepository
	userRepository entities.UserRepository
	machineRepo    entities.MachineRepository
	logger         *logger.Logger
}

// NewEngineerAvailabilityUseCase creates a new engineer availability use case.
func NewEngineerAvailabilityUseCase(
	repository entities.EngineerAvailabilityRepository,
	userRepository entities.UserRepository,
	machineRepo entities.MachineRepository,
	logger *logger.Logger,
) *EngineerAvailabilityUseCaseImpl {
	return &EngineerAvailabilityUseCaseImpl{
		repository:     repository,
		userRepository: userRepository,
		machineRepo:    machineRepo,
		logger:         logger,
	}
}

// Create creates a new availability slot for an engineer.
func (uc *EngineerAvailabilityUseCaseImpl) Create(ctx context.Context, engineerID int64, req *CreateEngineerAvailabilityRequest) (*entities.EngineerAvailabilitySlot, error) {
	if engineerID <= 0 {
		return nil, fmt.Errorf("invalid engineer ID")
	}

	engineer, err := uc.userRepository.GetByID(ctx, engineerID)
	if err != nil {
		return nil, fmt.Errorf("failed to load engineer: %w", err)
	}
	if engineer == nil || !engineer.IsEngineer() {
		return nil, fmt.Errorf("engineer not found")
	}

	serviceTypes := make([]string, 0, len(req.ServiceTypes))
	for _, serviceType := range req.ServiceTypes {
		value := strings.TrimSpace(serviceType)
		if value == "" {
			continue
		}

		serviceTypes = append(serviceTypes, value)
	}

	machineIDs, err := uc.normalizeAndValidateMachineIDs(ctx, req.MachineIDs)
	if err != nil {
		return nil, err
	}

	slot := &entities.EngineerAvailabilitySlot{
		EngineerID:   engineerID,
		StartDate:    normalizeDate(req.StartDate),
		EndDate:      normalizeDate(req.EndDate),
		ServiceTypes: pq.StringArray(serviceTypes),
		MachineIDs:   pq.Int64Array(machineIDs),
		Note:         strings.TrimSpace(req.Note),
		CreatedAt:    time.Now().UTC(),
		UpdatedAt:    time.Now().UTC(),
	}

	if err := slot.Validate(); err != nil {
		return nil, err
	}

	createdSlot, err := uc.repository.Create(ctx, slot)
	if err != nil {
		return nil, err
	}

	uc.logger.Infof("Engineer %d created availability slot %d", engineerID, createdSlot.ID)
	return createdSlot, nil
}

// ListMySlots returns the engineer's own availability slots.
func (uc *EngineerAvailabilityUseCaseImpl) ListMySlots(ctx context.Context, engineerID int64) ([]*entities.EngineerAvailabilitySlot, error) {
	if engineerID <= 0 {
		return nil, fmt.Errorf("invalid engineer ID")
	}

	return uc.repository.ListByEngineer(ctx, engineerID, entities.EngineerAvailabilityFilter{
		OnlyUpcoming: false,
		Limit:        100,
	})
}

// ListPublicSlots returns only upcoming availability slots for a public engineer profile.
func (uc *EngineerAvailabilityUseCaseImpl) ListPublicSlots(ctx context.Context, engineerID int64) ([]*entities.EngineerAvailabilitySlot, error) {
	if engineerID <= 0 {
		return nil, fmt.Errorf("invalid engineer ID")
	}

	engineer, err := uc.userRepository.GetByID(ctx, engineerID)
	if err != nil {
		return nil, fmt.Errorf("failed to load engineer: %w", err)
	}
	if engineer == nil || !engineer.IsEngineer() {
		return nil, fmt.Errorf("engineer not found")
	}

	return uc.repository.ListByEngineer(ctx, engineerID, entities.EngineerAvailabilityFilter{
		OnlyUpcoming: true,
		Limit:        8,
	})
}

// Update updates an existing availability slot that belongs to the engineer.
func (uc *EngineerAvailabilityUseCaseImpl) Update(
	ctx context.Context,
	engineerID, slotID int64,
	req *UpdateEngineerAvailabilityRequest,
) (*entities.EngineerAvailabilitySlot, error) {
	if engineerID <= 0 || slotID <= 0 {
		return nil, fmt.Errorf("invalid engineer or slot ID")
	}

	slot, err := uc.repository.GetByID(ctx, slotID)
	if err != nil {
		return nil, err
	}
	if slot == nil {
		return nil, fmt.Errorf("availability slot not found")
	}
	if slot.EngineerID != engineerID {
		return nil, fmt.Errorf("availability slot does not belong to this engineer")
	}

	serviceTypes := make([]string, 0, len(req.ServiceTypes))
	for _, serviceType := range req.ServiceTypes {
		value := strings.TrimSpace(serviceType)
		if value == "" {
			continue
		}

		serviceTypes = append(serviceTypes, value)
	}

	machineIDs, err := uc.normalizeAndValidateMachineIDs(ctx, req.MachineIDs)
	if err != nil {
		return nil, err
	}

	slot.StartDate = normalizeDate(req.StartDate)
	slot.EndDate = normalizeDate(req.EndDate)
	slot.ServiceTypes = pq.StringArray(serviceTypes)
	slot.MachineIDs = pq.Int64Array(machineIDs)
	slot.Note = strings.TrimSpace(req.Note)
	slot.UpdatedAt = time.Now().UTC()

	if err := slot.Validate(); err != nil {
		return nil, err
	}

	updatedSlot, err := uc.repository.Update(ctx, slot)
	if err != nil {
		return nil, err
	}

	uc.logger.Infof("Engineer %d updated availability slot %d", engineerID, slotID)
	return updatedSlot, nil
}

// Delete removes an availability slot that belongs to the engineer.
func (uc *EngineerAvailabilityUseCaseImpl) Delete(ctx context.Context, engineerID, slotID int64) error {
	if engineerID <= 0 || slotID <= 0 {
		return fmt.Errorf("invalid engineer or slot ID")
	}

	slot, err := uc.repository.GetByID(ctx, slotID)
	if err != nil {
		return err
	}
	if slot == nil {
		return fmt.Errorf("availability slot not found")
	}
	if slot.EngineerID != engineerID {
		return fmt.Errorf("availability slot does not belong to this engineer")
	}

	if err := uc.repository.Delete(ctx, slotID); err != nil {
		return err
	}

	uc.logger.Infof("Engineer %d deleted availability slot %d", engineerID, slotID)
	return nil
}

func normalizeDate(value time.Time) time.Time {
	if value.IsZero() {
		return value
	}

	year, month, day := value.Date()
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

func (uc *EngineerAvailabilityUseCaseImpl) normalizeAndValidateMachineIDs(ctx context.Context, rawMachineIDs []int64) ([]int64, error) {
	if len(rawMachineIDs) == 0 {
		return nil, fmt.Errorf("at least one machine is required")
	}

	machineIDs := make([]int64, 0, len(rawMachineIDs))
	seen := make(map[int64]struct{}, len(rawMachineIDs))
	for _, machineID := range rawMachineIDs {
		if machineID <= 0 {
			continue
		}

		if _, exists := seen[machineID]; exists {
			continue
		}

		machine, err := uc.machineRepo.GetByID(ctx, machineID)
		if err != nil {
			return nil, fmt.Errorf("failed to load machine %d: %w", machineID, err)
		}
		if machine == nil || machine.Archived || machine.ApprovalStatus != "approved" {
			return nil, fmt.Errorf("machine %d is not available", machineID)
		}

		seen[machineID] = struct{}{}
		machineIDs = append(machineIDs, machineID)
	}

	if len(machineIDs) == 0 {
		return nil, fmt.Errorf("at least one valid machine is required")
	}

	return machineIDs, nil
}
