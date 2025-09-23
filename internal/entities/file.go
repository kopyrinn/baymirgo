package entities

import (
	"context"
	"fmt"
	"mime"
	"path/filepath"
	"strings"
	"time"
)

// FileType represents the type of file
type FileType string

const (
	FileTypeImage    FileType = "image"
	FileTypeDocument FileType = "document"
	FileTypeVideo    FileType = "video"
	FileTypeAudio    FileType = "audio"
	FileTypeArchive  FileType = "archive"
	FileTypeOther    FileType = "other"
)

// ValidFileTypes returns all valid file types
func ValidFileTypes() []FileType {
	return []FileType{
		FileTypeImage,
		FileTypeDocument,
		FileTypeVideo,
		FileTypeAudio,
		FileTypeArchive,
		FileTypeOther,
	}
}

// IsValid checks if the file type is valid
func (ft FileType) IsValid() bool {
	for _, fileType := range ValidFileTypes() {
		if ft == fileType {
			return true
		}
	}
	return false
}

// String returns string representation of file type
func (ft FileType) String() string {
	return string(ft)
}

// FileStatus represents the status of a file
type FileStatus string

const (
	FileStatusUploading FileStatus = "uploading"
	FileStatusActive    FileStatus = "active"
	FileStatusDeleted   FileStatus = "deleted"
	FileStatusCorrupted FileStatus = "corrupted"
)

// ValidFileStatuses returns all valid file statuses
func ValidFileStatuses() []FileStatus {
	return []FileStatus{
		FileStatusUploading,
		FileStatusActive,
		FileStatusDeleted,
		FileStatusCorrupted,
	}
}

// IsValid checks if the file status is valid
func (fs FileStatus) IsValid() bool {
	for _, status := range ValidFileStatuses() {
		if fs == status {
			return true
		}
	}
	return false
}

// String returns string representation of file status
func (fs FileStatus) String() string {
	return string(fs)
}

// File represents a file in the system
type File struct {
	ID           int64      `json:"id" db:"id"`
	OriginalName string     `json:"original_name" db:"original_name"`
	StorageName  string     `json:"storage_name" db:"storage_name"`
	StoragePath  string     `json:"storage_path" db:"storage_path"`
	MimeType     string     `json:"mime_type" db:"mime_type"`
	FileType     FileType   `json:"file_type" db:"file_type"`
	Size         int64      `json:"size" db:"size"`
	Status       FileStatus `json:"status" db:"status"`
	UploaderID   int64      `json:"uploader_id" db:"uploader_id"`
	EntityType   string     `json:"entity_type" db:"entity_type"` // e.g., "machine", "request", "offer", "repair_history"
	EntityID     *int64     `json:"entity_id,omitempty" db:"entity_id"`
	Description  string     `json:"description" db:"description"`
	Tags         []string   `json:"tags" db:"tags"`         // JSON array
	Metadata     string     `json:"metadata" db:"metadata"` // JSON object for additional metadata
	CreatedAt    time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at" db:"updated_at"`

	// Related entities (populated by joins)
	Uploader *User `json:"uploader,omitempty" db:"-"`
}

// FileWithURL represents a file with its access URL
type FileWithURL struct {
	File *File  `json:"file"`
	URL  string `json:"url"`
}

// Validate validates the file data
func (f *File) Validate() error {
	if strings.TrimSpace(f.OriginalName) == "" {
		return fmt.Errorf("original name is required")
	}

	if len(f.OriginalName) > 255 {
		return fmt.Errorf("original name must be at most 255 characters")
	}

	if strings.TrimSpace(f.StorageName) == "" {
		return fmt.Errorf("storage name is required")
	}

	if len(f.StorageName) > 255 {
		return fmt.Errorf("storage name must be at most 255 characters")
	}

	if strings.TrimSpace(f.StoragePath) == "" {
		return fmt.Errorf("storage path is required")
	}

	if len(f.StoragePath) > 500 {
		return fmt.Errorf("storage path must be at most 500 characters")
	}

	if strings.TrimSpace(f.MimeType) == "" {
		return fmt.Errorf("mime type is required")
	}

	if len(f.MimeType) > 100 {
		return fmt.Errorf("mime type must be at most 100 characters")
	}

	if !f.FileType.IsValid() {
		return fmt.Errorf("invalid file type: %s", f.FileType)
	}

	if !f.Status.IsValid() {
		return fmt.Errorf("invalid file status: %s", f.Status)
	}

	if f.Size < 0 {
		return fmt.Errorf("file size cannot be negative")
	}

	if f.Size > 100*1024*1024 { // 100MB limit
		return fmt.Errorf("file size cannot exceed 100MB")
	}

	if f.UploaderID <= 0 {
		return fmt.Errorf("uploader ID is required")
	}

	if strings.TrimSpace(f.EntityType) == "" {
		return fmt.Errorf("entity type is required")
	}

	if len(f.EntityType) > 50 {
		return fmt.Errorf("entity type must be at most 50 characters")
	}

	if len(f.Description) > 1000 {
		return fmt.Errorf("description must be at most 1000 characters")
	}

	if len(f.Tags) > 20 {
		return fmt.Errorf("file can have at most 20 tags")
	}

	// Validate tags
	for _, tag := range f.Tags {
		if strings.TrimSpace(tag) == "" {
			return fmt.Errorf("tag cannot be empty")
		}
		if len(tag) > 50 {
			return fmt.Errorf("tag must be at most 50 characters")
		}
	}

	if len(f.Metadata) > 2000 {
		return fmt.Errorf("metadata must be at most 2000 characters")
	}

	return nil
}

