package usecases

import (
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"path/filepath"
	"time"

	"github.com/Olzzhas/baimir-go/internal/entities"
	"github.com/Olzzhas/baimir-go/pkg/logger"
	"github.com/google/uuid"
)

// FileStorage defines the interface for file storage operations
type FileStorage interface {
	Upload(ctx context.Context, file io.Reader, filename string, contentType string) (string, error)
	Download(ctx context.Context, filename string) (io.ReadCloser, error)
	Delete(ctx context.Context, filename string) error
	GetURL(ctx context.Context, filename string) (string, error)
	Exists(ctx context.Context, filename string) (bool, error)
}

// FileUseCaseImpl implements FileUseCase
type FileUseCaseImpl struct {
	fileRepo entities.FileRepository
	userRepo entities.UserRepository
	storage  FileStorage
	logger   *logger.Logger
}

// NewFileUseCase creates a new file use case
func NewFileUseCase(fileRepo entities.FileRepository, userRepo entities.UserRepository, storage FileStorage, logger *logger.Logger) FileUseCase {
	return &FileUseCaseImpl{
		fileRepo: fileRepo,
		userRepo: userRepo,
		storage:  storage,
		logger:   logger,
	}
}

// canAccessFile checks if user can access a file
func (uc *FileUseCaseImpl) canAccessFile(file *entities.File, userID int64, userRole string) bool {
	// Admin can access all files
	if userRole == "admin" {
		return true
	}

	// Users can access their own uploaded files
	if file.UploaderID == userID {
		return true
	}

	// For entity-related files, check if user has access to the entity
	// This is a simplified check - in a real system, you'd check entity-specific permissions
	switch file.EntityType {
	case "user":
		// Users can access their own profile files
		return file.EntityID != nil && *file.EntityID == userID
	case "machine", "request", "offer", "repair_history":
		// For now, allow access to all authenticated users
		// In a real system, you'd check if user is involved in the entity
		return true
	case "system":
		// System files are accessible to all authenticated users
		return true
	default:
		return false
	}
}

// canUploadFile checks if user can upload files for an entity
func (uc *FileUseCaseImpl) canUploadFile(entityType string, entityID *int64, userID int64, userRole string) bool {
	// Admin can upload files anywhere
	if userRole == "admin" {
		return true
	}

	switch entityType {
	case "user":
		// Users can upload files to their own profile
		return entityID != nil && *entityID == userID
	case "machine", "request", "offer", "repair_history", "message":
		// For now, allow all authenticated users to upload files
		// In a real system, you'd check entity-specific permissions
		return true
	case "system":
		// Only admins can upload system files
		return userRole == "admin"
	default:
		return false
	}
}

// generateStorageName generates a unique storage name for the file
func (uc *FileUseCaseImpl) generateStorageName(originalName string) string {
	ext := filepath.Ext(originalName)
	uuid := uuid.New().String()
	return fmt.Sprintf("%s%s", uuid, ext)
}

// generateStoragePath generates the storage path based on entity type and date
func (uc *FileUseCaseImpl) generateStoragePath(entityType string, entityID *int64) string {
	now := time.Now()
	year := now.Format("2006")
	month := now.Format("01")
	day := now.Format("02")

	if entityID != nil {
		return fmt.Sprintf("%s/%s/%s/%s/%d", entityType, year, month, day, *entityID)
	}
	return fmt.Sprintf("%s/%s/%s/%s", entityType, year, month, day)
}

