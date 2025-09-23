package handlers

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/Olzzhas/baimir-go/internal/entities"
	"github.com/Olzzhas/baimir-go/internal/usecases"
	"github.com/Olzzhas/baimir-go/pkg/logger"
	"github.com/gin-gonic/gin"
)

// FileHandler handles file-related HTTP requests
type FileHandler struct {
	fileUseCase usecases.FileUseCase
	logger      *logger.Logger
}

// NewFileHandler creates a new file handler
func NewFileHandler(fileUseCase usecases.FileUseCase, logger *logger.Logger) *FileHandler {
	return &FileHandler{
		fileUseCase: fileUseCase,
		logger:      logger,
	}
}

// UploadFileRequest represents the request for uploading a file
type UploadFileRequest struct {
	EntityType  string   `form:"entity_type" binding:"required"`
	EntityID    *int64   `form:"entity_id"`
	Description string   `form:"description"`
	Tags        []string `form:"tags"`
}

// UpdateFileRequest represents the request for updating a file
type UpdateFileRequest struct {
	Description string   `json:"description"`
	Tags        []string `json:"tags"`
	Metadata    string   `json:"metadata"`
}

// FileResponse represents the response for file operations
type FileResponse struct {
	File *entities.File `json:"file"`
}

// FilesResponse represents the response for listing files
type FilesResponse struct {
	Files  []*entities.File `json:"files"`
	Total  int64            `json:"total,omitempty"`
	Limit  int64            `json:"limit,omitempty"`
	Offset int64            `json:"offset,omitempty"`
}

// UploadFile handles file upload
func (h *FileHandler) UploadFile(c *gin.Context) {
	// Get user info from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userRole, exists := c.Get("user_role")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User role not found"})
		return
	}

	// Parse form data
	var req UploadFileRequest
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request", "details": err.Error()})
		return
	}

	// Get uploaded file
	fileHeader, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No file uploaded", "details": err.Error()})
		return
	}

	// Parse tags from comma-separated string if provided as single string
	if len(req.Tags) == 1 && strings.Contains(req.Tags[0], ",") {
		req.Tags = strings.Split(req.Tags[0], ",")
		for i, tag := range req.Tags {
			req.Tags[i] = strings.TrimSpace(tag)
		}
	}

	// Upload file
	file, err := h.fileUseCase.UploadFile(
		c.Request.Context(),
		fileHeader,
		req.EntityType,
		req.EntityID,
		req.Description,
		req.Tags,
		userID.(int64),
		userRole.(string),
	)
	if err != nil {
		h.logger.Errorf("Failed to upload file: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upload file", "details": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, FileResponse{File: file})
}

// GetFile handles getting a file by ID
func (h *FileHandler) GetFile(c *gin.Context) {
	// Get user info from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userRole, exists := c.Get("user_role")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User role not found"})
		return
	}

	// Parse file ID
	fileIDStr := c.Param("id")
	fileID, err := strconv.ParseInt(fileIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid file ID"})
		return
	}

	// Get file
	file, err := h.fileUseCase.GetFile(c.Request.Context(), fileID, userID.(int64), userRole.(string))
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			c.JSON(http.StatusNotFound, gin.H{"error": "File not found"})
			return
		}
		if strings.Contains(err.Error(), "access denied") {
			c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
			return
		}
		h.logger.Errorf("Failed to get file: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get file"})
		return
	}

	c.JSON(http.StatusOK, FileResponse{File: file})
}

// UpdateFile handles updating a file
func (h *FileHandler) UpdateFile(c *gin.Context) {
	// Get user info from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userRole, exists := c.Get("user_role")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User role not found"})
		return
	}

	// Parse file ID
	fileIDStr := c.Param("id")
	fileID, err := strconv.ParseInt(fileIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid file ID"})
		return
	}

	// Parse request body
	var req UpdateFileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request", "details": err.Error()})
		return
	}

	// Create file entity with updated fields
	file := &entities.File{
		ID:          fileID,
		Description: req.Description,
		Tags:        req.Tags,
		Metadata:    req.Metadata,
	}

	// Update file
	updatedFile, err := h.fileUseCase.UpdateFile(c.Request.Context(), file, userID.(int64), userRole.(string))
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			c.JSON(http.StatusNotFound, gin.H{"error": "File not found"})
			return
		}
		if strings.Contains(err.Error(), "access denied") {
			c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
			return
		}
		h.logger.Errorf("Failed to update file: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update file"})
		return
	}

	c.JSON(http.StatusOK, FileResponse{File: updatedFile})
}

