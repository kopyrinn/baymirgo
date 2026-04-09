package usecases

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/Olzzhas/baimir-go/internal/entities"
	"github.com/Olzzhas/baimir-go/pkg/logger"
)

// CreateRequestRequest represents request to create a repair request
type CreateRequestRequest struct {
	CustomerID               int64                  `json:"customer_id" validate:"required"`
	MachineID                int64                  `json:"machine_id" validate:"required"`
	TargetEngineerID         *int64                 `json:"target_engineer_id,omitempty"`
	SourceAvailabilitySlotID *int64                 `json:"source_availability_slot_id,omitempty"`
	RequestSource            entities.RequestSource `json:"request_source,omitempty"`
	Title                    string                 `json:"title" validate:"required,min=5,max=200"`
	Description              string                 `json:"description" validate:"required,min=10,max=2000"`
	Priority                 entities.RequestPriority `json:"priority" validate:"required"`
	Location                 string                 `json:"location" validate:"required,min=5,max=500"`
	Attachments              []string               `json:"attachments,omitempty"`
	Budget                   *float64               `json:"budget,omitempty" validate:"omitempty,gte=0"`
	Deadline                 *time.Time             `json:"deadline,omitempty"`
}

// Validate validates create request request
func (r *CreateRequestRequest) Validate() error {
	if r.RequestSource == "" {
		if r.TargetEngineerID != nil || r.SourceAvailabilitySlotID != nil {
			r.RequestSource = entities.RequestSourceAvailabilitySlot
		} else {
			r.RequestSource = entities.RequestSourceMarketplace
		}
	}

	if r.CustomerID <= 0 {
		return fmt.Errorf("customer ID is required")
	}
	if r.MachineID <= 0 {
		return fmt.Errorf("machine ID is required")
	}
	if strings.TrimSpace(r.Title) == "" {
		return fmt.Errorf("title is required")
	}
	if len(r.Title) < 5 || len(r.Title) > 200 {
		return fmt.Errorf("title must be between 5 and 200 characters")
	}
	if strings.TrimSpace(r.Description) == "" {
		return fmt.Errorf("description is required")
	}
	if len(r.Description) < 10 || len(r.Description) > 2000 {
		return fmt.Errorf("description must be between 10 and 2000 characters")
	}
	if !r.Priority.IsValid() {
		return fmt.Errorf("invalid priority: %s", r.Priority)
	}
	if !r.RequestSource.IsValid() {
		return fmt.Errorf("invalid request source: %s", r.RequestSource)
	}
	if r.RequestSource == entities.RequestSourceAvailabilitySlot {
		if r.TargetEngineerID == nil || *r.TargetEngineerID <= 0 {
			return fmt.Errorf("target engineer ID is required for availability slot requests")
		}
		if r.SourceAvailabilitySlotID == nil || *r.SourceAvailabilitySlotID <= 0 {
			return fmt.Errorf("source availability slot ID is required for availability slot requests")
		}
	}
	if strings.TrimSpace(r.Location) == "" {
		return fmt.Errorf("location is required")
	}
	if len(r.Location) < 5 || len(r.Location) > 500 {
		return fmt.Errorf("location must be between 5 and 500 characters")
	}
	if r.Budget != nil && *r.Budget < 0 {
		return fmt.Errorf("budget cannot be negative")
	}
	if r.Deadline != nil && r.Deadline.Before(time.Now()) {
		return fmt.Errorf("deadline cannot be in the past")
	}
	return nil
}

// UpdateRequestRequest represents request to update a repair request
type UpdateRequestRequest struct {
	Title       string                    `json:"title,omitempty" validate:"omitempty,min=5,max=200"`
	Description string                    `json:"description,omitempty" validate:"omitempty,min=10,max=2000"`
	Priority    *entities.RequestPriority `json:"priority,omitempty"`
	Location    string                    `json:"location,omitempty" validate:"omitempty,min=5,max=500"`
	Attachments []string                  `json:"attachments,omitempty"`
	Budget      *float64                  `json:"budget,omitempty" validate:"omitempty,gte=0"`
	Deadline    *time.Time                `json:"deadline,omitempty"`
}

