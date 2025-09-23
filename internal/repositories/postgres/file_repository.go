package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/Olzzhas/baimir-go/internal/entities"
	"github.com/Olzzhas/baimir-go/pkg/logger"
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
)

// fileDB represents file data structure for database operations
type fileDB struct {
	ID           int64  `db:"id"`
	OriginalName string `db:"original_name"`
	StorageName  string `db:"storage_name"`
	StoragePath  string `db:"storage_path"`
	MimeType     string `db:"mime_type"`
	FileType     string `db:"file_type"`
	Size         int64  `db:"size"`
	Status       string `db:"status"`
	UploaderID   int64  `db:"uploader_id"`
	EntityType   string `db:"entity_type"`
	EntityID     *int64 `db:"entity_id"`
	Description  string `db:"description"`
	Tags         string `db:"tags"` // JSON string
	Metadata     string `db:"metadata"`
	CreatedAt    string `db:"created_at"`
	UpdatedAt    string `db:"updated_at"`
}

// FileRepository implements entities.FileRepository for PostgreSQL
type FileRepository struct {
	db     *sqlx.DB
	logger *logger.Logger
}

// NewFileRepository creates a new PostgreSQL file repository
func NewFileRepository(db *sqlx.DB, logger *logger.Logger) *FileRepository {
	return &FileRepository{
		db:     db,
		logger: logger,
	}
}

// convertToEntity converts fileDB to entities.File
func (r *FileRepository) convertToEntity(dbFile *fileDB) (*entities.File, error) {
	var tags []string
	if dbFile.Tags != "" {
		if err := json.Unmarshal([]byte(dbFile.Tags), &tags); err != nil {
			r.logger.Warnf("Failed to unmarshal tags for file %d: %v", dbFile.ID, err)
			tags = []string{} // Default to empty array
		}
	}

	// Parse timestamps
	createdAt, _ := time.Parse(time.RFC3339, dbFile.CreatedAt)
	updatedAt, _ := time.Parse(time.RFC3339, dbFile.UpdatedAt)

	return &entities.File{
		ID:           dbFile.ID,
		OriginalName: dbFile.OriginalName,
		StorageName:  dbFile.StorageName,
		StoragePath:  dbFile.StoragePath,
		MimeType:     dbFile.MimeType,
		FileType:     entities.FileType(dbFile.FileType),
		Size:         dbFile.Size,
		Status:       entities.FileStatus(dbFile.Status),
		UploaderID:   dbFile.UploaderID,
		EntityType:   dbFile.EntityType,
		EntityID:     dbFile.EntityID,
		Description:  dbFile.Description,
		Tags:         tags,
		Metadata:     dbFile.Metadata,
		CreatedAt:    createdAt,
		UpdatedAt:    updatedAt,
	}, nil
}

// Create creates a new file record
func (r *FileRepository) Create(ctx context.Context, file *entities.File) (*entities.File, error) {
	query := `
		INSERT INTO files (
			original_name, storage_name, storage_path, mime_type, file_type, size,
			status, uploader_id, entity_type, entity_id, description, tags,
			metadata, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
		RETURNING id, created_at, updated_at`

	var createdFile entities.File = *file

	// Convert tags to JSON
	tagsJSON, err := json.Marshal(file.Tags)
	if err != nil {
		r.logger.Errorf("Failed to marshal tags: %v", err)
		return nil, fmt.Errorf("failed to marshal tags: %w", err)
	}

	err = r.db.QueryRowContext(ctx, query,
		file.OriginalName, file.StorageName, file.StoragePath, file.MimeType,
		string(file.FileType), file.Size, string(file.Status), file.UploaderID,
		file.EntityType, file.EntityID, file.Description, string(tagsJSON),
		file.Metadata, file.CreatedAt.Format(time.RFC3339), file.UpdatedAt.Format(time.RFC3339),
	).Scan(&createdFile.ID, &createdFile.CreatedAt, &createdFile.UpdatedAt)

	if err != nil {
		r.logger.Errorf("Failed to create file: %v", err)
		return nil, fmt.Errorf("failed to create file: %w", err)
	}

	r.logger.Infof("File created successfully: ID=%d, Name=%s, UploaderID=%d",
		createdFile.ID, createdFile.OriginalName, createdFile.UploaderID)
	return &createdFile, nil
}

