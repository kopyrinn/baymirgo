package usecases

import (
	"context"
	"time"

	"github.com/Olzzhas/baimir-go/internal/entities"
)

// AuthUseCase defines the interface for authentication operations
type AuthUseCase interface {
	Register(ctx context.Context, user *entities.User, password string) (*entities.User, error)
	Login(ctx context.Context, email, password string) (*entities.User, string, string, error) // user, access_token, refresh_token, error
	RefreshToken(ctx context.Context, refreshToken string) (string, string, error)             // new_access_token, new_refresh_token, error
	ValidateToken(ctx context.Context, token string) (*entities.User, error)
}

// UserUseCaseInterface defines the interface for user operations
type UserUseCaseInterface interface {
	GetByID(ctx context.Context, id int64) (*entities.User, error)
	GetByEmail(ctx context.Context, email string) (*entities.User, error)
	Update(ctx context.Context, user *entities.User) error
	List(ctx context.Context, limit, offset int) ([]*entities.User, error)
	ChangePassword(ctx context.Context, userID int64, oldPassword, newPassword string) error
}

// MachineUseCase defines the interface for machine operations
type MachineUseCase interface {
	Create(ctx context.Context, machine *entities.Machine) error
	GetByID(ctx context.Context, id int64) (*entities.Machine, error)
	Update(ctx context.Context, machine *entities.Machine) error
	Archive(ctx context.Context, id int64) error
	List(ctx context.Context, limit, offset int, includeArchived bool) ([]*entities.Machine, error)
	Search(ctx context.Context, query string, limit, offset int) ([]*entities.Machine, error)
}

// RequestUseCase defines the interface for request operations
type RequestUseCase interface {
	Create(ctx context.Context, request *entities.Request) error
	GetByID(ctx context.Context, id int64) (*entities.Request, error)
	Update(ctx context.Context, request *entities.Request) error
	UpdateStatus(ctx context.Context, id int64, status entities.RequestStatus) error
	List(ctx context.Context, limit, offset int) ([]*entities.Request, error)
	ListByCustomer(ctx context.Context, customerID int64, limit, offset int) ([]*entities.Request, error)
	ListByStatus(ctx context.Context, status entities.RequestStatus, limit, offset int) ([]*entities.Request, error)
}

// OfferUseCase defines the interface for offer operations
type OfferUseCase interface {
	// Basic operations
	CreateOffer(ctx context.Context, offer *entities.Offer) (*entities.Offer, error)
	GetOfferByID(ctx context.Context, id int64, userID int64, userRole string) (*entities.Offer, error)
	UpdateOffer(ctx context.Context, offer *entities.Offer, userID int64, userRole string) (*entities.Offer, error)
	DeleteOffer(ctx context.Context, id int64, userID int64, userRole string) error

	// List operations
	ListOffers(ctx context.Context, filter entities.OfferFilter, userID int64, userRole string) ([]*entities.Offer, int64, error)
	GetOffersByRequest(ctx context.Context, requestID int64, userID int64, userRole string) ([]*entities.Offer, error)
	GetOffersByEngineer(ctx context.Context, engineerID int64, userID int64, userRole string) ([]*entities.Offer, error)

	// Status operations
	AcceptOffer(ctx context.Context, offerID int64, userID int64) error
	RejectOffer(ctx context.Context, offerID int64, userID int64) error
	WithdrawOffer(ctx context.Context, offerID int64, userID int64) error

	// Statistics
	GetOfferStats(ctx context.Context, engineerID *int64, userID int64, userRole string) (map[entities.OfferStatus]int64, error)
}





// FileUseCase defines the interface for file operations
type FileUseCase interface {
	Upload(ctx context.Context, filename string, data []byte, contentType string) (string, error)
	GetDownloadURL(ctx context.Context, filename string) (string, error)
	Delete(ctx context.Context, filename string) error
}

// MessageUseCase defines the interface for message operations
type MessageUseCase interface {
	// Basic CRUD operations
	CreateMessage(ctx context.Context, message *entities.Message, userID int64, userRole string) (*entities.Message, error)
	GetMessage(ctx context.Context, messageID int64, userID int64, userRole string) (*entities.Message, error)
	UpdateMessage(ctx context.Context, message *entities.Message, userID int64, userRole string) (*entities.Message, error)
	DeleteMessage(ctx context.Context, messageID int64, userID int64, userRole string) error

	// List and search operations
	ListMessages(ctx context.Context, filter entities.MessageFilter, userID int64, userRole string) ([]*entities.Message, int64, error)
	GetRequestMessages(ctx context.Context, requestID int64, userID int64, userRole string, limit, offset int64) ([]*entities.Message, error)
	GetConversation(ctx context.Context, requestID int64, userID1, userID2 int64, currentUserID int64, userRole string, limit, offset int64) ([]*entities.Message, error)

	// Read status operations
	MarkMessageAsRead(ctx context.Context, messageID int64, userID int64) error
	MarkAllMessagesAsRead(ctx context.Context, requestID int64, userID int64) error
	GetUnreadCount(ctx context.Context, requestID int64, userID int64) (int64, error)
	GetUnreadMessages(ctx context.Context, userID int64, limit, offset int64) ([]*entities.Message, error)

	// Statistics and utilities
	GetMessageStats(ctx context.Context, requestID *int64, userID int64, userRole string) (map[string]int64, error)
	CreateSystemMessage(ctx context.Context, requestID int64, content string) (*entities.Message, error)
}

// RepairHistoryUseCase defines the interface for repair history operations
type RepairHistoryUseCase interface {
	// Basic CRUD operations
	CreateRepairHistory(ctx context.Context, history *entities.RepairHistory, userID int64, userRole string) (*entities.RepairHistory, error)
	GetRepairHistory(ctx context.Context, id int64, userID int64, userRole string) (*entities.RepairHistory, error)
	UpdateRepairHistory(ctx context.Context, history *entities.RepairHistory, userID int64, userRole string) (*entities.RepairHistory, error)
	DeleteRepairHistory(ctx context.Context, id int64, userID int64, userRole string) error

	// List and search operations
	ListRepairHistories(ctx context.Context, filter entities.RepairHistoryFilter, userID int64, userRole string) ([]*entities.RepairHistory, int64, error)

	// Specific queries
	GetRepairHistoriesByRequest(ctx context.Context, requestID int64, userID int64, userRole string) ([]*entities.RepairHistory, error)
	GetRepairHistoriesByMachine(ctx context.Context, machineID int64, limit, offset int64, userID int64, userRole string) ([]*entities.RepairHistory, error)
	GetRepairHistoriesByEngineer(ctx context.Context, engineerID int64, limit, offset int64, userID int64, userRole string) ([]*entities.RepairHistory, error)
	GetRepairHistoriesByCustomer(ctx context.Context, customerID int64, limit, offset int64, userID int64, userRole string) ([]*entities.RepairHistory, error)

	// Status operations
	UpdateRepairStatus(ctx context.Context, id int64, status entities.RepairStatus, userID int64, userRole string) error
	CompleteRepair(ctx context.Context, id int64, actualDuration *int, qualityRating *int, customerFeedback string, userID int64, userRole string) error

	// Statistics
	GetRepairStats(ctx context.Context, engineerID *int64, customerID *int64, userID int64, userRole string) (map[string]interface{}, error)
	GetCostSummary(ctx context.Context, dateFrom, dateTo *time.Time, userID int64, userRole string) (map[string]float64, error)
}