// Validate validates update request request
func (r *UpdateRequestRequest) Validate() error {
	if r.Title != "" && (len(r.Title) < 5 || len(r.Title) > 200) {
		return fmt.Errorf("title must be between 5 and 200 characters")
	}
	if r.Description != "" && (len(r.Description) < 10 || len(r.Description) > 2000) {
		return fmt.Errorf("description must be between 10 and 2000 characters")
	}
	if r.Priority != nil && !r.Priority.IsValid() {
		return fmt.Errorf("invalid priority: %s", *r.Priority)
	}
	if r.Location != "" && (len(r.Location) < 5 || len(r.Location) > 500) {
		return fmt.Errorf("location must be between 5 and 500 characters")
	}
	if r.Budget != nil && *r.Budget < 0 {
		return fmt.Errorf("budget cannot be negative")
	}
	if r.Deadline != nil && r.Deadline.Before(time.Now()) {
		return fmt.Errorf("deadline cannot be in the past")
	}
	return nil
}

// RequestUseCaseImpl implements request business logic
type RequestUseCaseImpl struct {
	requestRepository       entities.RequestRepository
	userRepository          entities.UserRepository
	engineerAvailabilityRepo entities.EngineerAvailabilityRepository
	machineRepository       entities.MachineRepository
	repairHistoryRepository entities.RepairHistoryRepository
	offerRepository         entities.OfferRepository
	notificationUseCase     NotificationUseCase
	logger                  *logger.Logger
}

// NewRequestUseCase creates a new request use case
func NewRequestUseCase(
	requestRepo entities.RequestRepository,
	userRepo entities.UserRepository,
	engineerAvailabilityRepo entities.EngineerAvailabilityRepository,
	machineRepo entities.MachineRepository,
	repairHistoryRepo entities.RepairHistoryRepository,
	offerRepo entities.OfferRepository,
	notificationUseCase NotificationUseCase,
	logger *logger.Logger,
) *RequestUseCaseImpl {
	return &RequestUseCaseImpl{
		requestRepository:       requestRepo,
		userRepository:          userRepo,
		engineerAvailabilityRepo: engineerAvailabilityRepo,
		machineRepository:       machineRepo,
		repairHistoryRepository: repairHistoryRepo,
		offerRepository:         offerRepo,
		notificationUseCase:     notificationUseCase,
		logger:                  logger,
	}
}