// DeleteFile handles deleting a file
func (h *FileHandler) DeleteFile(c *gin.Context) {
	// Get user info from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userRole, exists := c.Get("user_role")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User role not found"})
		return
	}

	// Parse file ID
	fileIDStr := c.Param("id")
	fileID, err := strconv.ParseInt(fileIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid file ID"})
		return
	}

	// Delete file
	err = h.fileUseCase.DeleteFile(c.Request.Context(), fileID, userID.(int64), userRole.(string))
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			c.JSON(http.StatusNotFound, gin.H{"error": "File not found"})
			return
		}
		if strings.Contains(err.Error(), "access denied") {
			c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
			return
		}
		h.logger.Errorf("Failed to delete file: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete file"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "File deleted successfully"})
}

// DownloadFile handles file download
func (h *FileHandler) DownloadFile(c *gin.Context) {
	// Get user info from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userRole, exists := c.Get("user_role")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User role not found"})
		return
	}

	// Parse file ID
	fileIDStr := c.Param("id")
	fileID, err := strconv.ParseInt(fileIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid file ID"})
		return
	}

	// Download file
	reader, file, err := h.fileUseCase.DownloadFile(c.Request.Context(), fileID, userID.(int64), userRole.(string))
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			c.JSON(http.StatusNotFound, gin.H{"error": "File not found"})
			return
		}
		if strings.Contains(err.Error(), "access denied") {
			c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
			return
		}
		h.logger.Errorf("Failed to download file: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to download file"})
		return
	}
	defer reader.Close()

	// Set response headers
	c.Header("Content-Type", file.MimeType)
	c.Header("Content-Disposition", `attachment; filename="`+file.OriginalName+`"`)
	c.Header("Content-Length", strconv.FormatInt(file.Size, 10))

	// Stream file content
	c.DataFromReader(http.StatusOK, file.Size, file.MimeType, reader, nil)
}

// GetFileURL handles getting a file URL
func (h *FileHandler) GetFileURL(c *gin.Context) {
	// Get user info from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userRole, exists := c.Get("user_role")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User role not found"})
		return
	}

	// Parse file ID
	fileIDStr := c.Param("id")
	fileID, err := strconv.ParseInt(fileIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid file ID"})
		return
	}

	// Get file URL
	url, file, err := h.fileUseCase.GetFileURL(c.Request.Context(), fileID, userID.(int64), userRole.(string))
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			c.JSON(http.StatusNotFound, gin.H{"error": "File not found"})
			return
		}
		if strings.Contains(err.Error(), "access denied") {
			c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
			return
		}
		h.logger.Errorf("Failed to get file URL: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get file URL"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"url":  url,
		"file": file,
	})
}

// ListFiles handles listing files with filtering
func (h *FileHandler) ListFiles(c *gin.Context) {
	// Get user info from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userRole, exists := c.Get("user_role")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User role not found"})
		return
	}

	// Parse query parameters
	filter := entities.FileFilter{
		Limit:  10,
		Offset: 0,
	}

	if limitStr := c.Query("limit"); limitStr != "" {
		if limit, err := strconv.ParseInt(limitStr, 10, 64); err == nil && limit > 0 {
			filter.Limit = limit
		}
	}

	if offsetStr := c.Query("offset"); offsetStr != "" {
		if offset, err := strconv.ParseInt(offsetStr, 10, 64); err == nil && offset >= 0 {
			filter.Offset = offset
		}
	}

	if entityType := c.Query("entity_type"); entityType != "" {
		filter.EntityType = &entityType
	}

	if entityIDStr := c.Query("entity_id"); entityIDStr != "" {
		if entityID, err := strconv.ParseInt(entityIDStr, 10, 64); err == nil {
			filter.EntityID = &entityID
		}
	}

	if uploaderIDStr := c.Query("uploader_id"); uploaderIDStr != "" {
		if uploaderID, err := strconv.ParseInt(uploaderIDStr, 10, 64); err == nil {
			filter.UploaderID = &uploaderID
		}
	}

	if fileTypeStr := c.Query("file_type"); fileTypeStr != "" {
		fileType := entities.FileType(fileTypeStr)
		if fileType.IsValid() {
			filter.FileType = &fileType
		}
	}

	if statusStr := c.Query("status"); statusStr != "" {
		status := entities.FileStatus(statusStr)
		if status.IsValid() {
			filter.Status = &status
		}
	}

	if mimeType := c.Query("mime_type"); mimeType != "" {
		filter.MimeType = &mimeType
	}

	if minSizeStr := c.Query("min_size"); minSizeStr != "" {
		if minSize, err := strconv.ParseInt(minSizeStr, 10, 64); err == nil && minSize >= 0 {
			filter.MinSize = &minSize
		}
	}

	if maxSizeStr := c.Query("max_size"); maxSizeStr != "" {
		if maxSize, err := strconv.ParseInt(maxSizeStr, 10, 64); err == nil && maxSize >= 0 {
			filter.MaxSize = &maxSize
		}
	}

	if search := c.Query("search"); search != "" {
		filter.Search = search
	}

	if tagsStr := c.Query("tags"); tagsStr != "" {
		tags := strings.Split(tagsStr, ",")
		for i, tag := range tags {
			tags[i] = strings.TrimSpace(tag)
		}
		filter.Tags = tags
	}

	// List files
	files, total, err := h.fileUseCase.ListFiles(c.Request.Context(), filter, userID.(int64), userRole.(string))
	if err != nil {
		if strings.Contains(err.Error(), "access denied") {
			c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
			return
		}
		h.logger.Errorf("Failed to list files: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list files"})
		return
	}

	c.JSON(http.StatusOK, FilesResponse{
		Files:  files,
		Total:  total,
		Limit:  filter.Limit,
		Offset: filter.Offset,
	})
}