// UploadFile uploads a new file
func (uc *FileUseCaseImpl) UploadFile(ctx context.Context, fileHeader *multipart.FileHeader, entityType string, entityID *int64, description string, tags []string, userID int64, userRole string) (*entities.File, error) {
	// Check permissions
	if !uc.canUploadFile(entityType, entityID, userID, userRole) {
		return nil, fmt.Errorf("access denied: user cannot upload files for this entity")
	}

	// Validate file size
	if fileHeader.Size > 100*1024*1024 { // 100MB limit
		return nil, fmt.Errorf("file size exceeds 100MB limit")
	}

	if fileHeader.Size <= 0 {
		return nil, fmt.Errorf("file is empty")
	}

	// Open the uploaded file
	src, err := fileHeader.Open()
	if err != nil {
		return nil, fmt.Errorf("failed to open uploaded file: %w", err)
	}
	defer src.Close()

	// Generate storage name and path
	storageName := uc.generateStorageName(fileHeader.Filename)
	storagePath := uc.generateStoragePath(entityType, entityID)
	fullStoragePath := fmt.Sprintf("%s/%s", storagePath, storageName)

	// Determine mime type and file type
	mimeType := entities.GetMimeTypeFromExtension(fileHeader.Filename)
	if fileHeader.Header.Get("Content-Type") != "" {
		mimeType = fileHeader.Header.Get("Content-Type")
	}
	fileType := entities.DetermineFileType(mimeType)

	// Create file entity
	file := &entities.File{
		OriginalName: fileHeader.Filename,
		StorageName:  storageName,
		StoragePath:  fullStoragePath,
		MimeType:     mimeType,
		FileType:     fileType,
		Size:         fileHeader.Size,
		Status:       entities.FileStatusUploading,
		UploaderID:   userID,
		EntityType:   entityType,
		EntityID:     entityID,
		Description:  description,
		Tags:         tags,
		Metadata:     "{}",
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	// Validate file entity
	if err := file.Validate(); err != nil {
		return nil, fmt.Errorf("file validation failed: %w", err)
	}

	// Upload file to storage
	_, err = uc.storage.Upload(ctx, src, fullStoragePath, mimeType)
	if err != nil {
		return nil, fmt.Errorf("failed to upload file to storage: %w", err)
	}

	// Save file record to database
	createdFile, err := uc.fileRepo.Create(ctx, file)
	if err != nil {
		// Try to clean up uploaded file
		_ = uc.storage.Delete(ctx, fullStoragePath)
		return nil, fmt.Errorf("failed to save file record: %w", err)
	}

	// Update status to active
	err = uc.fileRepo.UpdateStatus(ctx, createdFile.ID, entities.FileStatusActive)
	if err != nil {
		uc.logger.Warnf("Failed to update file status to active: %v", err)
	} else {
		createdFile.Status = entities.FileStatusActive
	}

	uc.logger.Infof("File uploaded successfully: ID=%d, Name=%s, Size=%d, UploaderID=%d",
		createdFile.ID, createdFile.OriginalName, createdFile.Size, createdFile.UploaderID)

	return createdFile, nil
}

// GetFile retrieves a file by ID
func (uc *FileUseCaseImpl) GetFile(ctx context.Context, id int64, userID int64, userRole string) (*entities.File, error) {
	file, err := uc.fileRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get file: %w", err)
	}

	if file == nil {
		return nil, fmt.Errorf("file not found")
	}

	// Check permissions
	if !uc.canAccessFile(file, userID, userRole) {
		return nil, fmt.Errorf("access denied: user cannot access this file")
	}

	return file, nil
}

// UpdateFile updates an existing file
func (uc *FileUseCaseImpl) UpdateFile(ctx context.Context, file *entities.File, userID int64, userRole string) (*entities.File, error) {
	// Get existing file
	existingFile, err := uc.fileRepo.GetByID(ctx, file.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get existing file: %w", err)
	}

	if existingFile == nil {
		return nil, fmt.Errorf("file not found")
	}

	// Check permissions
	if !uc.canAccessFile(existingFile, userID, userRole) {
		return nil, fmt.Errorf("access denied: user cannot update this file")
	}

	// Only allow updating certain fields
	existingFile.Description = file.Description
	existingFile.Tags = file.Tags
	existingFile.Metadata = file.Metadata
	existingFile.UpdatedAt = time.Now()

	// Validate updated file
	if err := existingFile.Validate(); err != nil {
		return nil, fmt.Errorf("file validation failed: %w", err)
	}

	// Update file record
	updatedFile, err := uc.fileRepo.Update(ctx, existingFile)
	if err != nil {
		return nil, fmt.Errorf("failed to update file: %w", err)
	}

	uc.logger.Infof("File updated successfully: ID=%d", updatedFile.ID)
	return updatedFile, nil
}