// IsImage checks if the file is an image
func (f *File) IsImage() bool {
	return f.FileType == FileTypeImage
}

// IsDocument checks if the file is a document
func (f *File) IsDocument() bool {
	return f.FileType == FileTypeDocument
}

// IsVideo checks if the file is a video
func (f *File) IsVideo() bool {
	return f.FileType == FileTypeVideo
}

// IsAudio checks if the file is an audio file
func (f *File) IsAudio() bool {
	return f.FileType == FileTypeAudio
}

// IsArchive checks if the file is an archive
func (f *File) IsArchive() bool {
	return f.FileType == FileTypeArchive
}

// IsActive checks if the file is active
func (f *File) IsActive() bool {
	return f.Status == FileStatusActive
}

// IsDeleted checks if the file is deleted
func (f *File) IsDeleted() bool {
	return f.Status == FileStatusDeleted
}

// IsUploading checks if the file is still uploading
func (f *File) IsUploading() bool {
	return f.Status == FileStatusUploading
}

// IsCorrupted checks if the file is corrupted
func (f *File) IsCorrupted() bool {
	return f.Status == FileStatusCorrupted
}

// GetFileExtension returns the file extension
func (f *File) GetFileExtension() string {
	return filepath.Ext(f.OriginalName)
}

// GetSizeInMB returns the file size in megabytes
func (f *File) GetSizeInMB() float64 {
	return float64(f.Size) / (1024 * 1024)
}

// HasTags checks if the file has any tags
func (f *File) HasTags() bool {
	return len(f.Tags) > 0
}

// HasTag checks if the file has a specific tag
func (f *File) HasTag(tag string) bool {
	for _, t := range f.Tags {
		if strings.EqualFold(t, tag) {
			return true
		}
	}
	return false
}

// DetermineFileType determines the file type based on mime type
func DetermineFileType(mimeType string) FileType {
	switch {
	case strings.HasPrefix(mimeType, "image/"):
		return FileTypeImage
	case strings.HasPrefix(mimeType, "video/"):
		return FileTypeVideo
	case strings.HasPrefix(mimeType, "audio/"):
		return FileTypeAudio
	case mimeType == "application/pdf" ||
		strings.HasPrefix(mimeType, "application/msword") ||
		strings.HasPrefix(mimeType, "application/vnd.openxmlformats-officedocument") ||
		strings.HasPrefix(mimeType, "application/vnd.ms-") ||
		mimeType == "text/plain" ||
		mimeType == "text/csv":
		return FileTypeDocument
	case mimeType == "application/zip" ||
		mimeType == "application/x-rar-compressed" ||
		mimeType == "application/x-tar" ||
		mimeType == "application/gzip":
		return FileTypeArchive
	default:
		return FileTypeOther
	}
}

// GetMimeTypeFromExtension gets mime type from file extension
func GetMimeTypeFromExtension(filename string) string {
	ext := filepath.Ext(filename)
	mimeType := mime.TypeByExtension(ext)
	if mimeType == "" {
		return "application/octet-stream"
	}
	return mimeType
}

// FileFilter represents filters for listing files
type FileFilter struct {
	EntityType *string     `json:"entity_type,omitempty"`
	EntityID   *int64      `json:"entity_id,omitempty"`
	UploaderID *int64      `json:"uploader_id,omitempty"`
	FileType   *FileType   `json:"file_type,omitempty"`
	Status     *FileStatus `json:"status,omitempty"`
	MimeType   *string     `json:"mime_type,omitempty"`
	MinSize    *int64      `json:"min_size,omitempty"`
	MaxSize    *int64      `json:"max_size,omitempty"`
	DateFrom   *time.Time  `json:"date_from,omitempty"`
	DateTo     *time.Time  `json:"date_to,omitempty"`
	Tags       []string    `json:"tags,omitempty"`
	Search     string      `json:"search,omitempty"` // Search in original_name, description
	Limit      int64       `json:"limit,omitempty"`
	Offset     int64       `json:"offset,omitempty"`
}

// FileRepository defines the interface for file data operations
type FileRepository interface {
	// Basic CRUD operations
	Create(ctx context.Context, file *File) (*File, error)
	GetByID(ctx context.Context, id int64) (*File, error)
	Update(ctx context.Context, file *File) (*File, error)
	Delete(ctx context.Context, id int64) error

	// List and search operations
	List(ctx context.Context, filter FileFilter) ([]*File, error)
	Count(ctx context.Context, filter FileFilter) (int64, error)

	// Specific queries
	GetByStorageName(ctx context.Context, storageName string) (*File, error)
	GetByStoragePaths(ctx context.Context, storagePaths []string) ([]*File, error)
	GetByEntity(ctx context.Context, entityType string, entityID int64, limit, offset int64) ([]*File, error)
	GetByUploader(ctx context.Context, uploaderID int64, limit, offset int64) ([]*File, error)
	GetByTags(ctx context.Context, tags []string, limit, offset int64) ([]*File, error)

	// Status operations
	UpdateStatus(ctx context.Context, id int64, status FileStatus) error
	GetByStatus(ctx context.Context, status FileStatus, limit, offset int64) ([]*File, error)

	// Statistics
	GetFileStats(ctx context.Context, uploaderID *int64, entityType *string) (map[string]interface{}, error)
	GetStorageUsage(ctx context.Context, uploaderID *int64) (map[string]int64, error)
}
