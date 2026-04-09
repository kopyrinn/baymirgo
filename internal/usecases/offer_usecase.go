package usecases

import (
	"context"
	"fmt"
	"time"

	"github.com/Olzzhas/baimir-go/internal/entities"
	"github.com/Olzzhas/baimir-go/pkg/logger"
)

// OfferUseCaseInterface defines the interface for offer business logic
type OfferUseCaseInterface interface {
	// Basic operations
	CreateOffer(ctx context.Context, offer *entities.Offer) (*entities.Offer, error)
	GetOfferByID(ctx context.Context, id int64, userID int64, userRole string) (*entities.Offer, error)
	UpdateOffer(ctx context.Context, offer *entities.Offer, userID int64, userRole string) (*entities.Offer, error)
	DeleteOffer(ctx context.Context, id int64, userID int64, userRole string) error

	// List operations
	ListOffers(ctx context.Context, filter entities.OfferFilter, userID int64, userRole string) ([]*entities.Offer, int64, error)
	GetOffersByRequest(ctx context.Context, requestID int64, userID int64, userRole string) ([]*entities.Offer, error)
	GetOffersByEngineer(ctx context.Context, engineerID int64, userID int64, userRole string) ([]*entities.Offer, error)
	GetOffersByEngineerWithDetails(ctx context.Context, engineerID int64, userID int64, userRole string) ([]*entities.Offer, error)

	// Status operations
	AcceptOffer(ctx context.Context, offerID int64, userID int64) error
	RejectOffer(ctx context.Context, offerID int64, userID int64) error
	WithdrawOffer(ctx context.Context, offerID int64, userID int64) error

	// Statistics
	GetOfferStats(ctx context.Context, engineerID *int64, userID int64, userRole string) (map[entities.OfferStatus]int64, error)
}

// OfferUseCaseImpl implements OfferUseCaseInterface
type OfferUseCaseImpl struct {
	offerRepo      entities.OfferRepository
	requestRepo    entities.RequestRepository
	userRepo       entities.UserRepository
	messageUseCase MessageUseCaseInterface
	notificationUseCase NotificationUseCase
	logger         *logger.Logger
}

// NewOfferUseCase creates a new offer use case
func NewOfferUseCase(
	offerRepo entities.OfferRepository,
	requestRepo entities.RequestRepository,
	userRepo entities.UserRepository,
	messageUseCase MessageUseCaseInterface,
	notificationUseCase NotificationUseCase,
	logger *logger.Logger,
) OfferUseCaseInterface {
	return &OfferUseCaseImpl{
		offerRepo:           offerRepo,
		requestRepo:         requestRepo,
		userRepo:            userRepo,
		messageUseCase:      messageUseCase,
		notificationUseCase: notificationUseCase,
		logger:              logger,
	}
}

// CreateOffer creates a new offer
func (uc *OfferUseCaseImpl) CreateOffer(ctx context.Context, offer *entities.Offer) (*entities.Offer, error) {
	// Validate offer data
	if err := offer.Validate(); err != nil {
		return nil, fmt.Errorf("invalid offer data: %w", err)
	}

	// Check if request exists and is active
	request, err := uc.requestRepo.GetByID(ctx, offer.RequestID)
	if err != nil {
		return nil, fmt.Errorf("failed to get request: %w", err)
	}
	if request == nil {
		return nil, fmt.Errorf("request not found")
	}
	if request.Status != entities.RequestStatusPending && request.Status != entities.RequestStatusActive {
		return nil, fmt.Errorf("cannot create offer for request with status: %s", request.Status)
	}

	// Check if engineer exists and has engineer role
	engineer, err := uc.userRepo.GetByID(ctx, offer.EngineerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get engineer: %w", err)
	}
	if engineer == nil {
		return nil, fmt.Errorf("engineer not found")
	}
	if engineer.Role != "engineer" {
		return nil, fmt.Errorf("user is not an engineer")
	}

	// Check if engineer already has a pending offer for this request
	existingOffers, err := uc.offerRepo.GetByRequestID(ctx, offer.RequestID, 100, 0)
	if err != nil {
		return nil, fmt.Errorf("failed to check existing offers: %w", err)
	}
	for _, existingOffer := range existingOffers {
		if existingOffer.EngineerID == offer.EngineerID && existingOffer.Status == entities.OfferStatusPending {
			return nil, fmt.Errorf("engineer already has a pending offer for this request")
		}
	}

	// Set default values
	offer.Status = entities.OfferStatusPending
	offer.CreatedAt = time.Now()
	offer.UpdatedAt = time.Now()

	// Create offer
	createdOffer, err := uc.offerRepo.Create(ctx, offer)
	if err != nil {
		return nil, fmt.Errorf("failed to create offer: %w", err)
	}

	uc.logger.Infof("Offer created: ID=%d, RequestID=%d, EngineerID=%d, Price=%.2f",
		createdOffer.ID, createdOffer.RequestID, createdOffer.EngineerID, createdOffer.Price)

	if uc.notificationUseCase != nil {
		if err := uc.notificationUseCase.NotifyOfferReceived(ctx, createdOffer); err != nil {
			uc.logger.Warnf("Failed to create notification for offer %d: %v", createdOffer.ID, err)
		}
	}

	return createdOffer, nil
}

