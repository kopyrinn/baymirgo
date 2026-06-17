'use client';

import React, { useState, useEffect } from 'react';
import { FileService } from '@/services/files';
import { AuthenticatedImage } from '@/components/ui';

interface RequestAttachmentsProps {
  storagePaths: string[];
  className?: string;
}

interface FileInfo {
  storagePath: string;
  filename: string;
  extension: string;
  isImage: boolean;
  isPdf: boolean;
  isVideo: boolean;
}

const RequestAttachments: React.FC<RequestAttachmentsProps> = ({
  storagePaths,
  className = ''
}) => {
  const [previewFile, setPreviewFile] = useState<FileInfo | null>(null);
  const [currentImageIndex, setCurrentImageIndex] = useState<number>(0);
  const [downloadingFiles, setDownloadingFiles] = useState<Set<string>>(new Set());
  const [imageErrors, setImageErrors] = useState<Set<string>>(new Set());
  const [pdfBlobUrl, setPdfBlobUrl] = useState<string | null>(null);

  // Parse file info from storage path
  const parseFileInfo = (storagePath: string): FileInfo => {
    const filename = storagePath.split('/').pop() || 'unknown';
    const extension = filename.split('.').pop()?.toLowerCase() || '';
    
    return {
      storagePath,
      filename,
      extension,
      isImage: ['jpg', 'jpeg', 'png', 'gif', 'webp', 'svg'].includes(extension),
      isPdf: extension === 'pdf',
      isVideo: ['mp4', 'webm', 'ogg', 'mov'].includes(extension)
    };
  };

  // Get file icon based on extension
  const getFileIcon = (fileInfo: FileInfo): string => {
    if (fileInfo.isImage) return '🖼️';
    if (fileInfo.isPdf) return '📄';
    if (fileInfo.isVideo) return '🎥';
    if (['doc', 'docx'].includes(fileInfo.extension)) return '📝';
    if (['xls', 'xlsx'].includes(fileInfo.extension)) return '📊';
    if (['txt'].includes(fileInfo.extension)) return '📃';
    return '📎';
  };

  // Handle file download
  const handleDownload = async (fileInfo: FileInfo) => {
    try {
      setDownloadingFiles(prev => new Set(prev).add(fileInfo.storagePath));
      await FileService.downloadFile(fileInfo.storagePath, fileInfo.filename);
    } catch (error) {
      console.error('Download failed:', error);
      alert('Failed to download file');
    } finally {
      setDownloadingFiles(prev => {
        const newSet = new Set(prev);
        newSet.delete(fileInfo.storagePath);
        return newSet;
      });
    }
  };

  // Handle file preview
  const handlePreview = async (fileInfo: FileInfo, imageIndex?: number) => {
    if (fileInfo.isImage || fileInfo.isPdf) {
      setPreviewFile(fileInfo);

      // Set current image index for gallery navigation
      if (fileInfo.isImage && imageIndex !== undefined) {
        setCurrentImageIndex(imageIndex);
      }

      // For PDFs, create blob URL with authentication
      if (fileInfo.isPdf) {
        try {
          const token = localStorage.getItem('baimir_token');
          if (token) {
            const response = await fetch(getAuthenticatedFileUrl(fileInfo.storagePath), {
              headers: {
                'Authorization': `Bearer ${token}`,
              },
            });

            if (response.ok) {
              const blob = await response.blob();
              const url = URL.createObjectURL(blob);
              setPdfBlobUrl(url);
            }
          }
        } catch (error) {
          console.error('Failed to load PDF:', error);
        }
      }
    }
  };

  // Get direct file URL with auth
  const getAuthenticatedFileUrl = (storagePath: string): string => {
    return FileService.getDirectFileUrl(storagePath);
  };

  // Handle image load error
  const handleImageError = (storagePath: string) => {
    setImageErrors(prev => new Set(prev).add(storagePath));
  };

  // Navigate to previous image in gallery
  const handlePreviousImage = () => {
    const files = storagePaths.map(parseFileInfo);
    const images = files.filter(f => f.isImage);
    if (images.length > 1) {
      const newIndex = currentImageIndex > 0 ? currentImageIndex - 1 : images.length - 1;
      setCurrentImageIndex(newIndex);
      setPreviewFile(images[newIndex]);
    }
  };

  // Navigate to next image in gallery
  const handleNextImage = () => {
    const files = storagePaths.map(parseFileInfo);
    const images = files.filter(f => f.isImage);
    if (images.length > 1) {
      const newIndex = currentImageIndex < images.length - 1 ? currentImageIndex + 1 : 0;
      setCurrentImageIndex(newIndex);
      setPreviewFile(images[newIndex]);
    }
  };

  // Handle keyboard navigation
  useEffect(() => {
    const handleKeyDown = (event: KeyboardEvent) => {
      if (!previewFile || !previewFile.isImage) return;

      switch (event.key) {
        case 'ArrowLeft':
          event.preventDefault();
          handlePreviousImage();
          break;
        case 'ArrowRight':
          event.preventDefault();
          handleNextImage();
          break;
        case 'Escape':
          event.preventDefault();
          setPreviewFile(null);
          if (pdfBlobUrl) {
            URL.revokeObjectURL(pdfBlobUrl);
            setPdfBlobUrl(null);
          }
          break;
      }
    };

    if (previewFile) {
      document.addEventListener('keydown', handleKeyDown);
      return () => document.removeEventListener('keydown', handleKeyDown);
    }
  }, [previewFile, currentImageIndex, pdfBlobUrl]);

  if (!storagePaths || storagePaths.length === 0) {
    return (
      <div className="text-sm text-gray-500 dark:text-gray-400 py-2">
        No files attached
      </div>
    );
  }

  const files = storagePaths.map(parseFileInfo);
  const images = files.filter(f => f.isImage);
  const otherFiles = files.filter(f => !f.isImage);

  return (
    <div className={className}>
      {/* Images Section */}
      {images.length > 0 && (
        <div className="mb-8">
          <div className="flex items-center gap-3 mb-4">
            <div className="flex items-center gap-2">
              <span className="material-symbols-outlined text-2xl text-blue-600 dark:text-blue-400">photo_library</span>
              <h3 className="text-xl font-bold text-gray-900 dark:text-white">
                Photos
              </h3>
            </div>
            <div className="flex items-center gap-1 px-3 py-1 bg-blue-100 dark:bg-blue-900 text-blue-800 dark:text-blue-200 rounded-full text-sm font-medium">
              <span className="material-symbols-outlined text-sm">image</span>
              <span>{images.length}</span>
            </div>
          </div>
          <div className="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-4 gap-3">
            {images.map((imageInfo, index) => (
              <div
                key={imageInfo.storagePath}
                className="relative group aspect-square bg-gray-100 dark:bg-gray-800 rounded-lg overflow-hidden border border-gray-200 dark:border-gray-700"
              >
                {!imageErrors.has(imageInfo.storagePath) ? (
                  <AuthenticatedImage
                    storagePath={imageInfo.storagePath}
                    alt={imageInfo.filename}
                    className="w-full h-full object-cover cursor-pointer hover:scale-105 transition-transform"
                    onClick={() => handlePreview(imageInfo, index)}
                    onError={() => handleImageError(imageInfo.storagePath)}
                  />
                ) : (
                  <div className="w-full h-full flex items-center justify-center text-gray-400">
                    <div className="text-center">
                      <span className="material-symbols-outlined text-4xl mb-2">broken_image</span>
                      <p className="text-xs">Failed to load</p>
                    </div>
                  </div>
                )}
                
                {/* Overlay with actions */}
                <div className="absolute inset-0 bg-black bg-opacity-0 group-hover:bg-opacity-30 transition-all flex items-center justify-center opacity-0 group-hover:opacity-100">
                  <div className="flex gap-2">
                    <button
                      onClick={() => handlePreview(imageInfo, index)}
                      className="p-2 bg-white bg-opacity-90 text-gray-700 rounded-full hover:bg-opacity-100 transition-all"
                      title="View full size"
                    >
                      <span className="material-symbols-outlined text-lg">zoom_in</span>
                    </button>
                    <button
                      onClick={() => handleDownload(imageInfo)}
                      disabled={downloadingFiles.has(imageInfo.storagePath)}
                      className="p-2 bg-white bg-opacity-90 text-gray-700 rounded-full hover:bg-opacity-100 transition-all disabled:opacity-50"
                      title="Download"
                    >
                      {downloadingFiles.has(imageInfo.storagePath) ? (
                        <div className="animate-spin rounded-full h-4 w-4 border-b-2 border-gray-700"></div>
                      ) : (
                        <span className="material-symbols-outlined text-lg">download</span>
                      )}
                    </button>
                  </div>
                </div>
              </div>
            ))}
          </div>
        </div>
      )}

      {/* Other Files Section */}
      {otherFiles.length > 0 && (
        <div>
          <div className="flex items-center gap-3 mb-4">
            <div className="flex items-center gap-2">
              <span className="material-symbols-outlined text-2xl text-green-600 dark:text-green-400">description</span>
              <h3 className="text-xl font-bold text-gray-900 dark:text-white">
                Documents
              </h3>
            </div>
            <div className="flex items-center gap-1 px-3 py-1 bg-green-100 dark:bg-green-900 text-green-800 dark:text-green-200 rounded-full text-sm font-medium">
              <span className="material-symbols-outlined text-sm">folder</span>
              <span>{otherFiles.length}</span>
            </div>
          </div>
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
            {otherFiles.map((fileInfo) => (
              <div
                key={fileInfo.storagePath}
                className="flex items-center gap-3 p-3 bg-gray-50 dark:bg-gray-800 rounded-lg border border-gray-200 dark:border-gray-700"
              >
                {/* File Icon */}
                <div className="flex-shrink-0 text-2xl">
                  {getFileIcon(fileInfo)}
                </div>

                {/* File Info */}
                <div className="flex-1 min-w-0">
                  <p className="text-sm font-medium text-gray-900 dark:text-white truncate">
                    {fileInfo.filename}
                  </p>
                  <p className="text-xs text-gray-500 dark:text-gray-400 uppercase">
                    {fileInfo.extension}
                  </p>
                </div>

                {/* Actions */}
                <div className="flex gap-1">
                  {/* Preview Button for PDFs */}
                  {fileInfo.isPdf && (
                    <button
                      onClick={() => handlePreview(fileInfo)}
                      className="p-1.5 text-gray-400 hover:text-primary hover:bg-gray-100 dark:hover:bg-gray-700 rounded transition-colors"
                      title="Preview"
                    >
                      <span className="material-symbols-outlined text-lg">visibility</span>
                    </button>
                  )}

                  {/* Download Button */}
                  <button
                    onClick={() => handleDownload(fileInfo)}
                    disabled={downloadingFiles.has(fileInfo.storagePath)}
                    className="p-1.5 text-gray-400 hover:text-primary hover:bg-gray-100 dark:hover:bg-gray-700 rounded transition-colors disabled:opacity-50"
                    title="Download"
                  >
                    {downloadingFiles.has(fileInfo.storagePath) ? (
                      <div className="animate-spin rounded-full h-4 w-4 border-b-2 border-primary"></div>
                    ) : (
                      <span className="material-symbols-outlined text-lg">download</span>
                    )}
                  </button>
                </div>
              </div>
            ))}
          </div>
        </div>
      )}

      {/* Preview Modal */}
      {previewFile && (
        <div className="fixed inset-0 bg-black bg-opacity-90 flex items-center justify-center z-50">
          <div className="relative w-full h-full flex items-center justify-center">
            {/* Close Button */}
            <button
              onClick={() => {
                setPreviewFile(null);
                if (pdfBlobUrl) {
                  URL.revokeObjectURL(pdfBlobUrl);
                  setPdfBlobUrl(null);
                }
              }}
              className="absolute top-4 right-4 z-10 p-3 bg-black bg-opacity-50 text-white rounded-full hover:bg-opacity-70 transition-all"
            >
              <span className="material-symbols-outlined text-2xl">close</span>
            </button>

            {/* Navigation for Images */}
            {previewFile.isImage && images.length > 1 && (
              <>
                <button
                  onClick={handlePreviousImage}
                  className="absolute left-4 top-1/2 transform -translate-y-1/2 z-10 p-3 bg-black bg-opacity-50 text-white rounded-full hover:bg-opacity-70 transition-all"
                >
                  <span className="material-symbols-outlined text-2xl">chevron_left</span>
                </button>
                <button
                  onClick={handleNextImage}
                  className="absolute right-4 top-1/2 transform -translate-y-1/2 z-10 p-3 bg-black bg-opacity-50 text-white rounded-full hover:bg-opacity-70 transition-all"
                >
                  <span className="material-symbols-outlined text-2xl">chevron_right</span>
                </button>
              </>
            )}

            {/* Image Counter */}
            {previewFile.isImage && images.length > 1 && (
              <div className="absolute top-4 left-1/2 transform -translate-x-1/2 z-10 px-4 py-2 bg-black bg-opacity-50 text-white rounded-full text-sm">
                {currentImageIndex + 1} / {images.length}
              </div>
            )}

            {/* File Info */}
            <div className="absolute bottom-4 left-4 right-4 z-10 bg-black bg-opacity-50 text-white p-4 rounded-lg">
              <h3 className="text-lg font-semibold truncate mb-1">
                {previewFile.filename}
              </h3>
              <p className="text-sm text-gray-300 uppercase">
                {previewFile.extension}
              </p>
            </div>

            {/* Content */}
            <div className="flex items-center justify-center w-full h-full p-8">
              {previewFile.isImage && (
                <AuthenticatedImage
                  storagePath={previewFile.storagePath}
                  alt={previewFile.filename}
                  className="max-w-full max-h-full object-contain"
                  onError={() => {
                    console.error('Image load error');
                    alert('Failed to load image preview');
                    setPreviewFile(null);
                  }}
                />
              )}

              {previewFile.isPdf && (
                <div className="w-full max-w-4xl h-full max-h-[90vh] bg-white rounded-lg overflow-hidden">
                  <iframe
                    src={pdfBlobUrl || getAuthenticatedFileUrl(previewFile.storagePath)}
                    className="w-full h-full border-0"
                    title={previewFile.filename}
                    onError={(e) => {
                      console.error('PDF load error:', e);
                      alert('Failed to load PDF preview');
                      setPreviewFile(null);
                    }}
                  />
                </div>
              )}
            </div>

            {/* Footer */}
            <div className="flex justify-end gap-2 p-4 border-t border-gray-200 dark:border-gray-700">
              <button
                onClick={() => handleDownload(previewFile)}
                disabled={downloadingFiles.has(previewFile.storagePath)}
                className="inline-flex items-center gap-2 px-4 py-2 bg-primary text-white rounded-lg hover:bg-primary/90 disabled:opacity-50"
              >
                {downloadingFiles.has(previewFile.storagePath) ? (
                  <div className="animate-spin rounded-full h-4 w-4 border-b-2 border-white"></div>
                ) : (
                  <span className="material-symbols-outlined text-sm">download</span>
                )}
                Download
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
};

export default RequestAttachments;