// DeleteFile deletes a file
func (uc *FileUseCaseImpl) DeleteFile(ctx context.Context, id int64, userID int64, userRole string) error {
	// Get existing file
	file, err := uc.fileRepo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get file: %w", err)
	}

	if file == nil {
		return fmt.Errorf("file not found")
	}

	// Check permissions
	if !uc.canAccessFile(file, userID, userRole) {
		return fmt.Errorf("access denied: user cannot delete this file")
	}

	// Mark file as deleted instead of hard delete
	err = uc.fileRepo.UpdateStatus(ctx, id, entities.FileStatusDeleted)
	if err != nil {
		return fmt.Errorf("failed to mark file as deleted: %w", err)
	}

	// Optionally delete from storage (commented out for safety)
	// err = uc.storage.Delete(ctx, file.StoragePath)
	// if err != nil {
	//     uc.logger.Warnf("Failed to delete file from storage: %v", err)
	// }

	uc.logger.Infof("File marked as deleted: ID=%d", id)
	return nil
}

// DownloadFile downloads a file
func (uc *FileUseCaseImpl) DownloadFile(ctx context.Context, id int64, userID int64, userRole string) (io.ReadCloser, *entities.File, error) {
	// Get file
	file, err := uc.GetFile(ctx, id, userID, userRole)
	if err != nil {
		return nil, nil, err
	}

	// Check if file is active
	if !file.IsActive() {
		return nil, nil, fmt.Errorf("file is not available for download")
	}

	// Download from storage
	reader, err := uc.storage.Download(ctx, file.StoragePath)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to download file from storage: %w", err)
	}

	return reader, file, nil
}

// GetFileURL gets a URL for accessing the file
func (uc *FileUseCaseImpl) GetFileURL(ctx context.Context, id int64, userID int64, userRole string) (string, *entities.File, error) {
	// Get file
	file, err := uc.GetFile(ctx, id, userID, userRole)
	if err != nil {
		return "", nil, err
	}

	// Check if file is active
	if !file.IsActive() {
		return "", nil, fmt.Errorf("file is not available")
	}

	// Get URL from storage
	url, err := uc.storage.GetURL(ctx, file.StoragePath)
	if err != nil {
		return "", nil, fmt.Errorf("failed to get file URL: %w", err)
	}

	return url, file, nil
}

// ListFiles lists files with filtering and pagination
func (uc *FileUseCaseImpl) ListFiles(ctx context.Context, filter entities.FileFilter, userID int64, userRole string) ([]*entities.File, int64, error) {
	// Apply role-based filtering
	if userRole != "admin" {
		// Non-admin users can only see their own files or files they have access to
		if filter.UploaderID == nil {
			filter.UploaderID = &userID
		} else if *filter.UploaderID != userID {
			return nil, 0, fmt.Errorf("access denied: user cannot list other users' files")
		}
	}

	// Get files
	files, err := uc.fileRepo.List(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list files: %w", err)
	}

	// Get total count
	total, err := uc.fileRepo.Count(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count files: %w", err)
	}

	// Filter files based on access permissions
	accessibleFiles := make([]*entities.File, 0, len(files))
	for _, file := range files {
		if uc.canAccessFile(file, userID, userRole) {
			accessibleFiles = append(accessibleFiles, file)
		}
	}

	return accessibleFiles, total, nil
}

// GetFilesByEntity gets files for a specific entity
func (uc *FileUseCaseImpl) GetFilesByEntity(ctx context.Context, entityType string, entityID int64, userID int64, userRole string, limit, offset int64) ([]*entities.File, error) {
	// Check if user can access files for this entity
	if userRole != "admin" {
		// For now, allow access to all entity files for authenticated users
		// In a real system, you'd check entity-specific permissions
	}

	files, err := uc.fileRepo.GetByEntity(ctx, entityType, entityID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get files by entity: %w", err)
	}

	// Filter files based on access permissions
	accessibleFiles := make([]*entities.File, 0, len(files))
	for _, file := range files {
		if uc.canAccessFile(file, userID, userRole) {
			accessibleFiles = append(accessibleFiles, file)
		}
	}

	return accessibleFiles, nil
}

// GetFilesByUploader gets files uploaded by a specific user
func (uc *FileUseCaseImpl) GetFilesByUploader(ctx context.Context, uploaderID int64, userID int64, userRole string, limit, offset int64) ([]*entities.File, error) {
	// Check permissions
	if userRole != "admin" && uploaderID != userID {
		return nil, fmt.Errorf("access denied: user cannot access other users' files")
	}

	files, err := uc.fileRepo.GetByUploader(ctx, uploaderID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get files by uploader: %w", err)
	}

	return files, nil
}