// GetOfferByID retrieves an offer by ID with permission checks
func (uc *OfferUseCaseImpl) GetOfferByID(ctx context.Context, id int64, userID int64, userRole string) (*entities.Offer, error) {
	offer, err := uc.offerRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get offer: %w", err)
	}
	if offer == nil {
		return nil, fmt.Errorf("offer not found")
	}

	// Check permissions
	if !uc.canViewOffer(ctx, offer, userID, userRole) {
		return nil, fmt.Errorf("access denied")
	}

	return offer, nil
}

// canViewOffer checks if user can view the offer
func (uc *OfferUseCaseImpl) canViewOffer(ctx context.Context, offer *entities.Offer, userID int64, userRole string) bool {
	// Admin can view all offers
	if userRole == "admin" {
		return true
	}

	// Engineer can view their own offers
	if userRole == "engineer" && offer.EngineerID == userID {
		return true
	}

	// Customer can view offers for their requests
	if userRole == "customer" {
		request, err := uc.requestRepo.GetByID(ctx, offer.RequestID)
		if err != nil {
			uc.logger.Errorf("Failed to get request for permission check: %v", err)
			return false
		}
		if request != nil && request.CustomerID == userID {
			return true
		}
	}

	return false
}

// UpdateOffer updates an existing offer
func (uc *OfferUseCaseImpl) UpdateOffer(ctx context.Context, offer *entities.Offer, userID int64, userRole string) (*entities.Offer, error) {
	// Get existing offer
	existingOffer, err := uc.offerRepo.GetByID(ctx, offer.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get existing offer: %w", err)
	}
	if existingOffer == nil {
		return nil, fmt.Errorf("offer not found")
	}

	// Check permissions - only engineer who created the offer can update it
	if userRole != "admin" && (userRole != "engineer" || existingOffer.EngineerID != userID) {
		return nil, fmt.Errorf("access denied")
	}

	// Check if offer is editable
	if !existingOffer.IsEditable() {
		return nil, fmt.Errorf("offer cannot be edited in current status: %s", existingOffer.Status)
	}

	// Validate updated data
	if err := offer.Validate(); err != nil {
		return nil, fmt.Errorf("invalid offer data: %w", err)
	}

	// Preserve certain fields
	offer.ID = existingOffer.ID
	offer.RequestID = existingOffer.RequestID
	offer.EngineerID = existingOffer.EngineerID
	offer.Status = existingOffer.Status
	offer.CreatedAt = existingOffer.CreatedAt
	offer.UpdatedAt = time.Now()

	// Update offer
	updatedOffer, err := uc.offerRepo.Update(ctx, offer)
	if err != nil {
		return nil, fmt.Errorf("failed to update offer: %w", err)
	}

	uc.logger.Infof("Offer updated: ID=%d", updatedOffer.ID)
	return updatedOffer, nil
}