// GetFilesByEntity handles getting files for a specific entity
func (h *FileHandler) GetFilesByEntity(c *gin.Context) {
	// Get user info from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userRole, exists := c.Get("user_role")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User role not found"})
		return
	}

	// Parse parameters
	entityType := c.Param("entity_type")
	entityIDStr := c.Param("entity_id")
	entityID, err := strconv.ParseInt(entityIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid entity ID"})
		return
	}

	// Parse query parameters
	limit := int64(10)
	offset := int64(0)

	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := strconv.ParseInt(limitStr, 10, 64); err == nil && l > 0 {
			limit = l
		}
	}

	if offsetStr := c.Query("offset"); offsetStr != "" {
		if o, err := strconv.ParseInt(offsetStr, 10, 64); err == nil && o >= 0 {
			offset = o
		}
	}

	// Get files by entity
	files, err := h.fileUseCase.GetFilesByEntity(c.Request.Context(), entityType, entityID, userID.(int64), userRole.(string), limit, offset)
	if err != nil {
		if strings.Contains(err.Error(), "access denied") {
			c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
			return
		}
		h.logger.Errorf("Failed to get files by entity: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get files by entity"})
		return
	}

	c.JSON(http.StatusOK, FilesResponse{
		Files:  files,
		Limit:  limit,
		Offset: offset,
	})
}