// CreateRequest creates a new repair request with validation
func (uc *RequestUseCaseImpl) CreateRequest(ctx context.Context, req *CreateRequestRequest) (*entities.Request, error) {
	// Validate request
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("validation error: %w", err)
	}

	// Verify customer exists and has correct role
	customer, err := uc.userRepository.GetByID(ctx, req.CustomerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get customer: %w", err)
	}
	if customer == nil {
		return nil, fmt.Errorf("customer with ID %d not found", req.CustomerID)
	}
	if customer.Role != "customer" && customer.Role != "admin" {
		return nil, fmt.Errorf("only customers can create repair requests")
	}

	// Verify machine exists
	machine, err := uc.machineRepository.GetByID(ctx, req.MachineID)
	if err != nil {
		return nil, fmt.Errorf("failed to get machine: %w", err)
	}
	if machine == nil {
		return nil, fmt.Errorf("machine with ID %d not found", req.MachineID)
	}
	if machine.Archived {
		return nil, fmt.Errorf("cannot create request for archived machine")
	}

	// Verify customer owns the machine (unless admin)
	if customer.Role == "customer" && machine.OwnerID != req.CustomerID {
		return nil, fmt.Errorf("you can only create requests for your own machines")
	}

	if req.RequestSource == entities.RequestSourceAvailabilitySlot {
		targetEngineer, err := uc.userRepository.GetByID(ctx, *req.TargetEngineerID)
		if err != nil {
			return nil, fmt.Errorf("failed to get target engineer: %w", err)
		}
		if targetEngineer == nil || !targetEngineer.IsEngineer() {
			return nil, fmt.Errorf("target engineer not found")
		}

		if uc.engineerAvailabilityRepo == nil {
			return nil, fmt.Errorf("engineer availability repository is not configured")
		}

		slot, err := uc.engineerAvailabilityRepo.GetByID(ctx, *req.SourceAvailabilitySlotID)
		if err != nil {
			return nil, fmt.Errorf("failed to get engineer availability slot: %w", err)
		}
		if slot == nil {
			return nil, fmt.Errorf("availability slot not found")
		}
		if slot.EngineerID != *req.TargetEngineerID {
			return nil, fmt.Errorf("availability slot does not belong to the selected engineer")
		}
		if slot.EndDate.Before(time.Now().UTC()) {
			return nil, fmt.Errorf("availability slot is no longer active")
		}
	} else {
		req.TargetEngineerID = nil
		req.SourceAvailabilitySlotID = nil
		req.RequestSource = entities.RequestSourceMarketplace
	}

	// Create request entity
	request := &entities.Request{
		CustomerID:               req.CustomerID,
		MachineID:                req.MachineID,
		TargetEngineerID:         req.TargetEngineerID,
		SourceAvailabilitySlotID: req.SourceAvailabilitySlotID,
		RequestSource:            req.RequestSource,
		Title:                    strings.TrimSpace(req.Title),
		Description:              strings.TrimSpace(req.Description),
		Status:                   entities.RequestStatusPending,
		Priority:                 req.Priority,
		Location:                 strings.TrimSpace(req.Location),
		Attachments:              req.Attachments,
		Budget:                   req.Budget,
		Deadline:                 req.Deadline,
		CreatedAt:                time.Now(),
		UpdatedAt:                time.Now(),
	}

	// Validate request entity
	if err := request.Validate(); err != nil {
		return nil, fmt.Errorf("request validation error: %w", err)
	}

	// Create request in repository
	createdRequest, err := uc.requestRepository.Create(ctx, request)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	uc.logger.Infof("Request created successfully: ID=%d, Title=%s, Customer=%d",
		createdRequest.ID, createdRequest.Title, createdRequest.CustomerID)

	if uc.notificationUseCase != nil {
		if err := uc.notificationUseCase.NotifyRequestCreated(ctx, createdRequest); err != nil {
			uc.logger.Warnf("Failed to create notifications for request %d: %v", createdRequest.ID, err)
		}
	}

	return createdRequest, nil
}

// GetRequestByID retrieves request by ID
func (uc *RequestUseCaseImpl) GetRequestByID(ctx context.Context, id int64) (*entities.Request, error) {
	if id <= 0 {
		return nil, fmt.Errorf("invalid request ID: %d", id)
	}

	request, err := uc.requestRepository.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get request by ID: %w", err)
	}

	if request == nil {
		return nil, fmt.Errorf("request with ID %d not found", id)
	}

	return request, nil
}

// UpdateRequest updates an existing request
func (uc *RequestUseCaseImpl) UpdateRequest(ctx context.Context, id int64, req *UpdateRequestRequest) (*entities.Request, error) {
	// Get existing request
	request, err := uc.GetRequestByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Check if request is editable
	if !request.IsEditable() {
		return nil, fmt.Errorf("request with status %s cannot be edited", request.Status)
	}

	// Validate request
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("validation error: %w", err)
	}

	// Update fields if provided
	if req.Title != "" {
		request.Title = strings.TrimSpace(req.Title)
	}
	if req.Description != "" {
		request.Description = strings.TrimSpace(req.Description)
	}
	if req.Priority != nil {
		request.Priority = *req.Priority
	}
	if req.Location != "" {
		request.Location = strings.TrimSpace(req.Location)
	}
	if req.Attachments != nil {
		request.Attachments = req.Attachments
	}
	if req.Budget != nil {
		request.Budget = req.Budget
	}
	if req.Deadline != nil {
		request.Deadline = req.Deadline
	}

	request.UpdatedAt = time.Now()

	// Validate updated request
	if err := request.Validate(); err != nil {
		return nil, fmt.Errorf("request validation error: %w", err)
	}

	// Update in repository
	updatedRequest, err := uc.requestRepository.Update(ctx, request)
	if err != nil {
		return nil, fmt.Errorf("failed to update request: %w", err)
	}

	uc.logger.Infof("Request updated successfully: ID=%d", updatedRequest.ID)

	return updatedRequest, nil
}