// DeleteOffer deletes an offer
func (uc *OfferUseCaseImpl) DeleteOffer(ctx context.Context, id int64, userID int64, userRole string) error {
	// Get existing offer
	offer, err := uc.offerRepo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get offer: %w", err)
	}
	if offer == nil {
		return fmt.Errorf("offer not found")
	}

	// Check permissions - only engineer who created the offer or admin can delete it
	if userRole != "admin" && (userRole != "engineer" || offer.EngineerID != userID) {
		return fmt.Errorf("access denied")
	}

	// Check if offer can be deleted (only pending offers)
	if offer.Status != entities.OfferStatusPending {
		return fmt.Errorf("cannot delete offer with status: %s", offer.Status)
	}

	// Delete offer
	if err := uc.offerRepo.Delete(ctx, id); err != nil {
		return fmt.Errorf("failed to delete offer: %w", err)
	}

	uc.logger.Infof("Offer deleted: ID=%d", id)
	return nil
}

// ListOffers lists offers with filtering and pagination
func (uc *OfferUseCaseImpl) ListOffers(ctx context.Context, filter entities.OfferFilter, userID int64, userRole string) ([]*entities.Offer, int64, error) {
	// Apply role-based filtering
	switch userRole {
	case "admin":
		// Admin can see all offers
	case "engineer":
		// Engineer can only see their own offers
		filter.EngineerID = &userID
	case "customer":
		// Customer can only see offers for their requests
		// We need to get customer's request IDs first
		customerRequests, err := uc.requestRepo.List(ctx, entities.RequestFilter{
			CustomerID: &userID,
			Limit:      1000, // Get all customer requests
		})
		if err != nil {
			return nil, 0, fmt.Errorf("failed to get customer requests: %w", err)
		}

		// If customer has no requests, return empty result
		if len(customerRequests) == 0 {
			return []*entities.Offer{}, 0, nil
		}

		// Filter offers by customer's request IDs
		// For simplicity, we'll check each offer individually
		// In a real system, you might want to optimize this with a more complex query
	default:
		return nil, 0, fmt.Errorf("invalid user role")
	}

	// Get offers
	offers, err := uc.offerRepo.List(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list offers: %w", err)
	}

	// For customers, filter out offers not for their requests
	if userRole == "customer" {
		filteredOffers := []*entities.Offer{}
		for _, offer := range offers {
			request, err := uc.requestRepo.GetByID(ctx, offer.RequestID)
			if err != nil {
				uc.logger.Errorf("Failed to get request %d for offer %d: %v", offer.RequestID, offer.ID, err)
				continue
			}
			if request != nil && request.CustomerID == userID {
				filteredOffers = append(filteredOffers, offer)
			}
		}
		offers = filteredOffers
	}

	// Get total count
	count, err := uc.offerRepo.Count(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count offers: %w", err)
	}

	return offers, count, nil
}

// GetOffersByRequest gets offers for a specific request
func (uc *OfferUseCaseImpl) GetOffersByRequest(ctx context.Context, requestID int64, userID int64, userRole string) ([]*entities.Offer, error) {
	// Check if user can view offers for this request
	request, err := uc.requestRepo.GetByID(ctx, requestID)
	if err != nil {
		return nil, fmt.Errorf("failed to get request: %w", err)
	}
	if request == nil {
		return nil, fmt.Errorf("request not found")
	}

	// Check permissions
	canView := false
	switch userRole {
	case "admin":
		canView = true
	case "customer":
		canView = request.CustomerID == userID
	case "engineer":
		// Engineers can see offers for requests they have offers on
		// For simplicity, we'll allow all engineers to see offers (they need this to compete)
		canView = true
	}

	if !canView {
		return nil, fmt.Errorf("access denied")
	}

	// Get offers for request
	offers, err := uc.offerRepo.GetByRequestID(ctx, requestID, 100, 0)
	if err != nil {
		return nil, fmt.Errorf("failed to get offers for request: %w", err)
	}

	return offers, nil
}

// GetOffersByEngineer gets offers by a specific engineer
func (uc *OfferUseCaseImpl) GetOffersByEngineer(ctx context.Context, engineerID int64, userID int64, userRole string) ([]*entities.Offer, error) {
	// Check permissions
	canView := false
	switch userRole {
	case "admin":
		canView = true
	case "engineer":
		canView = engineerID == userID // Engineers can only see their own offers
	case "customer":
		// Customers cannot directly view engineer's offers
		canView = false
	}

	if !canView {
		return nil, fmt.Errorf("access denied")
	}

	// Get offers by engineer
	offers, err := uc.offerRepo.GetByEngineerID(ctx, engineerID, 100, 0)
	if err != nil {
		return nil, fmt.Errorf("failed to get offers by engineer: %w", err)
	}

	return offers, nil
}

