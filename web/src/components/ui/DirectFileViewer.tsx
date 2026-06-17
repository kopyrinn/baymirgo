'use client';

import React, { useState } from 'react';
import { FileService } from '@/services/files';

interface DirectFileViewerProps {
  storagePaths: string[];
  className?: string;
  showPreview?: boolean;
  maxPreviewSize?: number; // MB
}

interface FileInfo {
  storagePath: string;
  filename: string;
  extension: string;
  isImage: boolean;
  isPdf: boolean;
  isVideo: boolean;
}

const DirectFileViewer: React.FC<DirectFileViewerProps> = ({
  storagePaths,
  className = '',
  showPreview = true,
  maxPreviewSize = 10
}) => {
  const [previewFile, setPreviewFile] = useState<FileInfo | null>(null);
  const [downloadingFiles, setDownloadingFiles] = useState<Set<string>>(new Set());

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
  const handlePreview = (fileInfo: FileInfo) => {
    if (fileInfo.isImage || fileInfo.isPdf) {
      setPreviewFile(fileInfo);
    }
  };

  // Get direct file URL with auth
  const getAuthenticatedFileUrl = (storagePath: string): string => {
    return FileService.getDirectFileUrl(storagePath);
  };

  if (!storagePaths || storagePaths.length === 0) {
    return (
      <div className="text-sm text-gray-500 dark:text-gray-400 py-2">
        No files attached
      </div>
    );
  }

  const files = storagePaths.map(parseFileInfo);

  return (
    <div className={className}>
      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3">
        {files.map((fileInfo) => (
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
              {/* Preview Button */}
              {showPreview && (fileInfo.isImage || fileInfo.isPdf) && (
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

      {/* Preview Modal */}
      {previewFile && (
        <div className="fixed inset-0 bg-black bg-opacity-75 flex items-center justify-center z-50 p-4">
          <div className="relative max-w-4xl max-h-full bg-white dark:bg-gray-900 rounded-lg overflow-hidden">
            {/* Header */}
            <div className="flex items-center justify-between p-4 border-b border-gray-200 dark:border-gray-700">
              <h3 className="text-lg font-semibold text-gray-900 dark:text-white truncate">
                {previewFile.filename}
              </h3>
              <button
                onClick={() => setPreviewFile(null)}
                className="p-2 text-gray-400 hover:text-gray-600 dark:hover:text-gray-300 rounded-lg hover:bg-gray-100 dark:hover:bg-gray-800"
              >
                <span className="material-symbols-outlined">close</span>
              </button>
            </div>

            {/* Content */}
            <div className="p-4 max-h-[80vh] overflow-auto">
              {previewFile.isImage && (
                <img
                  src={getAuthenticatedFileUrl(previewFile.storagePath)}
                  alt={previewFile.filename}
                  className="max-w-full h-auto rounded"
                  onError={(e) => {
                    console.error('Image load error:', e);
                    alert('Failed to load image preview');
                    setPreviewFile(null);
                  }}
                />
              )}

              {previewFile.isPdf && (
                <iframe
                  src={getAuthenticatedFileUrl(previewFile.storagePath)}
                  className="w-full h-[70vh] border-0 rounded"
                  title={previewFile.filename}
                  onError={(e) => {
                    console.error('PDF load error:', e);
                    alert('Failed to load PDF preview');
                    setPreviewFile(null);
                  }}
                />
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

export default DirectFileViewer;