// GetByID retrieves a file record by ID
func (r *FileRepository) GetByID(ctx context.Context, id int64) (*entities.File, error) {
	query := `
		SELECT id, original_name, storage_name, storage_path, mime_type, file_type,
		       size, status, uploader_id, entity_type, entity_id, description,
		       tags, metadata, created_at, updated_at
		FROM files 
		WHERE id = $1`

	var dbFile fileDB
	err := r.db.GetContext(ctx, &dbFile, query, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		r.logger.Errorf("Failed to get file by ID %d: %v", id, err)
		return nil, fmt.Errorf("failed to get file by ID: %w", err)
	}

	return r.convertToEntity(&dbFile)
}

// GetByStoragePaths retrieves file records by multiple storage paths
func (r *FileRepository) GetByStoragePaths(ctx context.Context, storagePaths []string) ([]*entities.File, error) {
	if len(storagePaths) == 0 {
		return []*entities.File{}, nil
	}

	// Build query with IN clause
	query := `
		SELECT id, original_name, storage_name, storage_path, mime_type, file_type,
		       size, status, uploader_id, entity_type, entity_id, description,
		       tags, metadata, created_at, updated_at
		FROM files
		WHERE storage_path = ANY($1)
		ORDER BY created_at DESC`

	var dbFiles []fileDB
	err := r.db.SelectContext(ctx, &dbFiles, query, pq.Array(storagePaths))
	if err != nil {
		r.logger.Errorf("Failed to get files by storage paths: %v", err)
		return nil, fmt.Errorf("failed to get files by storage paths: %w", err)
	}

	files := make([]*entities.File, len(dbFiles))
	for i, dbFile := range dbFiles {
		file, err := r.convertToEntity(&dbFile)
		if err != nil {
			r.logger.Warnf("Failed to convert file %d: %v", dbFile.ID, err)
			continue
		}
		files[i] = file
	}

	return files, nil
}

// Update updates an existing file record
func (r *FileRepository) Update(ctx context.Context, file *entities.File) (*entities.File, error) {
	query := `
		UPDATE files 
		SET original_name = $2, storage_name = $3, storage_path = $4, mime_type = $5,
		    file_type = $6, size = $7, status = $8, uploader_id = $9, entity_type = $10,
		    entity_id = $11, description = $12, tags = $13, metadata = $14, updated_at = $15
		WHERE id = $1
		RETURNING created_at, updated_at`

	// Convert tags to JSON
	tagsJSON, err := json.Marshal(file.Tags)
	if err != nil {
		r.logger.Errorf("Failed to marshal tags: %v", err)
		return nil, fmt.Errorf("failed to marshal tags: %w", err)
	}

	err = r.db.QueryRowContext(ctx, query,
		file.ID, file.OriginalName, file.StorageName, file.StoragePath, file.MimeType,
		string(file.FileType), file.Size, string(file.Status), file.UploaderID,
		file.EntityType, file.EntityID, file.Description, string(tagsJSON),
		file.Metadata, file.UpdatedAt.Format(time.RFC3339),
	).Scan(&file.CreatedAt, &file.UpdatedAt)

	if err != nil {
		r.logger.Errorf("Failed to update file %d: %v", file.ID, err)
		return nil, fmt.Errorf("failed to update file: %w", err)
	}

	r.logger.Infof("File updated successfully: ID=%d", file.ID)
	return file, nil
}

// Delete deletes a file record by ID
func (r *FileRepository) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM files WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		r.logger.Errorf("Failed to delete file %d: %v", id, err)
		return fmt.Errorf("failed to delete file: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("file with ID %d not found", id)
	}

	r.logger.Infof("File deleted successfully: ID=%d", id)
	return nil
}

// GetByStorageName retrieves a file record by storage name
func (r *FileRepository) GetByStorageName(ctx context.Context, storageName string) (*entities.File, error) {
	query := `
		SELECT id, original_name, storage_name, storage_path, mime_type, file_type,
		       size, status, uploader_id, entity_type, entity_id, description,
		       tags, metadata, created_at, updated_at
		FROM files 
		WHERE storage_name = $1`

	var dbFile fileDB
	err := r.db.GetContext(ctx, &dbFile, query, storageName)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		r.logger.Errorf("Failed to get file by storage name %s: %v", storageName, err)
		return nil, fmt.Errorf("failed to get file by storage name: %w", err)
	}

	return r.convertToEntity(&dbFile)
}