// GetOffersByEngineerWithDetails gets offers by a specific engineer with request and machine details
func (uc *OfferUseCaseImpl) GetOffersByEngineerWithDetails(ctx context.Context, engineerID int64, userID int64, userRole string) ([]*entities.Offer, error) {
	// Check permissions
	canView := false
	switch userRole {
	case "admin":
		canView = true
	case "engineer":
		canView = engineerID == userID // Engineers can only see their own offers
	case "customer":
		// Customers cannot directly view engineer's offers
		canView = false
	}

	if !canView {
		return nil, fmt.Errorf("access denied")
	}

	// Get offers by engineer with details
	offers, err := uc.offerRepo.GetByEngineerIDWithDetails(ctx, engineerID, 100, 0)
	if err != nil {
		return nil, fmt.Errorf("failed to get offers by engineer with details: %w", err)
	}

	return offers, nil
}

// AcceptOffer accepts an offer (only customer who owns the request can do this)
func (uc *OfferUseCaseImpl) AcceptOffer(ctx context.Context, offerID int64, userID int64) error {
	// Get offer
	offer, err := uc.offerRepo.GetByID(ctx, offerID)
	if err != nil {
		return fmt.Errorf("failed to get offer: %w", err)
	}
	if offer == nil {
		return fmt.Errorf("offer not found")
	}

	// Get request to check ownership
	request, err := uc.requestRepo.GetByID(ctx, offer.RequestID)
	if err != nil {
		return fmt.Errorf("failed to get request: %w", err)
	}
	if request == nil {
		return fmt.Errorf("request not found")
	}

	// Check if user is the customer who owns the request
	if request.CustomerID != userID {
		return fmt.Errorf("only the request owner can accept offers")
	}

	// Check if offer can be accepted
	if !offer.IsAcceptable() {
		return fmt.Errorf("offer cannot be accepted in current status: %s", offer.Status)
	}

	// Check if request is still open for offers
	if request.Status != entities.RequestStatusPending && request.Status != entities.RequestStatusActive {
		return fmt.Errorf("request is no longer accepting offers")
	}

	// Accept the offer
	if err := uc.offerRepo.UpdateStatus(ctx, offerID, entities.OfferStatusAccepted); err != nil {
		return fmt.Errorf("failed to accept offer: %w", err)
	}
	offer.Status = entities.OfferStatusAccepted

	// Reject all other pending offers for this request
	if err := uc.offerRepo.RejectAllOtherOffers(ctx, offer.RequestID, offerID); err != nil {
		uc.logger.Errorf("Failed to reject other offers for request %d: %v", offer.RequestID, err)
		// Don't fail the whole operation, just log the error
	}

	// Update request status to active (work is starting)
	if err := uc.requestRepo.UpdateStatus(ctx, offer.RequestID, entities.RequestStatusActive); err != nil {
		uc.logger.Errorf("Failed to update request status to active: %v", err)
		// Don't fail the whole operation, just log the error
	}

	// Send automatic system message about deal agreement
	uc.logger.Infof("Attempting to create system message for accepted offer %d", offerID)
	if uc.messageUseCase != nil {
		uc.logger.Infof("MessageUseCase is available, creating system message")
		systemMessage := &entities.Message{
			RequestID:   offer.RequestID,
			SenderID:    request.CustomerID, // Customer as sender
			ReceiverID:  &offer.EngineerID,  // Engineer as receiver
			Type:        entities.MessageTypeSystem,
			Content:     fmt.Sprintf("🤝 Сделка согласована! Клиент принял предложение инженера на сумму %.2f тенге. Работа может быть начата.", offer.Price),
			Attachments: []string{},
			IsRead:      false,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}

		uc.logger.Infof("System message prepared: RequestID=%d, SenderID=%d, ReceiverID=%d, Content=%s",
			systemMessage.RequestID, systemMessage.SenderID, *systemMessage.ReceiverID, systemMessage.Content)
		_, err := uc.messageUseCase.CreateMessage(ctx, systemMessage, request.CustomerID, "system")
		if err != nil {
			uc.logger.Errorf("Failed to create system message for accepted offer %d: %v", offerID, err)
			// Don't fail the whole operation, just log the error
		} else {
			uc.logger.Infof("System message created successfully for accepted offer: ID=%d", offerID)
		}
	} else {
		uc.logger.Errorf("MessageUseCase is nil! Cannot create system message for offer %d", offerID)
	}

	uc.logger.Infof("Offer accepted: ID=%d, RequestID=%d, EngineerID=%d", offerID, offer.RequestID, offer.EngineerID)

	if uc.notificationUseCase != nil {
		if err := uc.notificationUseCase.NotifyOfferAccepted(ctx, offer); err != nil {
			uc.logger.Warnf("Failed to create acceptance notification for offer %d: %v", offerID, err)
		}
	}

	return nil
}

