package usecases

import (
	"context"
	"fmt"
	"time"

	"github.com/Olzzhas/baimir-go/internal/entities"
	"github.com/Olzzhas/baimir-go/pkg/logger"
)



// RepairHistoryUseCaseImpl implements RepairHistoryUseCase
type RepairHistoryUseCaseImpl struct {
	repairHistoryRepo entities.RepairHistoryRepository
	requestRepo       entities.RequestRepository
	machineRepo       entities.MachineRepository
	userRepo          entities.UserRepository
	logger            *logger.Logger
}

// NewRepairHistoryUseCase creates a new repair history use case
func NewRepairHistoryUseCase(
	repairHistoryRepo entities.RepairHistoryRepository,
	requestRepo entities.RequestRepository,
	machineRepo entities.MachineRepository,
	userRepo entities.UserRepository,
	logger *logger.Logger,
) *RepairHistoryUseCaseImpl {
	return &RepairHistoryUseCaseImpl{
		repairHistoryRepo: repairHistoryRepo,
		requestRepo:       requestRepo,
		machineRepo:       machineRepo,
		userRepo:          userRepo,
		logger:            logger,
	}
}

// canAccessRepairHistory checks if user can access repair history
func (uc *RepairHistoryUseCaseImpl) canAccessRepairHistory(history *entities.RepairHistory, userID int64, userRole string) bool {
	if userRole == "admin" {
		return true
	}
	
	// Engineers can access their own repair histories
	if userRole == "engineer" && history.EngineerID == userID {
		return true
	}
	
	// Customers can access repair histories for their machines/requests
	if userRole == "customer" && history.CustomerID == userID {
		return true
	}
	
	return false
}

// canCreateRepairHistory checks if user can create repair history
func (uc *RepairHistoryUseCaseImpl) canCreateRepairHistory(userID int64, userRole string) bool {
	// Only engineers and admins can create repair histories
	return userRole == "engineer" || userRole == "admin"
}

// canModifyRepairHistory checks if user can modify repair history
func (uc *RepairHistoryUseCaseImpl) canModifyRepairHistory(history *entities.RepairHistory, userID int64, userRole string) bool {
	if userRole == "admin" {
		return true
	}
	
	// Engineers can modify their own repair histories
	if userRole == "engineer" && history.EngineerID == userID {
		return true
	}
	
	return false
}

// CreateRepairHistory creates a new repair history record
func (uc *RepairHistoryUseCaseImpl) CreateRepairHistory(ctx context.Context, history *entities.RepairHistory, userID int64, userRole string) (*entities.RepairHistory, error) {
	if !uc.canCreateRepairHistory(userID, userRole) {
		return nil, fmt.Errorf("access denied: user cannot create repair histories")
	}
	
	// Set engineer ID and timestamps
	history.EngineerID = userID
	history.CreatedAt = time.Now()
	history.UpdatedAt = time.Now()

	// Verify that the request exists and get customer info
	request, err := uc.requestRepo.GetByID(ctx, history.RequestID)
	if err != nil {
		return nil, fmt.Errorf("failed to get request: %w", err)
	}
	if request == nil {
		return nil, fmt.Errorf("request not found")
	}

	// Set customer ID from request
	history.CustomerID = request.CustomerID

	// Validate the repair history after setting all required fields
	if err := history.Validate(); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}
	
	// Verify that the machine exists
	machine, err := uc.machineRepo.GetByID(ctx, history.MachineID)
	if err != nil {
		return nil, fmt.Errorf("failed to get machine: %w", err)
	}
	if machine == nil {
		return nil, fmt.Errorf("machine not found")
	}
	
	// Verify that the engineer exists
	engineer, err := uc.userRepo.GetByID(ctx, history.EngineerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get engineer: %w", err)
	}
	if engineer == nil {
		return nil, fmt.Errorf("engineer not found")
	}
	if engineer.Role != "engineer" {
		return nil, fmt.Errorf("user is not an engineer")
	}
	
	// Create the repair history
	createdHistory, err := uc.repairHistoryRepo.Create(ctx, history)
	if err != nil {
		uc.logger.Errorf("Failed to create repair history: %v", err)
		return nil, fmt.Errorf("failed to create repair history: %w", err)
	}
	
	uc.logger.Infof("Repair history created successfully: ID=%d, RequestID=%d, EngineerID=%d", 
		createdHistory.ID, createdHistory.RequestID, createdHistory.EngineerID)
	return createdHistory, nil
}

// GetRepairHistory retrieves a repair history record by ID
func (uc *RepairHistoryUseCaseImpl) GetRepairHistory(ctx context.Context, id int64, userID int64, userRole string) (*entities.RepairHistory, error) {
	history, err := uc.repairHistoryRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get repair history: %w", err)
	}
	if history == nil {
		return nil, nil
	}
	
	if !uc.canAccessRepairHistory(history, userID, userRole) {
		return nil, fmt.Errorf("access denied: user cannot access this repair history")
	}
	
	return history, nil
}