// UpdateRequestStatus updates the status of a request with validation
func (uc *RequestUseCaseImpl) UpdateRequestStatus(ctx context.Context, id int64, newStatus entities.RequestStatus, userID int64) error {
	// Get existing request
	request, err := uc.GetRequestByID(ctx, id)
	if err != nil {
		return err
	}

	// Validate status transition
	if !request.CanTransitionTo(newStatus) {
		return fmt.Errorf("cannot transition from %s to %s", request.Status, newStatus)
	}

	// Check permissions based on status change
	user, err := uc.userRepository.GetByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to get user: %w", err)
	}
	if user == nil {
		return fmt.Errorf("user with ID %d not found", userID)
	}

	// Business rules for status changes
	switch newStatus {
	case entities.RequestStatusActive:
		// Only engineers or admins can activate requests (when accepting an offer)
		if user.Role != "engineer" && user.Role != "admin" {
			return fmt.Errorf("only engineers can activate requests")
		}
	case entities.RequestStatusCompleted:
		// Only engineers or admins can complete requests
		if user.Role != "engineer" && user.Role != "admin" {
			return fmt.Errorf("only engineers can complete requests")
		}
	case entities.RequestStatusCancelled:
		// Customers can cancel their own requests, admins can cancel any
		if user.Role == "customer" && request.CustomerID != userID {
			return fmt.Errorf("customers can only cancel their own requests")
		}
		if user.Role != "customer" && user.Role != "admin" {
			return fmt.Errorf("only customers or admins can cancel requests")
		}
	case entities.RequestStatusRejected:
		// Only admins can reject requests
		if user.Role != "admin" {
			return fmt.Errorf("only administrators can reject requests")
		}
	}

	// Update status in repository
	if err := uc.requestRepository.UpdateStatus(ctx, id, newStatus); err != nil {
		return fmt.Errorf("failed to update request status: %w", err)
	}

	uc.logger.Infof("Request status updated: ID=%d, Status=%s, UpdatedBy=%d", id, newStatus, userID)

	return nil
}

// DeleteRequest deletes a request (only if pending and by owner or admin)
func (uc *RequestUseCaseImpl) DeleteRequest(ctx context.Context, id int64, userID int64) error {
	// Get existing request
	request, err := uc.GetRequestByID(ctx, id)
	if err != nil {
		return err
	}

	// Get user for permission check
	user, err := uc.userRepository.GetByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to get user: %w", err)
	}
	if user == nil {
		return fmt.Errorf("user with ID %d not found", userID)
	}

	// Check permissions
	if user.Role == "customer" && request.CustomerID != userID {
		return fmt.Errorf("customers can only delete their own requests")
	}
	if user.Role != "customer" && user.Role != "admin" {
		return fmt.Errorf("only customers or admins can delete requests")
	}

	// Only pending requests can be deleted
	if request.Status != entities.RequestStatusPending {
		return fmt.Errorf("only pending requests can be deleted")
	}

	// Delete request
	if err := uc.requestRepository.Delete(ctx, id); err != nil {
		return fmt.Errorf("failed to delete request: %w", err)
	}

	uc.logger.Infof("Request deleted successfully: ID=%d, DeletedBy=%d", id, userID)

	return nil
}

// ListRequests retrieves requests with filtering and pagination
func (uc *RequestUseCaseImpl) ListRequests(ctx context.Context, filter entities.RequestFilter, userID int64, userRole string) ([]*entities.Request, int64, error) {
	// Apply role-based filtering
	if userRole == "customer" {
		// Customers can only see their own requests
		filter.CustomerID = &userID
	}
	if userRole == "engineer" {
		if filter.TargetEngineerID != nil && *filter.TargetEngineerID != userID {
			return nil, 0, fmt.Errorf("engineers can only list requests targeted to themselves")
		}
		if filter.RequestSource != nil && *filter.RequestSource == entities.RequestSourceAvailabilitySlot {
			filter.TargetEngineerID = &userID
		}
	}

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

	// Get requests
	requests, err := uc.requestRepository.List(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list requests: %w", err)
	}

	// Get total count
	total, err := uc.requestRepository.Count(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count requests: %w", err)
	}

	return requests, total, nil
}

