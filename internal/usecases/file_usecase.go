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
	fileRepo          entities.FileRepository
	userRepo          entities.UserRepository
	machineRepo       entities.MachineRepository
	requestRepo       entities.RequestRepository
	offerRepo         entities.OfferRepository
	repairHistoryRepo entities.RepairHistoryRepository
	messageRepo       entities.MessageRepository
	storage           FileStorage
	logger            *logger.Logger
}

// NewFileUseCase creates a new file use case
func NewFileUseCase(
	fileRepo entities.FileRepository,
	userRepo entities.UserRepository,
	machineRepo entities.MachineRepository,
	requestRepo entities.RequestRepository,
	offerRepo entities.OfferRepository,
	repairHistoryRepo entities.RepairHistoryRepository,
	messageRepo entities.MessageRepository,
	storage FileStorage,
	logger *logger.Logger,
) FileUseCase {
	return &FileUseCaseImpl{
		fileRepo:          fileRepo,
		userRepo:          userRepo,
		machineRepo:       machineRepo,
		requestRepo:       requestRepo,
		offerRepo:         offerRepo,
		repairHistoryRepo: repairHistoryRepo,
		messageRepo:       messageRepo,
		storage:           storage,
		logger:            logger,
	}
}

func (uc *FileUseCaseImpl) canAccessRequest(ctx context.Context, requestID int64, userID int64, userRole string) (bool, error) {
	if userRole == "admin" {
		return true, nil
	}

	request, err := uc.requestRepo.GetByID(ctx, requestID)
	if err != nil {
		return false, err
	}
	if request == nil {
		return false, nil
	}

	if request.CustomerID == userID {
		return true, nil
	}

	if userRole != "engineer" {
		return false, nil
	}

	if request.Status == entities.RequestStatusPending {
		return true, nil
	}

	offers, err := uc.offerRepo.GetByRequestID(ctx, requestID, 100, 0)
	if err != nil {
		return false, err
	}

	for _, offer := range offers {
		if offer.EngineerID == userID {
			return true, nil
		}
	}

	return false, nil
}

func (uc *FileUseCaseImpl) canAccessOffer(ctx context.Context, offerID int64, userID int64, userRole string) (bool, error) {
	if userRole == "admin" {
		return true, nil
	}

	offer, err := uc.offerRepo.GetByID(ctx, offerID)
	if err != nil {
		return false, err
	}
	if offer == nil {
		return false, nil
	}

	if offer.EngineerID == userID {
		return true, nil
	}

	request, err := uc.requestRepo.GetByID(ctx, offer.RequestID)
	if err != nil {
		return false, err
	}

	return request != nil && request.CustomerID == userID, nil
}

func (uc *FileUseCaseImpl) canAccessRepairHistory(ctx context.Context, repairHistoryID int64, userID int64, userRole string) (bool, error) {
	if userRole == "admin" {
		return true, nil
	}

	repairHistory, err := uc.repairHistoryRepo.GetByID(ctx, repairHistoryID)
	if err != nil {
		return false, err
	}
	if repairHistory == nil {
		return false, nil
	}

	return repairHistory.CustomerID == userID || repairHistory.EngineerID == userID, nil
}

func (uc *FileUseCaseImpl) canAccessMessage(ctx context.Context, messageID int64, userID int64, userRole string) (bool, error) {
	if userRole == "admin" {
		return true, nil
	}

	message, err := uc.messageRepo.GetByID(ctx, messageID)
	if err != nil {
		return false, err
	}
	if message == nil {
		return false, nil
	}

	if message.SenderID == userID {
		return true, nil
	}

	if message.ReceiverID != nil {
		return *message.ReceiverID == userID, nil
	}

	return uc.canAccessRequest(ctx, message.RequestID, userID, userRole)
}

// canAccessFile checks if user can access a file
func (uc *FileUseCaseImpl) canAccessFile(ctx context.Context, file *entities.File, userID int64, userRole string) bool {
	if userRole == "admin" || file.UploaderID == userID {
		return true
	}

	if file.EntityID == nil {
		return file.EntityType == "system" && userRole == "admin"
	}

	switch file.EntityType {
	case "user":
		if *file.EntityID == userID {
			return true
		}

		// Engineers can publish portfolio machine photos that are visible
		// to authenticated users choosing a specialist.
		if file.IsImage() && file.HasTag("public-engineer-portfolio") {
			profileOwner, err := uc.userRepo.GetByID(ctx, *file.EntityID)
			return err == nil && profileOwner != nil && profileOwner.Role == string(entities.RoleEngineer)
		}

		return false
	case "machine":
		machine, err := uc.machineRepo.GetByID(ctx, *file.EntityID)
		if err != nil || machine == nil {
			return false
		}
		return machine.OwnerID == userID
	case "request":
		allowed, err := uc.canAccessRequest(ctx, *file.EntityID, userID, userRole)
		return err == nil && allowed
	case "offer":
		allowed, err := uc.canAccessOffer(ctx, *file.EntityID, userID, userRole)
		return err == nil && allowed
	case "repair_history":
		allowed, err := uc.canAccessRepairHistory(ctx, *file.EntityID, userID, userRole)
		return err == nil && allowed
	case "message":
		allowed, err := uc.canAccessMessage(ctx, *file.EntityID, userID, userRole)
		return err == nil && allowed
	case "system":
		return false
	default:
		return false
	}
}