// GetFilesByTags gets files that have any of the specified tags
func (uc *FileUseCaseImpl) GetFilesByTags(ctx context.Context, tags []string, userID int64, userRole string, limit, offset int64) ([]*entities.File, error) {
	files, err := uc.fileRepo.GetByTags(ctx, tags, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get files by tags: %w", err)
	}

	// Filter files based on access permissions
	accessibleFiles := make([]*entities.File, 0, len(files))
	for _, file := range files {
		if uc.canAccessFile(file, userID, userRole) {
			accessibleFiles = append(accessibleFiles, file)
		}
	}

	return accessibleFiles, nil
}

// GetFilesByStoragePaths retrieves files by their storage paths and returns them with URLs
func (uc *FileUseCaseImpl) GetFilesByStoragePaths(ctx context.Context, storagePaths []string, userID int64, userRole string) ([]*entities.FileWithURL, error) {
	if len(storagePaths) == 0 {
		return []*entities.FileWithURL{}, nil
	}

	// Get files from repository
	files, err := uc.fileRepo.GetByStoragePaths(ctx, storagePaths)
	if err != nil {
		return nil, fmt.Errorf("failed to get files by storage paths: %w", err)
	}

	// Filter files based on access permissions and generate URLs
	result := make([]*entities.FileWithURL, 0, len(files))
	for _, file := range files {
		if file == nil {
			continue
		}

		// Check permissions
		if !uc.canAccessFile(file, userID, userRole) {
			uc.logger.Warnf("User %d does not have access to file %d", userID, file.ID)
			continue
		}

		// Check if file is active
		if !file.IsActive() {
			uc.logger.Warnf("File %d is not active, skipping", file.ID)
			continue
		}

		// Generate URL for the file
		url, err := uc.storage.GetURL(ctx, file.StoragePath)
		if err != nil {
			uc.logger.Warnf("Failed to generate URL for file %d: %v", file.ID, err)
			continue
		}

		result = append(result, &entities.FileWithURL{
			File: file,
			URL:  url,
		})
	}

	return result, nil
}

// UpdateFileStatus updates the status of a file
func (uc *FileUseCaseImpl) UpdateFileStatus(ctx context.Context, id int64, status entities.FileStatus, userID int64, userRole string) error {
	// Get existing file
	file, err := uc.fileRepo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get file: %w", err)
	}

	if file == nil {
		return fmt.Errorf("file not found")
	}

	// Check permissions
	if !uc.canAccessFile(file, userID, userRole) {
		return fmt.Errorf("access denied: user cannot update this file")
	}

	// Update status
	err = uc.fileRepo.UpdateStatus(ctx, id, status)
	if err != nil {
		return fmt.Errorf("failed to update file status: %w", err)
	}

	uc.logger.Infof("File status updated: ID=%d, Status=%s", id, status)
	return nil
}

// GetFileStats gets file statistics
func (uc *FileUseCaseImpl) GetFileStats(ctx context.Context, uploaderID *int64, entityType *string, userID int64, userRole string) (map[string]interface{}, error) {
	// Check permissions
	if userRole != "admin" {
		if uploaderID == nil {
			uploaderID = &userID
		} else if *uploaderID != userID {
			return nil, fmt.Errorf("access denied: user cannot access other users' statistics")
		}
	}

	stats, err := uc.fileRepo.GetFileStats(ctx, uploaderID, entityType)
	if err != nil {
		return nil, fmt.Errorf("failed to get file stats: %w", err)
	}

	return stats, nil
}

// GetStorageUsage gets storage usage statistics
func (uc *FileUseCaseImpl) GetStorageUsage(ctx context.Context, uploaderID *int64, userID int64, userRole string) (map[string]int64, error) {
	// Check permissions
	if userRole != "admin" {
		if uploaderID == nil {
			uploaderID = &userID
		} else if *uploaderID != userID {
			return nil, fmt.Errorf("access denied: user cannot access other users' storage usage")
		}
	}

	usage, err := uc.fileRepo.GetStorageUsage(ctx, uploaderID)
	if err != nil {
		return nil, fmt.Errorf("failed to get storage usage: %w", err)
	}

	return usage, nil
}