// GetRequestsByStatus retrieves requests by status with role-based filtering
func (uc *RequestUseCaseImpl) GetRequestsByStatus(ctx context.Context, status entities.RequestStatus, userID int64, userRole string, limit, offset int64) ([]*entities.Request, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}

	// Get requests by status
	requests, err := uc.requestRepository.GetByStatus(ctx, status, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get requests by status: %w", err)
	}

	// Apply role-based filtering
	if userRole == "customer" {
		// Filter to only customer's own requests
		filteredRequests := make([]*entities.Request, 0)
		for _, request := range requests {
			if request.CustomerID == userID {
				filteredRequests = append(filteredRequests, request)
			}
		}
		return filteredRequests, nil
	}

	return requests, nil
}

// CompleteWork completes work on a request and creates repair history
func (uc *RequestUseCaseImpl) CompleteWork(ctx context.Context, requestID int64, req *CompleteWorkRequest, userID int64, userRole string) (*entities.RepairHistory, error) {
	// Validate request
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("validation error: %w", err)
	}

	// Get the request
	request, err := uc.GetRequestByID(ctx, requestID)
	if err != nil {
		return nil, fmt.Errorf("failed to get request: %w", err)
	}

	// Check if request is in active status
	if request.Status != entities.RequestStatusActive {
		return nil, fmt.Errorf("request must be in active status to complete work, current status: %s", request.Status)
	}

	// Verify engineer has accepted offer for this request
	offers, err := uc.offerRepository.GetByRequestID(ctx, requestID, 100, 0) // Get all offers for this request
	if err != nil {
		return nil, fmt.Errorf("failed to get offers for request: %w", err)
	}

	var acceptedOffer *entities.Offer
	for _, offer := range offers {
		if offer.EngineerID == userID && offer.Status == entities.OfferStatusAccepted {
			acceptedOffer = offer
			break
		}
	}

	if acceptedOffer == nil {
		return nil, fmt.Errorf("engineer does not have an accepted offer for this request")
	}

	// Create repair history
	now := time.Now()
	repairHistory := &entities.RepairHistory{
		RequestID:         requestID,
		MachineID:         request.MachineID,
		EngineerID:        userID,
		CustomerID:        request.CustomerID,
		OfferID:           &acceptedOffer.ID,
		Title:             request.Title,
		Description:       request.Description,
		Status:            entities.RepairStatusCompleted,
		Priority:          entities.RepairPriorityMedium,                           // Default priority
		StartDate:         now.Add(-time.Duration(req.ActualDuration) * time.Hour), // Estimate start time
		EndDate:           &now,
		EstimatedDuration: req.ActualDuration, // Use actual as estimated for now
		ActualDuration:    &req.ActualDuration,
		Cost:              req.Cost,
		PartsUsed:         req.PartsUsed,
		WorkPerformed:     req.WorkPerformed,
		Issues:            req.Issues,
		Resolution:        req.Resolution,
		QualityRating:     req.QualityRating,
		CustomerFeedback:  req.CustomerFeedback,
		Attachments:       req.Attachments,
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	// Validate repair history
	if err := repairHistory.Validate(); err != nil {
		return nil, fmt.Errorf("repair history validation error: %w", err)
	}

	// Create repair history in repository
	createdRepairHistory, err := uc.repairHistoryRepository.Create(ctx, repairHistory)
	if err != nil {
		return nil, fmt.Errorf("failed to create repair history: %w", err)
	}

	// Update request status to completed
	err = uc.requestRepository.UpdateStatus(ctx, requestID, entities.RequestStatusCompleted)
	if err != nil {
		uc.logger.Errorf("Failed to update request status to completed: %v", err)
		// Don't return error here as repair history was created successfully
		// Just log the error
	}

	uc.logger.Infof("Work completed successfully: RequestID=%d, RepairHistoryID=%d, EngineerID=%d",
		requestID, createdRepairHistory.ID, userID)

	if uc.notificationUseCase != nil {
		if err := uc.notificationUseCase.NotifyRepairCompleted(ctx, createdRepairHistory); err != nil {
			uc.logger.Warnf("Failed to create repair completion notification for request %d: %v", requestID, err)
		}
	}

	return createdRepairHistory, nil
}