// canUploadFile checks if user can upload files for an entity
func (uc *FileUseCaseImpl) canUploadFile(ctx context.Context, entityType string, entityID *int64, userID int64, userRole string) bool {
	if userRole == "admin" {
		return true
	}

	if entityID == nil {
		return false
	}

	switch entityType {
	case "user":
		return *entityID == userID
	case "machine":
		machine, err := uc.machineRepo.GetByID(ctx, *entityID)
		return err == nil && machine != nil && machine.OwnerID == userID
	case "request":
		request, err := uc.requestRepo.GetByID(ctx, *entityID)
		return err == nil && request != nil && request.CustomerID == userID
	case "offer":
		offer, err := uc.offerRepo.GetByID(ctx, *entityID)
		return err == nil && offer != nil && offer.EngineerID == userID
	case "repair_history":
		repairHistory, err := uc.repairHistoryRepo.GetByID(ctx, *entityID)
		return err == nil && repairHistory != nil && (repairHistory.EngineerID == userID || repairHistory.CustomerID == userID)
	case "message":
		message, err := uc.messageRepo.GetByID(ctx, *entityID)
		return err == nil && message != nil && message.SenderID == userID
	case "system":
		return false
	default:
		return false
	}
}

func (uc *FileUseCaseImpl) canManageFile(ctx context.Context, file *entities.File, userID int64, userRole string) bool {
	if userRole == "admin" || file.UploaderID == userID {
		return true
	}

	return uc.canUploadFile(ctx, file.EntityType, file.EntityID, userID, userRole)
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
	if !uc.canUploadFile(ctx, entityType, entityID, userID, userRole) {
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
	if !uc.canAccessFile(ctx, file, userID, userRole) {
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
	if !uc.canManageFile(ctx, existingFile, userID, userRole) {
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
	if !uc.canManageFile(ctx, file, userID, userRole) {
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
		if uc.canAccessFile(ctx, file, userID, userRole) {
			accessibleFiles = append(accessibleFiles, file)
		}
	}

	return accessibleFiles, total, nil
}

// GetFilesByEntity gets files for a specific entity
func (uc *FileUseCaseImpl) GetFilesByEntity(ctx context.Context, entityType string, entityID int64, userID int64, userRole string, limit, offset int64) ([]*entities.File, error) {
	// Check if user can access the parent entity before listing files
	switch entityType {
	case "machine":
		if userRole != "admin" {
			machine, err := uc.machineRepo.GetByID(ctx, entityID)
			if err != nil || machine == nil || machine.OwnerID != userID {
				return nil, fmt.Errorf("access denied: user cannot access files for this machine")
			}
		}
	case "request":
		allowed, err := uc.canAccessRequest(ctx, entityID, userID, userRole)
		if err != nil {
			return nil, fmt.Errorf("failed to validate request access: %w", err)
		}
		if !allowed {
			return nil, fmt.Errorf("access denied: user cannot access files for this request")
		}
	case "offer":
		allowed, err := uc.canAccessOffer(ctx, entityID, userID, userRole)
		if err != nil {
			return nil, fmt.Errorf("failed to validate offer access: %w", err)
		}
		if !allowed {
			return nil, fmt.Errorf("access denied: user cannot access files for this offer")
		}
	case "repair_history":
		allowed, err := uc.canAccessRepairHistory(ctx, entityID, userID, userRole)
		if err != nil {
			return nil, fmt.Errorf("failed to validate repair history access: %w", err)
		}
		if !allowed {
			return nil, fmt.Errorf("access denied: user cannot access files for this repair history")
		}
	case "message":
		allowed, err := uc.canAccessMessage(ctx, entityID, userID, userRole)
		if err != nil {
			return nil, fmt.Errorf("failed to validate message access: %w", err)
		}
		if !allowed {
			return nil, fmt.Errorf("access denied: user cannot access files for this message")
		}
	}

	files, err := uc.fileRepo.GetByEntity(ctx, entityType, entityID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get files by entity: %w", err)
	}

	// Filter files based on access permissions
	accessibleFiles := make([]*entities.File, 0, len(files))
	for _, file := range files {
		if uc.canAccessFile(ctx, file, userID, userRole) {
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
		if uc.canAccessFile(ctx, file, userID, userRole) {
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
		if !uc.canAccessFile(ctx, file, userID, userRole) {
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
	if !uc.canManageFile(ctx, file, userID, userRole) {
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