// UpdateRepairHistory updates an existing repair history record
func (uc *RepairHistoryUseCaseImpl) UpdateRepairHistory(ctx context.Context, history *entities.RepairHistory, userID int64, userRole string) (*entities.RepairHistory, error) {
	// Get existing repair history
	existingHistory, err := uc.repairHistoryRepo.GetByID(ctx, history.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get existing repair history: %w", err)
	}
	if existingHistory == nil {
		return nil, fmt.Errorf("repair history not found")
	}
	
	if !uc.canModifyRepairHistory(existingHistory, userID, userRole) {
		return nil, fmt.Errorf("access denied: user cannot modify this repair history")
	}
	
	// Update timestamp
	history.UpdatedAt = time.Now()
	
	// Validate the updated repair history
	if err := history.Validate(); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}
	
	// Update the repair history
	updatedHistory, err := uc.repairHistoryRepo.Update(ctx, history)
	if err != nil {
		uc.logger.Errorf("Failed to update repair history %d: %v", history.ID, err)
		return nil, fmt.Errorf("failed to update repair history: %w", err)
	}
	
	uc.logger.Infof("Repair history updated successfully: ID=%d", history.ID)
	return updatedHistory, nil
}

// DeleteRepairHistory deletes a repair history record
func (uc *RepairHistoryUseCaseImpl) DeleteRepairHistory(ctx context.Context, id int64, userID int64, userRole string) error {
	// Get existing repair history
	existingHistory, err := uc.repairHistoryRepo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get existing repair history: %w", err)
	}
	if existingHistory == nil {
		return fmt.Errorf("repair history not found")
	}
	
	if !uc.canModifyRepairHistory(existingHistory, userID, userRole) {
		return fmt.Errorf("access denied: user cannot delete this repair history")
	}
	
	// Delete the repair history
	err = uc.repairHistoryRepo.Delete(ctx, id)
	if err != nil {
		uc.logger.Errorf("Failed to delete repair history %d: %v", id, err)
		return fmt.Errorf("failed to delete repair history: %w", err)
	}
	
	uc.logger.Infof("Repair history deleted successfully: ID=%d", id)
	return nil
}

// ListRepairHistories lists repair histories with filtering and pagination
func (uc *RepairHistoryUseCaseImpl) ListRepairHistories(ctx context.Context, filter entities.RepairHistoryFilter, userID int64, userRole string) ([]*entities.RepairHistory, int64, error) {
	// Apply role-based filtering
	if userRole == "engineer" {
		// Engineers can only see their own repair histories
		filter.EngineerID = &userID
	} else if userRole == "customer" {
		// Customers can only see repair histories for their requests/machines
		filter.CustomerID = &userID
	}
	// Admins can see all repair histories (no additional filtering)
	
	// Get repair histories
	histories, err := uc.repairHistoryRepo.List(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list repair histories: %w", err)
	}
	
	// Get total count
	count, err := uc.repairHistoryRepo.Count(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count repair histories: %w", err)
	}
	
	return histories, count, nil
}

// GetRepairHistoriesByRequest retrieves repair histories for a specific request
func (uc *RepairHistoryUseCaseImpl) GetRepairHistoriesByRequest(ctx context.Context, requestID int64, userID int64, userRole string) ([]*entities.RepairHistory, error) {
	// Verify access to the request
	request, err := uc.requestRepo.GetByID(ctx, requestID)
	if err != nil {
		return nil, fmt.Errorf("failed to get request: %w", err)
	}
	if request == nil {
		return nil, fmt.Errorf("request not found")
	}

	// Check permissions
	if userRole != "admin" && userRole != "engineer" && (userRole != "customer" || request.CustomerID != userID) {
		return nil, fmt.Errorf("access denied: user cannot access repair histories for this request")
	}

	histories, err := uc.repairHistoryRepo.GetByRequestID(ctx, requestID)
	if err != nil {
		return nil, fmt.Errorf("failed to get repair histories by request: %w", err)
	}

	return histories, nil
}

// GetRepairHistoriesByMachine retrieves repair histories for a specific machine
func (uc *RepairHistoryUseCaseImpl) GetRepairHistoriesByMachine(ctx context.Context, machineID int64, limit, offset int64, userID int64, userRole string) ([]*entities.RepairHistory, error) {
	// Verify access to the machine
	machine, err := uc.machineRepo.GetByID(ctx, machineID)
	if err != nil {
		return nil, fmt.Errorf("failed to get machine: %w", err)
	}
	if machine == nil {
		return nil, fmt.Errorf("machine not found")
	}

	// Check permissions - for now, allow all authenticated users to access machine repair histories
	// TODO: Implement proper machine ownership checking when machine ownership is added
	if userRole != "admin" && userRole != "engineer" && userRole != "customer" {
		return nil, fmt.Errorf("access denied: user cannot access repair histories for this machine")
	}

	histories, err := uc.repairHistoryRepo.GetByMachineID(ctx, machineID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get repair histories by machine: %w", err)
	}

	return histories, nil
}

