package usecases

import (
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"strings"
	"time"

	"github.com/Olzzhas/baimir-go/internal/entities"
)

// CompleteWorkRequest represents request to complete work on a repair request
type CompleteWorkRequest struct {
	Issues           string   `json:"issues" validate:"required"`
	Resolution       string   `json:"resolution" validate:"required"`
	WorkPerformed    string   `json:"work_performed" validate:"required"`
	PartsUsed        []string `json:"parts_used"`
	ActualDuration   int      `json:"actual_duration" validate:"required,min=1"`
	Cost             float64  `json:"cost" validate:"required,min=0"`
	Attachments      []string `json:"attachments"`
	QualityRating    *int     `json:"quality_rating,omitempty" validate:"omitempty,min=1,max=5"`
	CustomerFeedback string   `json:"customer_feedback"`
}

// Validate validates complete work request
func (r *CompleteWorkRequest) Validate() error {
	if strings.TrimSpace(r.Issues) == "" {
		return fmt.Errorf("issues description is required")
	}
	if len(r.Issues) < 10 {
		return fmt.Errorf("issues description must be at least 10 characters")
	}
	if len(r.Issues) > 2000 {
		return fmt.Errorf("issues description must be at most 2000 characters")
	}

	if strings.TrimSpace(r.Resolution) == "" {
		return fmt.Errorf("resolution description is required")
	}
	if len(r.Resolution) < 10 {
		return fmt.Errorf("resolution description must be at least 10 characters")
	}
	if len(r.Resolution) > 2000 {
		return fmt.Errorf("resolution description must be at most 2000 characters")
	}

	if strings.TrimSpace(r.WorkPerformed) == "" {
		return fmt.Errorf("work performed description is required")
	}
	if len(r.WorkPerformed) < 10 {
		return fmt.Errorf("work performed description must be at least 10 characters")
	}
	if len(r.WorkPerformed) > 2000 {
		return fmt.Errorf("work performed description must be at most 2000 characters")
	}

	if r.ActualDuration <= 0 {
		return fmt.Errorf("actual duration must be positive")
	}

	if r.Cost < 0 {
		return fmt.Errorf("cost cannot be negative")
	}

	if r.QualityRating != nil && (*r.QualityRating < 1 || *r.QualityRating > 5) {
		return fmt.Errorf("quality rating must be between 1 and 5")
	}

	return nil
}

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
	CompleteWork(ctx context.Context, requestID int64, req *CompleteWorkRequest, userID int64, userRole string) (*entities.RepairHistory, error)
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
	GetOffersByEngineerWithDetails(ctx context.Context, engineerID int64, userID int64, userRole string) ([]*entities.Offer, error)

	// Status operations
	AcceptOffer(ctx context.Context, offerID int64, userID int64) error
	RejectOffer(ctx context.Context, offerID int64, userID int64) error
	WithdrawOffer(ctx context.Context, offerID int64, userID int64) error

	// Statistics
	GetOfferStats(ctx context.Context, engineerID *int64, userID int64, userRole string) (map[entities.OfferStatus]int64, error)
}

