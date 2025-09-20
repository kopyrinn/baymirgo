package repositories

import (
	"context"

	"github.com/Olzzhas/baimir-go/internal/entities"
)

// UserRepository defines the interface for user data operations
type UserRepository interface {
	Create(ctx context.Context, user *entities.User) error
	GetByID(ctx context.Context, id int64) (*entities.User, error)
	GetByEmail(ctx context.Context, email string) (*entities.User, error)
	Update(ctx context.Context, user *entities.User) error
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context, limit, offset int) ([]*entities.User, error)
}

// MachineRepository defines the interface for machine data operations
type MachineRepository interface {
	Create(ctx context.Context, machine *entities.Machine) error
	GetByID(ctx context.Context, id int64) (*entities.Machine, error)
	Update(ctx context.Context, machine *entities.Machine) error
	Archive(ctx context.Context, id int64) error
	List(ctx context.Context, limit, offset int, includeArchived bool) ([]*entities.Machine, error)
	Search(ctx context.Context, query string, limit, offset int) ([]*entities.Machine, error)
}

// RequestRepository defines the interface for request data operations
type RequestRepository interface {
	Create(ctx context.Context, request *entities.Request) error
	GetByID(ctx context.Context, id int64) (*entities.Request, error)
	Update(ctx context.Context, request *entities.Request) error
	List(ctx context.Context, limit, offset int) ([]*entities.Request, error)
	ListByCustomer(ctx context.Context, customerID int64, limit, offset int) ([]*entities.Request, error)
	ListByStatus(ctx context.Context, status entities.RequestStatus, limit, offset int) ([]*entities.Request, error)
}

// OfferRepository defines the interface for offer data operations
type OfferRepository interface {
	Create(ctx context.Context, offer *entities.Offer) error
	GetByID(ctx context.Context, id int64) (*entities.Offer, error)
	Update(ctx context.Context, offer *entities.Offer) error
	ListByRequest(ctx context.Context, requestID int64) ([]*entities.Offer, error)
	ListByEngineer(ctx context.Context, engineerID int64, limit, offset int) ([]*entities.Offer, error)
	RejectOthersForRequest(ctx context.Context, requestID, acceptedOfferID int64) error
}

// MessageRepository defines the interface for message data operations
type MessageRepository interface {
	Create(ctx context.Context, message *entities.Message) error
	GetByID(ctx context.Context, id int64) (*entities.Message, error)
	ListByRequest(ctx context.Context, requestID int64, limit, offset int) ([]*entities.Message, error)
	ListBetweenUsers(ctx context.Context, user1ID, user2ID int64, limit, offset int) ([]*entities.Message, error)
}

// RepairHistoryRepository defines the interface for repair history data operations
type RepairHistoryRepository interface {
	Create(ctx context.Context, history *entities.RepairHistory) error
	GetByID(ctx context.Context, id int64) (*entities.RepairHistory, error)
	ListByMachine(ctx context.Context, machineID int64, limit, offset int) ([]*entities.RepairHistory, error)
	ListByEngineer(ctx context.Context, engineerID int64, limit, offset int) ([]*entities.RepairHistory, error)
}