// GetRepairHistoriesByEngineer retrieves repair histories for a specific engineer
func (uc *RepairHistoryUseCaseImpl) GetRepairHistoriesByEngineer(ctx context.Context, engineerID int64, limit, offset int64, userID int64, userRole string) ([]*entities.RepairHistory, error) {
	// Check permissions
	if userRole != "admin" && (userRole != "engineer" || engineerID != userID) {
		return nil, fmt.Errorf("access denied: user cannot access repair histories for this engineer")
	}

	histories, err := uc.repairHistoryRepo.GetByEngineerID(ctx, engineerID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get repair histories by engineer: %w", err)
	}

	return histories, nil
}

// GetRepairHistoriesByCustomer retrieves repair histories for a specific customer
func (uc *RepairHistoryUseCaseImpl) GetRepairHistoriesByCustomer(ctx context.Context, customerID int64, limit, offset int64, userID int64, userRole string) ([]*entities.RepairHistory, error) {
	// Check permissions
	if userRole != "admin" && (userRole != "customer" || customerID != userID) {
		return nil, fmt.Errorf("access denied: user cannot access repair histories for this customer")
	}

	histories, err := uc.repairHistoryRepo.GetByCustomerID(ctx, customerID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get repair histories by customer: %w", err)
	}

	return histories, nil
}

// UpdateRepairStatus updates the status of a repair history
func (uc *RepairHistoryUseCaseImpl) UpdateRepairStatus(ctx context.Context, id int64, status entities.RepairStatus, userID int64, userRole string) error {
	// Get existing repair history
	existingHistory, err := uc.repairHistoryRepo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get existing repair history: %w", err)
	}
	if existingHistory == nil {
		return fmt.Errorf("repair history not found")
	}

	if !uc.canModifyRepairHistory(existingHistory, userID, userRole) {
		return fmt.Errorf("access denied: user cannot modify this repair history")
	}

	// Validate status transition
	if !existingHistory.CanUpdateStatus(status) {
		return fmt.Errorf("invalid status transition from %s to %s", existingHistory.Status, status)
	}

	// Update status
	err = uc.repairHistoryRepo.UpdateStatus(ctx, id, status)
	if err != nil {
		uc.logger.Errorf("Failed to update repair history status %d: %v", id, err)
		return fmt.Errorf("failed to update repair history status: %w", err)
	}

	uc.logger.Infof("Repair history status updated successfully: ID=%d, Status=%s", id, status)
	return nil
}

// CompleteRepair completes a repair with additional details
func (uc *RepairHistoryUseCaseImpl) CompleteRepair(ctx context.Context, id int64, actualDuration *int, qualityRating *int, customerFeedback string, userID int64, userRole string) error {
	// Get existing repair history
	existingHistory, err := uc.repairHistoryRepo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get existing repair history: %w", err)
	}
	if existingHistory == nil {
		return fmt.Errorf("repair history not found")
	}

	if !uc.canModifyRepairHistory(existingHistory, userID, userRole) {
		return fmt.Errorf("access denied: user cannot modify this repair history")
	}

	// Complete the repair
	err = existingHistory.CompleteRepair()
	if err != nil {
		return fmt.Errorf("failed to complete repair: %w", err)
	}

	// Set additional details
	if actualDuration != nil {
		existingHistory.ActualDuration = actualDuration
	}
	if qualityRating != nil {
		existingHistory.QualityRating = qualityRating
	}
	if customerFeedback != "" {
		existingHistory.CustomerFeedback = customerFeedback
	}

	// Update the repair history
	_, err = uc.repairHistoryRepo.Update(ctx, existingHistory)
	if err != nil {
		uc.logger.Errorf("Failed to complete repair history %d: %v", id, err)
		return fmt.Errorf("failed to complete repair history: %w", err)
	}

	uc.logger.Infof("Repair completed successfully: ID=%d", id)
	return nil
}

// GetRepairStats gets repair statistics
func (uc *RepairHistoryUseCaseImpl) GetRepairStats(ctx context.Context, engineerID *int64, customerID *int64, userID int64, userRole string) (map[string]interface{}, error) {
	// Apply role-based filtering
	if userRole == "engineer" {
		// Engineers can only see their own stats
		engineerID = &userID
		customerID = nil
	} else if userRole == "customer" {
		// Customers can only see their own stats
		customerID = &userID
		engineerID = nil
	}
	// Admins can see stats for any engineer/customer

	stats, err := uc.repairHistoryRepo.GetRepairStats(ctx, engineerID, customerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get repair stats: %w", err)
	}

	return stats, nil
}

// GetCostSummary gets cost summary for a date range
func (uc *RepairHistoryUseCaseImpl) GetCostSummary(ctx context.Context, dateFrom, dateTo *time.Time, userID int64, userRole string) (map[string]float64, error) {
	// Only admins can see cost summaries for now
	if userRole != "admin" {
		return nil, fmt.Errorf("access denied: only admins can access cost summaries")
	}

	summary, err := uc.repairHistoryRepo.GetCostSummary(ctx, dateFrom, dateTo)
	if err != nil {
		return nil, fmt.Errorf("failed to get cost summary: %w", err)
	}

	return summary, nil
}