// GetFilesByPaths handles POST /files/by-paths
func (h *FileHandler) GetFilesByPaths(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userRole, exists := c.Get("user_role")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User role not found"})
		return
	}

	// Parse request body
	var req struct {
		Paths []string `json:"paths" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warnf("Invalid request body: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body: " + err.Error()})
		return
	}

	if len(req.Paths) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "At least one file path is required"})
		return
	}

	if len(req.Paths) > 50 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Maximum 50 file paths allowed"})
		return
	}

	// Get files by storage paths
	filesWithURLs, err := h.fileUseCase.GetFilesByStoragePaths(c.Request.Context(), req.Paths, userID.(int64), userRole.(string))
	if err != nil {
		if strings.Contains(err.Error(), "access denied") {
			c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
			return
		}
		h.logger.Errorf("Failed to get files by paths: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get files by paths"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"files": filesWithURLs,
		"count": len(filesWithURLs),
	})
}

// ServeFileByPath handles GET /files/serve/:path
func (h *FileHandler) ServeFileByPath(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userRole, exists := c.Get("user_role")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User role not found"})
		return
	}

	// Get the file path from URL parameter
	encodedPath := c.Param("path")
	h.logger.Infof("Raw path parameter: '%s'", encodedPath)

	if encodedPath == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "File path is required"})
		return
	}

	// Remove leading slash if present (wildcard paths include leading slash)
	if strings.HasPrefix(encodedPath, "/") {
		encodedPath = encodedPath[1:]
	}

	// URL decode the path
	filePath, err := url.QueryUnescape(encodedPath)
	if err != nil {
		h.logger.Warnf("Invalid file path encoding: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid file path encoding"})
		return
	}

	// Get file by storage path
	filesWithURLs, err := h.fileUseCase.GetFilesByStoragePaths(c.Request.Context(), []string{filePath}, userID.(int64), userRole.(string))
	if err != nil {
		if strings.Contains(err.Error(), "access denied") {
			c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get file"})
		return
	}

	if len(filesWithURLs) == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "File not found"})
		return
	}

	fileWithURL := filesWithURLs[0]
	file := fileWithURL.File

	// Download file using existing method
	fileReader, downloadedFile, err := h.fileUseCase.DownloadFile(c.Request.Context(), file.ID, userID.(int64), userRole.(string))
	if err != nil {
		if strings.Contains(err.Error(), "access denied") {
			c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get file content"})
		return
	}
	defer fileReader.Close()

	// Set appropriate headers
	c.Header("Content-Type", downloadedFile.MimeType)
	c.Header("Content-Length", fmt.Sprintf("%d", downloadedFile.Size))
	c.Header("Content-Disposition", fmt.Sprintf("inline; filename=\"%s\"", downloadedFile.OriginalName))

	// Add cache headers for better performance
	c.Header("Cache-Control", "public, max-age=3600") // Cache for 1 hour
	c.Header("ETag", fmt.Sprintf("\"%d-%d\"", downloadedFile.ID, downloadedFile.UpdatedAt.Unix()))

	// Check if client has cached version
	if match := c.GetHeader("If-None-Match"); match != "" {
		etag := fmt.Sprintf("\"%d-%d\"", downloadedFile.ID, downloadedFile.UpdatedAt.Unix())
		if match == etag {
			c.Status(http.StatusNotModified)
			return
		}
	}

	// Stream the file content using Gin's DataFromReader
	c.DataFromReader(http.StatusOK, downloadedFile.Size, downloadedFile.MimeType, fileReader, nil)
}

// GetFileStats handles getting file statistics
func (h *FileHandler) GetFileStats(c *gin.Context) {
	// Get user info from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userRole, exists := c.Get("user_role")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User role not found"})
		return
	}

	// Parse query parameters
	var uploaderID *int64
	var entityType *string

	if uploaderIDStr := c.Query("uploader_id"); uploaderIDStr != "" {
		if id, err := strconv.ParseInt(uploaderIDStr, 10, 64); err == nil {
			uploaderID = &id
		}
	}

	if et := c.Query("entity_type"); et != "" {
		entityType = &et
	}

	// Get file stats
	stats, err := h.fileUseCase.GetFileStats(c.Request.Context(), uploaderID, entityType, userID.(int64), userRole.(string))
	if err != nil {
		if strings.Contains(err.Error(), "access denied") {
			c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
			return
		}
		h.logger.Errorf("Failed to get file stats: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get file stats"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"stats": stats})
}

// GetStorageUsage handles getting storage usage statistics
func (h *FileHandler) GetStorageUsage(c *gin.Context) {
	// Get user info from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userRole, exists := c.Get("user_role")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User role not found"})
		return
	}

	// Parse query parameters
	var uploaderID *int64

	if uploaderIDStr := c.Query("uploader_id"); uploaderIDStr != "" {
		if id, err := strconv.ParseInt(uploaderIDStr, 10, 64); err == nil {
			uploaderID = &id
		}
	}

	// Get storage usage
	usage, err := h.fileUseCase.GetStorageUsage(c.Request.Context(), uploaderID, userID.(int64), userRole.(string))
	if err != nil {
		if strings.Contains(err.Error(), "access denied") {
			c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
			return
		}
		h.logger.Errorf("Failed to get storage usage: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get storage usage"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"usage": usage})
}

// UpdateFileStatus handles updating file status
func (h *FileHandler) UpdateFileStatus(c *gin.Context) {
	// Get user info from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userRole, exists := c.Get("user_role")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User role not found"})
		return
	}

	// Parse file ID
	fileIDStr := c.Param("id")
	fileID, err := strconv.ParseInt(fileIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid file ID"})
		return
	}

	// Parse request body
	var req struct {
		Status string `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request", "details": err.Error()})
		return
	}

	// Validate status
	status := entities.FileStatus(req.Status)
	if !status.IsValid() {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid file status"})
		return
	}

	// Update file status
	err = h.fileUseCase.UpdateFileStatus(c.Request.Context(), fileID, status, userID.(int64), userRole.(string))
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			c.JSON(http.StatusNotFound, gin.H{"error": "File not found"})
			return
		}
		if strings.Contains(err.Error(), "access denied") {
			c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
			return
		}
		h.logger.Errorf("Failed to update file status: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update file status"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "File status updated successfully"})
}
