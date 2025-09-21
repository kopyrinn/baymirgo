package entities

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// ReportType represents the type of report
type ReportType string

const (
	ReportTypeRequests      ReportType = "requests"
	ReportTypeOffers        ReportType = "offers"
	ReportTypeRepairs       ReportType = "repairs"
	ReportTypeMachines      ReportType = "machines"
	ReportTypeUsers         ReportType = "users"
	ReportTypeRevenue       ReportType = "revenue"
	ReportTypePerformance   ReportType = "performance"
	ReportTypeCustom        ReportType = "custom"
)

// ValidReportTypes returns all valid report types
func ValidReportTypes() []ReportType {
	return []ReportType{
		ReportTypeRequests,
		ReportTypeOffers,
		ReportTypeRepairs,
		ReportTypeMachines,
		ReportTypeUsers,
		ReportTypeRevenue,
		ReportTypePerformance,
		ReportTypeCustom,
	}
}

// IsValid checks if the report type is valid
func (rt ReportType) IsValid() bool {
	for _, reportType := range ValidReportTypes() {
		if rt == reportType {
			return true
		}
	}
	return false
}

// String returns string representation of report type
func (rt ReportType) String() string {
	return string(rt)
}

// ReportStatus represents the status of a report
type ReportStatus string

const (
	ReportStatusPending    ReportStatus = "pending"
	ReportStatusProcessing ReportStatus = "processing"
	ReportStatusCompleted  ReportStatus = "completed"
	ReportStatusFailed     ReportStatus = "failed"
	ReportStatusCancelled  ReportStatus = "cancelled"
)

// ValidReportStatuses returns all valid report statuses
func ValidReportStatuses() []ReportStatus {
	return []ReportStatus{
		ReportStatusPending,
		ReportStatusProcessing,
		ReportStatusCompleted,
		ReportStatusFailed,
		ReportStatusCancelled,
	}
}

// IsValid checks if the report status is valid
func (rs ReportStatus) IsValid() bool {
	for _, status := range ValidReportStatuses() {
		if rs == status {
			return true
		}
	}
	return false
}

// String returns string representation of report status
func (rs ReportStatus) String() string {
	return string(rs)
}

// ReportFormat represents the format of a report
type ReportFormat string

const (
	ReportFormatJSON ReportFormat = "json"
	ReportFormatCSV  ReportFormat = "csv"
	ReportFormatPDF  ReportFormat = "pdf"
	ReportFormatXLSX ReportFormat = "xlsx"
)

// ValidReportFormats returns all valid report formats
func ValidReportFormats() []ReportFormat {
	return []ReportFormat{
		ReportFormatJSON,
		ReportFormatCSV,
		ReportFormatPDF,
		ReportFormatXLSX,
	}
}

// IsValid checks if the report format is valid
func (rf ReportFormat) IsValid() bool {
	for _, format := range ValidReportFormats() {
		if rf == format {
			return true
		}
	}
	return false
}

// String returns string representation of report format
func (rf ReportFormat) String() string {
	return string(rf)
}

// Report represents a report in the system
type Report struct {
	ID          int64        `json:"id" db:"id"`
	Name        string       `json:"name" db:"name"`
	Description string       `json:"description" db:"description"`
	Type        ReportType   `json:"type" db:"type"`
	Status      ReportStatus `json:"status" db:"status"`
	Format      ReportFormat `json:"format" db:"format"`
	CreatedBy   int64        `json:"created_by" db:"created_by"`
	Parameters  string       `json:"parameters" db:"parameters"` // JSON object for report parameters
	Query       string       `json:"query" db:"query"`           // SQL query or query identifier
	FilePath    string       `json:"file_path" db:"file_path"`   // Path to generated report file
	FileSize    int64        `json:"file_size" db:"file_size"`   // Size of generated file in bytes
	RecordCount int64        `json:"record_count" db:"record_count"` // Number of records in report
	StartedAt   *time.Time   `json:"started_at,omitempty" db:"started_at"`
	CompletedAt *time.Time   `json:"completed_at,omitempty" db:"completed_at"`
	ErrorMsg    string       `json:"error_msg" db:"error_msg"`
	ExpiresAt   *time.Time   `json:"expires_at,omitempty" db:"expires_at"`
	CreatedAt   time.Time    `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at" db:"updated_at"`
	
	// Related entities (populated by joins)
	Creator *User `json:"creator,omitempty" db:"-"`
}

// Validate validates the report data
func (r *Report) Validate() error {
	if strings.TrimSpace(r.Name) == "" {
		return fmt.Errorf("name is required")
	}
	
	if len(r.Name) > 200 {
		return fmt.Errorf("name must be at most 200 characters")
	}
	
	if len(r.Description) > 1000 {
		return fmt.Errorf("description must be at most 1000 characters")
	}
	
	if !r.Type.IsValid() {
		return fmt.Errorf("invalid report type: %s", r.Type)
	}
	
	if !r.Status.IsValid() {
		return fmt.Errorf("invalid report status: %s", r.Status)
	}
	
	if !r.Format.IsValid() {
		return fmt.Errorf("invalid report format: %s", r.Format)
	}
	
	if r.CreatedBy <= 0 {
		return fmt.Errorf("created by user ID is required")
	}
	
	if len(r.Parameters) > 5000 {
		return fmt.Errorf("parameters must be at most 5000 characters")
	}
	
	if len(r.Query) > 10000 {
		return fmt.Errorf("query must be at most 10000 characters")
	}
	
	if len(r.FilePath) > 500 {
		return fmt.Errorf("file path must be at most 500 characters")
	}
	
	if r.FileSize < 0 {
		return fmt.Errorf("file size cannot be negative")
	}
	
	if r.RecordCount < 0 {
		return fmt.Errorf("record count cannot be negative")
	}
	
	if len(r.ErrorMsg) > 2000 {
		return fmt.Errorf("error message must be at most 2000 characters")
	}
	
	// Validate expiration date
	if r.ExpiresAt != nil && r.ExpiresAt.Before(time.Now()) {
		return fmt.Errorf("expiration date cannot be in the past")
	}
	
	return nil
}

