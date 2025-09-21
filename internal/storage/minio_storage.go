package storage

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/Olzzhas/baimir-go/pkg/logger"
)

// MinioStorage implements FileStorage interface using Minio
type MinioStorage struct {
	client     *minio.Client
	bucketName string
	logger     *logger.Logger
}

// NewMinioStorage creates a new Minio storage instance
func NewMinioStorage(endpoint, accessKey, secretKey, bucketName string, useSSL bool, logger *logger.Logger) (*MinioStorage, error) {
	// Initialize minio client
	minioClient, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: useSSL,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create minio client: %w", err)
	}

	storage := &MinioStorage{
		client:     minioClient,
		bucketName: bucketName,
		logger:     logger,
	}

	// Ensure bucket exists
	ctx := context.Background()
	exists, err := minioClient.BucketExists(ctx, bucketName)
	if err != nil {
		return nil, fmt.Errorf("failed to check if bucket exists: %w", err)
	}

	if !exists {
		err = minioClient.MakeBucket(ctx, bucketName, minio.MakeBucketOptions{})
		if err != nil {
			return nil, fmt.Errorf("failed to create bucket: %w", err)
		}
		logger.Infof("Created bucket: %s", bucketName)
	}

	return storage, nil
}

// Upload uploads a file to Minio storage
func (s *MinioStorage) Upload(ctx context.Context, file io.Reader, filename string, contentType string) (string, error) {
	// Upload file to Minio
	info, err := s.client.PutObject(ctx, s.bucketName, filename, file, -1, minio.PutObjectOptions{
		ContentType: contentType,
	})
	if err != nil {
		s.logger.Errorf("Failed to upload file %s: %v", filename, err)
		return "", fmt.Errorf("failed to upload file: %w", err)
	}

	s.logger.Infof("File uploaded successfully: %s (size: %d bytes)", filename, info.Size)
	return filename, nil
}

// Download downloads a file from Minio storage
func (s *MinioStorage) Download(ctx context.Context, filename string) (io.ReadCloser, error) {
	object, err := s.client.GetObject(ctx, s.bucketName, filename, minio.GetObjectOptions{})
	if err != nil {
		s.logger.Errorf("Failed to download file %s: %v", filename, err)
		return nil, fmt.Errorf("failed to download file: %w", err)
	}

	return object, nil
}

// Delete deletes a file from Minio storage
func (s *MinioStorage) Delete(ctx context.Context, filename string) error {
	err := s.client.RemoveObject(ctx, s.bucketName, filename, minio.RemoveObjectOptions{})
	if err != nil {
		s.logger.Errorf("Failed to delete file %s: %v", filename, err)
		return fmt.Errorf("failed to delete file: %w", err)
	}

	s.logger.Infof("File deleted successfully: %s", filename)
	return nil
}

// GetURL generates a presigned URL for accessing the file
func (s *MinioStorage) GetURL(ctx context.Context, filename string) (string, error) {
	// Generate presigned URL valid for 1 hour
	reqParams := make(url.Values)
	presignedURL, err := s.client.PresignedGetObject(ctx, s.bucketName, filename, time.Hour, reqParams)
	if err != nil {
		s.logger.Errorf("Failed to generate presigned URL for file %s: %v", filename, err)
		return "", fmt.Errorf("failed to generate presigned URL: %w", err)
	}

	return presignedURL.String(), nil
}

// Exists checks if a file exists in Minio storage
func (s *MinioStorage) Exists(ctx context.Context, filename string) (bool, error) {
	_, err := s.client.StatObject(ctx, s.bucketName, filename, minio.StatObjectOptions{})
	if err != nil {
		// Check if error is "object not found"
		if minio.ToErrorResponse(err).Code == "NoSuchKey" {
			return false, nil
		}
		s.logger.Errorf("Failed to check if file exists %s: %v", filename, err)
		return false, fmt.Errorf("failed to check if file exists: %w", err)
	}

	return true, nil
}

// GetFileInfo gets information about a file
func (s *MinioStorage) GetFileInfo(ctx context.Context, filename string) (*minio.ObjectInfo, error) {
	info, err := s.client.StatObject(ctx, s.bucketName, filename, minio.StatObjectOptions{})
	if err != nil {
		s.logger.Errorf("Failed to get file info %s: %v", filename, err)
		return nil, fmt.Errorf("failed to get file info: %w", err)
	}

	return &info, nil
}

// ListFiles lists files in the storage with a prefix
func (s *MinioStorage) ListFiles(ctx context.Context, prefix string, recursive bool) ([]minio.ObjectInfo, error) {
	var objects []minio.ObjectInfo

	objectCh := s.client.ListObjects(ctx, s.bucketName, minio.ListObjectsOptions{
		Prefix:    prefix,
		Recursive: recursive,
	})

	for object := range objectCh {
		if object.Err != nil {
			s.logger.Errorf("Error listing objects: %v", object.Err)
			return nil, fmt.Errorf("error listing objects: %w", object.Err)
		}
		objects = append(objects, object)
	}

	return objects, nil
}

// GetBucketName returns the bucket name
func (s *MinioStorage) GetBucketName() string {
	return s.bucketName
}

// HealthCheck checks if the storage is accessible
func (s *MinioStorage) HealthCheck(ctx context.Context) error {
	exists, err := s.client.BucketExists(ctx, s.bucketName)
	if err != nil {
		return fmt.Errorf("failed to check bucket existence: %w", err)
	}

	if !exists {
		return fmt.Errorf("bucket %s does not exist", s.bucketName)
	}

	return nil
}