// UpdateStatus updates the status of a file record
func (r *FileRepository) UpdateStatus(ctx context.Context, id int64, status entities.FileStatus) error {
	query := `
		UPDATE files 
		SET status = $2, updated_at = $3
		WHERE id = $1`

	now := time.Now()
	result, err := r.db.ExecContext(ctx, query, id, string(status), now.Format(time.RFC3339))
	if err != nil {
		r.logger.Errorf("Failed to update file status %d: %v", id, err)
		return fmt.Errorf("failed to update file status: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("file with ID %d not found", id)
	}

	r.logger.Infof("File status updated successfully: ID=%d, Status=%s", id, status)
	return nil
}

// List retrieves file records with filtering and pagination
func (r *FileRepository) List(ctx context.Context, filter entities.FileFilter) ([]*entities.File, error) {
	query := `
		SELECT id, original_name, storage_name, storage_path, mime_type, file_type,
		       size, status, uploader_id, entity_type, entity_id, description,
		       tags, metadata, created_at, updated_at
		FROM files
		WHERE 1=1`

	args := []interface{}{}
	argIndex := 1

	// Apply filters
	if filter.EntityType != nil {
		query += fmt.Sprintf(" AND entity_type = $%d", argIndex)
		args = append(args, *filter.EntityType)
		argIndex++
	}

	if filter.EntityID != nil {
		query += fmt.Sprintf(" AND entity_id = $%d", argIndex)
		args = append(args, *filter.EntityID)
		argIndex++
	}

	if filter.UploaderID != nil {
		query += fmt.Sprintf(" AND uploader_id = $%d", argIndex)
		args = append(args, *filter.UploaderID)
		argIndex++
	}

	if filter.FileType != nil {
		query += fmt.Sprintf(" AND file_type = $%d", argIndex)
		args = append(args, string(*filter.FileType))
		argIndex++
	}

	if filter.Status != nil {
		query += fmt.Sprintf(" AND status = $%d", argIndex)
		args = append(args, string(*filter.Status))
		argIndex++
	}

	if filter.MimeType != nil {
		query += fmt.Sprintf(" AND mime_type = $%d", argIndex)
		args = append(args, *filter.MimeType)
		argIndex++
	}

	if filter.MinSize != nil {
		query += fmt.Sprintf(" AND size >= $%d", argIndex)
		args = append(args, *filter.MinSize)
		argIndex++
	}

	if filter.MaxSize != nil {
		query += fmt.Sprintf(" AND size <= $%d", argIndex)
		args = append(args, *filter.MaxSize)
		argIndex++
	}

	if filter.DateFrom != nil {
		query += fmt.Sprintf(" AND created_at >= $%d", argIndex)
		args = append(args, filter.DateFrom.Format(time.RFC3339))
		argIndex++
	}

	if filter.DateTo != nil {
		query += fmt.Sprintf(" AND created_at <= $%d", argIndex)
		args = append(args, filter.DateTo.Format(time.RFC3339))
		argIndex++
	}

	if len(filter.Tags) > 0 {
		// Search for files that have any of the specified tags
		tagConditions := make([]string, len(filter.Tags))
		for i, tag := range filter.Tags {
			tagConditions[i] = fmt.Sprintf("tags::jsonb ? $%d", argIndex)
			args = append(args, tag)
			argIndex++
		}
		query += " AND (" + fmt.Sprintf("%s", tagConditions[0])
		for i := 1; i < len(tagConditions); i++ {
			query += " OR " + tagConditions[i]
		}
		query += ")"
	}

	if filter.Search != "" {
		query += fmt.Sprintf(" AND (original_name ILIKE $%d OR description ILIKE $%d)", argIndex, argIndex+1)
		searchTerm := "%" + filter.Search + "%"
		args = append(args, searchTerm, searchTerm)
		argIndex += 2
	}

	// Add ordering and pagination
	query += " ORDER BY created_at DESC"

	if filter.Limit > 0 {
		query += fmt.Sprintf(" LIMIT $%d", argIndex)
		args = append(args, filter.Limit)
		argIndex++
	}

	if filter.Offset > 0 {
		query += fmt.Sprintf(" OFFSET $%d", argIndex)
		args = append(args, filter.Offset)
	}

	var dbFiles []fileDB
	err := r.db.SelectContext(ctx, &dbFiles, query, args...)
	if err != nil {
		r.logger.Errorf("Failed to list files: %v", err)
		return nil, fmt.Errorf("failed to list files: %w", err)
	}

	files := make([]*entities.File, len(dbFiles))
	for i, dbFile := range dbFiles {
		file, err := r.convertToEntity(&dbFile)
		if err != nil {
			r.logger.Errorf("Failed to convert file %d: %v", dbFile.ID, err)
			continue
		}
		files[i] = file
	}

	return files, nil
}

// Count counts file records with filtering
func (r *FileRepository) Count(ctx context.Context, filter entities.FileFilter) (int64, error) {
	query := `SELECT COUNT(*) FROM files WHERE 1=1`

	args := []interface{}{}
	argIndex := 1

	// Apply same filters as List method
	if filter.EntityType != nil {
		query += fmt.Sprintf(" AND entity_type = $%d", argIndex)
		args = append(args, *filter.EntityType)
		argIndex++
	}

	if filter.EntityID != nil {
		query += fmt.Sprintf(" AND entity_id = $%d", argIndex)
		args = append(args, *filter.EntityID)
		argIndex++
	}

	if filter.UploaderID != nil {
		query += fmt.Sprintf(" AND uploader_id = $%d", argIndex)
		args = append(args, *filter.UploaderID)
		argIndex++
	}

	if filter.FileType != nil {
		query += fmt.Sprintf(" AND file_type = $%d", argIndex)
		args = append(args, string(*filter.FileType))
		argIndex++
	}

	if filter.Status != nil {
		query += fmt.Sprintf(" AND status = $%d", argIndex)
		args = append(args, string(*filter.Status))
		argIndex++
	}

	if filter.MimeType != nil {
		query += fmt.Sprintf(" AND mime_type = $%d", argIndex)
		args = append(args, *filter.MimeType)
		argIndex++
	}

	if filter.MinSize != nil {
		query += fmt.Sprintf(" AND size >= $%d", argIndex)
		args = append(args, *filter.MinSize)
		argIndex++
	}

	if filter.MaxSize != nil {
		query += fmt.Sprintf(" AND size <= $%d", argIndex)
		args = append(args, *filter.MaxSize)
		argIndex++
	}

	if filter.DateFrom != nil {
		query += fmt.Sprintf(" AND created_at >= $%d", argIndex)
		args = append(args, filter.DateFrom.Format(time.RFC3339))
		argIndex++
	}

	if filter.DateTo != nil {
		query += fmt.Sprintf(" AND created_at <= $%d", argIndex)
		args = append(args, filter.DateTo.Format(time.RFC3339))
		argIndex++
	}

	if len(filter.Tags) > 0 {
		tagConditions := make([]string, len(filter.Tags))
		for i, tag := range filter.Tags {
			tagConditions[i] = fmt.Sprintf("tags::jsonb ? $%d", argIndex)
			args = append(args, tag)
			argIndex++
		}
		query += " AND (" + fmt.Sprintf("%s", tagConditions[0])
		for i := 1; i < len(tagConditions); i++ {
			query += " OR " + tagConditions[i]
		}
		query += ")"
	}

	if filter.Search != "" {
		query += fmt.Sprintf(" AND (original_name ILIKE $%d OR description ILIKE $%d)", argIndex, argIndex+1)
		searchTerm := "%" + filter.Search + "%"
		args = append(args, searchTerm, searchTerm)
	}

	var count int64
	err := r.db.GetContext(ctx, &count, query, args...)
	if err != nil {
		r.logger.Errorf("Failed to count files: %v", err)
		return 0, fmt.Errorf("failed to count files: %w", err)
	}

	return count, nil
}

// GetByEntity retrieves files for a specific entity
func (r *FileRepository) GetByEntity(ctx context.Context, entityType string, entityID int64, limit, offset int64) ([]*entities.File, error) {
	query := `
		SELECT id, original_name, storage_name, storage_path, mime_type, file_type,
		       size, status, uploader_id, entity_type, entity_id, description,
		       tags, metadata, created_at, updated_at
		FROM files
		WHERE entity_type = $1 AND entity_id = $2
		ORDER BY created_at DESC
		LIMIT $3 OFFSET $4`

	var dbFiles []fileDB
	err := r.db.SelectContext(ctx, &dbFiles, query, entityType, entityID, limit, offset)
	if err != nil {
		r.logger.Errorf("Failed to get files by entity %s:%d: %v", entityType, entityID, err)
		return nil, fmt.Errorf("failed to get files by entity: %w", err)
	}

	files := make([]*entities.File, len(dbFiles))
	for i, dbFile := range dbFiles {
		file, err := r.convertToEntity(&dbFile)
		if err != nil {
			r.logger.Errorf("Failed to convert file %d: %v", dbFile.ID, err)
			continue
		}
		files[i] = file
	}

	return files, nil
}

// GetByUploader retrieves files for a specific uploader
func (r *FileRepository) GetByUploader(ctx context.Context, uploaderID int64, limit, offset int64) ([]*entities.File, error) {
	query := `
		SELECT id, original_name, storage_name, storage_path, mime_type, file_type,
		       size, status, uploader_id, entity_type, entity_id, description,
		       tags, metadata, created_at, updated_at
		FROM files
		WHERE uploader_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3`

	var dbFiles []fileDB
	err := r.db.SelectContext(ctx, &dbFiles, query, uploaderID, limit, offset)
	if err != nil {
		r.logger.Errorf("Failed to get files by uploader %d: %v", uploaderID, err)
		return nil, fmt.Errorf("failed to get files by uploader: %w", err)
	}

	files := make([]*entities.File, len(dbFiles))
	for i, dbFile := range dbFiles {
		file, err := r.convertToEntity(&dbFile)
		if err != nil {
			r.logger.Errorf("Failed to convert file %d: %v", dbFile.ID, err)
			continue
		}
		files[i] = file
	}

	return files, nil
}

// GetByTags retrieves files that have any of the specified tags
func (r *FileRepository) GetByTags(ctx context.Context, tags []string, limit, offset int64) ([]*entities.File, error) {
	if len(tags) == 0 {
		return []*entities.File{}, nil
	}

	query := `
		SELECT id, original_name, storage_name, storage_path, mime_type, file_type,
		       size, status, uploader_id, entity_type, entity_id, description,
		       tags, metadata, created_at, updated_at
		FROM files
		WHERE `

	args := []interface{}{}
	tagConditions := make([]string, len(tags))
	for i, tag := range tags {
		tagConditions[i] = fmt.Sprintf("tags::jsonb ? $%d", i+1)
		args = append(args, tag)
	}

	query += "(" + fmt.Sprintf("%s", tagConditions[0])
	for i := 1; i < len(tagConditions); i++ {
		query += " OR " + tagConditions[i]
	}
	query += ")"

	query += fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d OFFSET $%d", len(tags)+1, len(tags)+2)
	args = append(args, limit, offset)

	var dbFiles []fileDB
	err := r.db.SelectContext(ctx, &dbFiles, query, args...)
	if err != nil {
		r.logger.Errorf("Failed to get files by tags %v: %v", tags, err)
		return nil, fmt.Errorf("failed to get files by tags: %w", err)
	}

	files := make([]*entities.File, len(dbFiles))
	for i, dbFile := range dbFiles {
		file, err := r.convertToEntity(&dbFile)
		if err != nil {
			r.logger.Errorf("Failed to convert file %d: %v", dbFile.ID, err)
			continue
		}
		files[i] = file
	}

	return files, nil
}

// GetByStatus retrieves files by status
func (r *FileRepository) GetByStatus(ctx context.Context, status entities.FileStatus, limit, offset int64) ([]*entities.File, error) {
	query := `
		SELECT id, original_name, storage_name, storage_path, mime_type, file_type,
		       size, status, uploader_id, entity_type, entity_id, description,
		       tags, metadata, created_at, updated_at
		FROM files
		WHERE status = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3`

	var dbFiles []fileDB
	err := r.db.SelectContext(ctx, &dbFiles, query, string(status), limit, offset)
	if err != nil {
		r.logger.Errorf("Failed to get files by status %s: %v", status, err)
		return nil, fmt.Errorf("failed to get files by status: %w", err)
	}

	files := make([]*entities.File, len(dbFiles))
	for i, dbFile := range dbFiles {
		file, err := r.convertToEntity(&dbFile)
		if err != nil {
			r.logger.Errorf("Failed to convert file %d: %v", dbFile.ID, err)
			continue
		}
		files[i] = file
	}

	return files, nil
}

// GetFileStats gets file statistics
func (r *FileRepository) GetFileStats(ctx context.Context, uploaderID *int64, entityType *string) (map[string]interface{}, error) {
	query := `
		SELECT
			COUNT(*) as total_files,
			COUNT(CASE WHEN status = 'active' THEN 1 END) as active_files,
			COUNT(CASE WHEN status = 'deleted' THEN 1 END) as deleted_files,
			COUNT(CASE WHEN status = 'uploading' THEN 1 END) as uploading_files,
			COUNT(CASE WHEN status = 'corrupted' THEN 1 END) as corrupted_files,
			COUNT(CASE WHEN file_type = 'image' THEN 1 END) as image_files,
			COUNT(CASE WHEN file_type = 'document' THEN 1 END) as document_files,
			COUNT(CASE WHEN file_type = 'video' THEN 1 END) as video_files,
			COUNT(CASE WHEN file_type = 'audio' THEN 1 END) as audio_files,
			COUNT(CASE WHEN file_type = 'archive' THEN 1 END) as archive_files,
			COUNT(CASE WHEN file_type = 'other' THEN 1 END) as other_files,
			SUM(size) as total_size,
			AVG(size) as average_size
		FROM files
		WHERE 1=1`

	args := []interface{}{}
	argIndex := 1

	if uploaderID != nil {
		query += fmt.Sprintf(" AND uploader_id = $%d", argIndex)
		args = append(args, *uploaderID)
		argIndex++
	}

	if entityType != nil {
		query += fmt.Sprintf(" AND entity_type = $%d", argIndex)
		args = append(args, *entityType)
	}

	var stats struct {
		TotalFiles     int64    `db:"total_files"`
		ActiveFiles    int64    `db:"active_files"`
		DeletedFiles   int64    `db:"deleted_files"`
		UploadingFiles int64    `db:"uploading_files"`
		CorruptedFiles int64    `db:"corrupted_files"`
		ImageFiles     int64    `db:"image_files"`
		DocumentFiles  int64    `db:"document_files"`
		VideoFiles     int64    `db:"video_files"`
		AudioFiles     int64    `db:"audio_files"`
		ArchiveFiles   int64    `db:"archive_files"`
		OtherFiles     int64    `db:"other_files"`
		TotalSize      *int64   `db:"total_size"`
		AverageSize    *float64 `db:"average_size"`
	}

	err := r.db.GetContext(ctx, &stats, query, args...)
	if err != nil {
		r.logger.Errorf("Failed to get file stats: %v", err)
		return nil, fmt.Errorf("failed to get file stats: %w", err)
	}

	result := map[string]interface{}{
		"total_files":     stats.TotalFiles,
		"active_files":    stats.ActiveFiles,
		"deleted_files":   stats.DeletedFiles,
		"uploading_files": stats.UploadingFiles,
		"corrupted_files": stats.CorruptedFiles,
		"image_files":     stats.ImageFiles,
		"document_files":  stats.DocumentFiles,
		"video_files":     stats.VideoFiles,
		"audio_files":     stats.AudioFiles,
		"archive_files":   stats.ArchiveFiles,
		"other_files":     stats.OtherFiles,
	}

	if stats.TotalSize != nil {
		result["total_size"] = *stats.TotalSize
	}
	if stats.AverageSize != nil {
		result["average_size"] = *stats.AverageSize
	}

	return result, nil
}

// GetStorageUsage gets storage usage statistics
func (r *FileRepository) GetStorageUsage(ctx context.Context, uploaderID *int64) (map[string]int64, error) {
	query := `
		SELECT
			file_type,
			COUNT(*) as file_count,
			SUM(size) as total_size
		FROM files
		WHERE status = 'active'`

	args := []interface{}{}
	if uploaderID != nil {
		query += " AND uploader_id = $1"
		args = append(args, *uploaderID)
	}

	query += " GROUP BY file_type"

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		r.logger.Errorf("Failed to get storage usage: %v", err)
		return nil, fmt.Errorf("failed to get storage usage: %w", err)
	}
	defer rows.Close()

	result := make(map[string]int64)
	var totalSize int64

	for rows.Next() {
		var fileType string
		var fileCount, size int64

		if err := rows.Scan(&fileType, &fileCount, &size); err != nil {
			r.logger.Errorf("Failed to scan storage usage row: %v", err)
			continue
		}

		result[fileType+"_count"] = fileCount
		result[fileType+"_size"] = size
		totalSize += size
	}

	result["total_size"] = totalSize
	return result, nil
}
