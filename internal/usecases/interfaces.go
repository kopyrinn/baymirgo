package usecases

import (
	"context"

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

// MessageUseCase defines the interface for message operations
type MessageUseCase interface {
	Send(ctx context.Context, message *entities.Message) error
	GetByID(ctx context.Context, id int64) (*entities.Message, error)
	ListByRequest(ctx context.Context, requestID, userID int64, limit, offset int) ([]*entities.Message, error)
}

// RepairHistoryUseCase defines the interface for repair history operations
type RepairHistoryUseCase interface {
	Create(ctx context.Context, history *entities.RepairHistory) error
	GetByID(ctx context.Context, id int64) (*entities.RepairHistory, error)
	ListByMachine(ctx context.Context, machineID int64, limit, offset int) ([]*entities.RepairHistory, error)
	ListByEngineer(ctx context.Context, engineerID int64, limit, offset int) ([]*entities.RepairHistory, error)
}

// FileUseCase defines the interface for file operations
type FileUseCase interface {
	Upload(ctx context.Context, filename string, data []byte, contentType string) (string, error)
	GetDownloadURL(ctx context.Context, filename string) (string, error)
	Delete(ctx context.Context, filename string) error
}
