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
	Note         string    `json:"note"`
}

// EngineerAvailabilityUseCaseImpl implements business logic for engineer availability slots.
type EngineerAvailabilityUseCaseImpl struct {
	repository     entities.EngineerAvailabilityRepository
	userRepository entities.UserRepository
	logger         *logger.Logger
}

// NewEngineerAvailabilityUseCase creates a new engineer availability use case.
func NewEngineerAvailabilityUseCase(
	repository entities.EngineerAvailabilityRepository,
	userRepository entities.UserRepository,
	logger *logger.Logger,
) *EngineerAvailabilityUseCaseImpl {
	return &EngineerAvailabilityUseCaseImpl{
		repository:     repository,
		userRepository: userRepository,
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

	slot := &entities.EngineerAvailabilitySlot{
		EngineerID:   engineerID,
		StartDate:    normalizeDate(req.StartDate),
		EndDate:      normalizeDate(req.EndDate),
		ServiceTypes: pq.StringArray(serviceTypes),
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