// RejectOffer rejects an offer (only customer who owns the request can do this)
func (uc *OfferUseCaseImpl) RejectOffer(ctx context.Context, offerID int64, userID int64) error {
	// Get offer
	offer, err := uc.offerRepo.GetByID(ctx, offerID)
	if err != nil {
		return fmt.Errorf("failed to get offer: %w", err)
	}
	if offer == nil {
		return fmt.Errorf("offer not found")
	}

	// Get request to check ownership
	request, err := uc.requestRepo.GetByID(ctx, offer.RequestID)
	if err != nil {
		return fmt.Errorf("failed to get request: %w", err)
	}
	if request == nil {
		return fmt.Errorf("request not found")
	}

	// Check if user is the customer who owns the request
	if request.CustomerID != userID {
		return fmt.Errorf("only the request owner can reject offers")
	}

	// Check if offer can be rejected
	if !offer.IsRejectable() {
		return fmt.Errorf("offer cannot be rejected in current status: %s", offer.Status)
	}

	// Reject the offer
	if err := uc.offerRepo.UpdateStatus(ctx, offerID, entities.OfferStatusRejected); err != nil {
		return fmt.Errorf("failed to reject offer: %w", err)
	}

	uc.logger.Infof("Offer rejected: ID=%d, RequestID=%d, EngineerID=%d", offerID, offer.RequestID, offer.EngineerID)
	return nil
}

// WithdrawOffer withdraws an offer (only engineer who created it can do this)
func (uc *OfferUseCaseImpl) WithdrawOffer(ctx context.Context, offerID int64, userID int64) error {
	// Get offer
	offer, err := uc.offerRepo.GetByID(ctx, offerID)
	if err != nil {
		return fmt.Errorf("failed to get offer: %w", err)
	}
	if offer == nil {
		return fmt.Errorf("offer not found")
	}

	// Check if user is the engineer who created the offer
	if offer.EngineerID != userID {
		return fmt.Errorf("only the offer creator can withdraw it")
	}

	// Check if offer can be withdrawn
	if !offer.IsWithdrawable() {
		return fmt.Errorf("offer cannot be withdrawn in current status: %s", offer.Status)
	}

	// Withdraw the offer
	if err := uc.offerRepo.UpdateStatus(ctx, offerID, entities.OfferStatusWithdrawn); err != nil {
		return fmt.Errorf("failed to withdraw offer: %w", err)
	}

	uc.logger.Infof("Offer withdrawn: ID=%d, RequestID=%d, EngineerID=%d", offerID, offer.RequestID, offer.EngineerID)
	return nil
}

// GetOfferStats gets offer statistics
func (uc *OfferUseCaseImpl) GetOfferStats(ctx context.Context, engineerID *int64, userID int64, userRole string) (map[entities.OfferStatus]int64, error) {
	// Check permissions
	canView := false
	switch userRole {
	case "admin":
		canView = true
	case "engineer":
		// Engineers can only see their own stats
		if engineerID != nil && *engineerID == userID {
			canView = true
		} else if engineerID == nil {
			// If no specific engineer requested, show current user's stats
			engineerID = &userID
			canView = true
		}
	case "customer":
		// Customers cannot view offer stats
		canView = false
	}

	if !canView {
		return nil, fmt.Errorf("access denied")
	}

	// Get stats
	stats, err := uc.offerRepo.GetOfferStats(ctx, engineerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get offer stats: %w", err)
	}

	return stats, nil
}