// FileUseCase defines the interface for file business logic
type FileUseCase interface {
	// File operations
	UploadFile(ctx context.Context, fileHeader *multipart.FileHeader, entityType string, entityID *int64, description string, tags []string, userID int64, userRole string) (*entities.File, error)
	GetFile(ctx context.Context, id int64, userID int64, userRole string) (*entities.File, error)
	UpdateFile(ctx context.Context, file *entities.File, userID int64, userRole string) (*entities.File, error)
	DeleteFile(ctx context.Context, id int64, userID int64, userRole string) error

	// File content operations
	DownloadFile(ctx context.Context, id int64, userID int64, userRole string) (io.ReadCloser, *entities.File, error)
	GetFileURL(ctx context.Context, id int64, userID int64, userRole string) (string, *entities.File, error)

	// List and search operations
	ListFiles(ctx context.Context, filter entities.FileFilter, userID int64, userRole string) ([]*entities.File, int64, error)
	GetFilesByEntity(ctx context.Context, entityType string, entityID int64, userID int64, userRole string, limit, offset int64) ([]*entities.File, error)
	GetFilesByUploader(ctx context.Context, uploaderID int64, userID int64, userRole string, limit, offset int64) ([]*entities.File, error)
	GetFilesByTags(ctx context.Context, tags []string, userID int64, userRole string, limit, offset int64) ([]*entities.File, error)
	GetFilesByStoragePaths(ctx context.Context, storagePaths []string, userID int64, userRole string) ([]*entities.FileWithURL, error)

	// Status operations
	UpdateFileStatus(ctx context.Context, id int64, status entities.FileStatus, userID int64, userRole string) error

	// Statistics
	GetFileStats(ctx context.Context, uploaderID *int64, entityType *string, userID int64, userRole string) (map[string]interface{}, error)
	GetStorageUsage(ctx context.Context, uploaderID *int64, userID int64, userRole string) (map[string]int64, error)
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

	// Conversations
	GetMyConversations(ctx context.Context, userID int64, userRole string, limit, offset int64) ([]*entities.Conversation, error)
	GetConversationWithUser(ctx context.Context, requestID int64, interlocutorID int64, userID int64, userRole string, limit, offset int64) ([]*entities.Message, error)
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

// ReportUseCase defines the interface for report business logic
type ReportUseCase interface {
	// Basic operations
	CreateReport(ctx context.Context, report *entities.Report, userID int64, userRole string) (*entities.Report, error)
	GetReport(ctx context.Context, id int64, userID int64, userRole string) (*entities.Report, error)
	UpdateReport(ctx context.Context, report *entities.Report, userID int64, userRole string) (*entities.Report, error)
	DeleteReport(ctx context.Context, id int64, userID int64, userRole string) error

	// List and search operations
	ListReports(ctx context.Context, filter entities.ReportFilter, userID int64, userRole string) ([]*entities.Report, int64, error)
	GetUserReports(ctx context.Context, targetUserID int64, userID int64, userRole string, limit, offset int64) ([]*entities.Report, error)

	// Report generation operations
	GenerateReport(ctx context.Context, id int64, userID int64, userRole string) error
	CancelReport(ctx context.Context, id int64, userID int64, userRole string) error
	DownloadReport(ctx context.Context, id int64, userID int64, userRole string) (string, error)

	// Status operations
	UpdateReportStatus(ctx context.Context, id int64, status entities.ReportStatus, errorMsg string, userID int64, userRole string) error

	// Cleanup operations
	CleanupExpiredReports(ctx context.Context, userID int64, userRole string) (int64, error)
	CleanupOldReports(ctx context.Context, olderThan time.Time, userID int64, userRole string) (int64, error)

	// Statistics
	GetReportStats(ctx context.Context, targetUserID *int64, userID int64, userRole string) (map[string]interface{}, error)

	// Predefined reports
	CreateRequestsReport(ctx context.Context, dateFrom, dateTo *time.Time, format entities.ReportFormat, userID int64, userRole string) (*entities.Report, error)
	CreateOffersReport(ctx context.Context, dateFrom, dateTo *time.Time, format entities.ReportFormat, userID int64, userRole string) (*entities.Report, error)
	CreateRepairsReport(ctx context.Context, dateFrom, dateTo *time.Time, format entities.ReportFormat, userID int64, userRole string) (*entities.Report, error)
	CreateRevenueReport(ctx context.Context, dateFrom, dateTo *time.Time, format entities.ReportFormat, userID int64, userRole string) (*entities.Report, error)
	CreatePerformanceReport(ctx context.Context, dateFrom, dateTo *time.Time, format entities.ReportFormat, userID int64, userRole string) (*entities.Report, error)
}