// IsPending checks if the report is pending
func (r *Report) IsPending() bool {
	return r.Status == ReportStatusPending
}

// IsProcessing checks if the report is processing
func (r *Report) IsProcessing() bool {
	return r.Status == ReportStatusProcessing
}

// IsCompleted checks if the report is completed
func (r *Report) IsCompleted() bool {
	return r.Status == ReportStatusCompleted
}

// IsFailed checks if the report failed
func (r *Report) IsFailed() bool {
	return r.Status == ReportStatusFailed
}

// IsCancelled checks if the report was cancelled
func (r *Report) IsCancelled() bool {
	return r.Status == ReportStatusCancelled
}

// IsExpired checks if the report is expired
func (r *Report) IsExpired() bool {
	return r.ExpiresAt != nil && r.ExpiresAt.Before(time.Now())
}

// CanDownload checks if the report can be downloaded
func (r *Report) CanDownload() bool {
	return r.IsCompleted() && !r.IsExpired() && r.FilePath != ""
}

// GetDuration returns the duration of report generation
func (r *Report) GetDuration() *time.Duration {
	if r.StartedAt != nil && r.CompletedAt != nil {
		duration := r.CompletedAt.Sub(*r.StartedAt)
		return &duration
	}
	return nil
}

// MarkAsStarted marks the report as started processing
func (r *Report) MarkAsStarted() {
	r.Status = ReportStatusProcessing
	now := time.Now()
	r.StartedAt = &now
	r.UpdatedAt = now
}

// MarkAsCompleted marks the report as completed
func (r *Report) MarkAsCompleted(filePath string, fileSize, recordCount int64) {
	r.Status = ReportStatusCompleted
	r.FilePath = filePath
	r.FileSize = fileSize
	r.RecordCount = recordCount
	now := time.Now()
	r.CompletedAt = &now
	r.UpdatedAt = now
	r.ErrorMsg = ""
}

// MarkAsFailed marks the report as failed
func (r *Report) MarkAsFailed(errorMsg string) {
	r.Status = ReportStatusFailed
	r.ErrorMsg = errorMsg
	r.UpdatedAt = time.Now()
}

// MarkAsCancelled marks the report as cancelled
func (r *Report) MarkAsCancelled() {
	r.Status = ReportStatusCancelled
	r.UpdatedAt = time.Now()
}

// GetTimeAgo returns a human-readable time ago string
func (r *Report) GetTimeAgo() string {
	now := time.Now()
	diff := now.Sub(r.CreatedAt)
	
	if diff < time.Minute {
		return "just now"
	} else if diff < time.Hour {
		minutes := int(diff.Minutes())
		if minutes == 1 {
			return "1 minute ago"
		}
		return fmt.Sprintf("%d minutes ago", minutes)
	} else if diff < 24*time.Hour {
		hours := int(diff.Hours())
		if hours == 1 {
			return "1 hour ago"
		}
		return fmt.Sprintf("%d hours ago", hours)
	} else {
		days := int(diff.Hours() / 24)
		if days == 1 {
			return "1 day ago"
		}
		return fmt.Sprintf("%d days ago", days)
	}
}

// ReportFilter represents filters for listing reports
type ReportFilter struct {
	CreatedBy *int64        `json:"created_by,omitempty"`
	Type      *ReportType   `json:"type,omitempty"`
	Status    *ReportStatus `json:"status,omitempty"`
	Format    *ReportFormat `json:"format,omitempty"`
	DateFrom  *time.Time    `json:"date_from,omitempty"`
	DateTo    *time.Time    `json:"date_to,omitempty"`
	Search    string        `json:"search,omitempty"` // Search in name, description
	Limit     int64         `json:"limit,omitempty"`
	Offset    int64         `json:"offset,omitempty"`
}

// ReportRepository defines the interface for report data operations
type ReportRepository interface {
	// Basic CRUD operations
	Create(ctx context.Context, report *Report) (*Report, error)
	GetByID(ctx context.Context, id int64) (*Report, error)
	Update(ctx context.Context, report *Report) (*Report, error)
	Delete(ctx context.Context, id int64) error
	
	// List and search operations
	List(ctx context.Context, filter ReportFilter) ([]*Report, error)
	Count(ctx context.Context, filter ReportFilter) (int64, error)
	
	// User-specific operations
	GetByUser(ctx context.Context, userID int64, limit, offset int64) ([]*Report, error)
	GetPendingReports(ctx context.Context, limit int64) ([]*Report, error)
	
	// Status operations
	UpdateStatus(ctx context.Context, id int64, status ReportStatus, errorMsg string) error
	MarkAsStarted(ctx context.Context, id int64) error
	MarkAsCompleted(ctx context.Context, id int64, filePath string, fileSize, recordCount int64) error
	MarkAsFailed(ctx context.Context, id int64, errorMsg string) error
	
	// Cleanup operations
	DeleteExpired(ctx context.Context) (int64, error)
	DeleteOldReports(ctx context.Context, olderThan time.Time) (int64, error)
	
	// Statistics
	GetReportStats(ctx context.Context, userID *int64) (map[string]interface{}, error)
}
