'use client';

import React, { useState } from 'react';
import { FileWithURL, FileService } from '@/services/files';
import { cn } from '@/lib/utils';

interface FileViewerProps {
  files: FileWithURL[];
  className?: string;
  showPreview?: boolean;
  maxPreviewSize?: number; // in MB
}

const FileViewer: React.FC<FileViewerProps> = ({
  files,
  className,
  showPreview = true,
  maxPreviewSize = 10
}) => {
  const [selectedFile, setSelectedFile] = useState<FileWithURL | null>(null);
  const [previewError, setPreviewError] = useState<string>('');

  const handleFileClick = (file: FileWithURL) => {
    if (showPreview && FileService.canPreview(file.file.file_type, file.file.mime_type)) {
      // Check file size for preview
      const fileSizeMB = file.file.size / (1024 * 1024);
      if (fileSizeMB > maxPreviewSize) {
        setPreviewError(`File too large for preview (${FileService.formatFileSize(file.file.size)}). Maximum preview size is ${maxPreviewSize}MB.`);
        return;
      }
      setSelectedFile(file);
      setPreviewError('');
    } else {
      // Download file
      window.open(file.url, '_blank');
    }
  };

  const closePreview = () => {
    setSelectedFile(null);
    setPreviewError('');
  };

  const downloadFile = (file: FileWithURL) => {
    const link = document.createElement('a');
    link.href = file.url;
    link.download = file.file.original_name;
    document.body.appendChild(link);
    link.click();
    document.body.removeChild(link);
  };

  if (!files || files.length === 0) {
    return (
      <div className={cn('text-center py-8 text-gray-500 dark:text-gray-400', className)}>
        <svg className="mx-auto h-12 w-12 text-gray-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" />
        </svg>
        <p className="mt-2">No files attached</p>
      </div>
    );
  }

  return (
    <div className={cn('space-y-3', className)}>
      {files.map((fileWithUrl, index) => {
        const { file } = fileWithUrl;
        const isImage = FileService.isImage(file.file_type);
        const canPreview = FileService.canPreview(file.file_type, file.mime_type);

        return (
          <div
            key={`${file.id}-${index}`}
            className="flex items-center justify-between p-3 bg-gray-50 dark:bg-gray-800 rounded-lg border border-gray-200 dark:border-gray-700 hover:bg-gray-100 dark:hover:bg-gray-700 transition-colors"
          >
            <div className="flex items-center gap-3 flex-1 min-w-0">
              <div className="w-10 h-10 flex items-center justify-center bg-primary/10 rounded-lg flex-shrink-0">
                {isImage ? (
                  <svg className="w-5 h-5 text-primary" fill="currentColor" viewBox="0 0 20 20">
                    <path fillRule="evenodd" d="M4 3a2 2 0 00-2 2v10a2 2 0 002 2h12a2 2 0 002-2V5a2 2 0 00-2-2H4zm12 12H4l4-8 3 6 2-4 3 6z" clipRule="evenodd" />
                  </svg>
                ) : (
                  <svg className="w-5 h-5 text-primary" fill="currentColor" viewBox="0 0 20 20">
                    <path fillRule="evenodd" d="M4 4a2 2 0 012-2h4.586A2 2 0 0112 2.586L15.414 6A2 2 0 0116 7.414V16a2 2 0 01-2 2H6a2 2 0 01-2-2V4z" clipRule="evenodd" />
                  </svg>
                )}
              </div>
              <div className="flex-1 min-w-0">
                <p className="text-sm font-medium text-gray-900 dark:text-gray-100 truncate">
                  {file.original_name}
                </p>
                <div className="flex items-center gap-2 text-xs text-gray-500 dark:text-gray-400">
                  <span>{FileService.formatFileSize(file.size)}</span>
                  <span>•</span>
                  <span className="capitalize">{file.file_type}</span>
                  {canPreview && (
                    <>
                      <span>•</span>
                      <span className="text-primary">Preview available</span>
                    </>
                  )}
                </div>
              </div>
            </div>
            <div className="flex items-center gap-2">
              {canPreview && showPreview && (
                <button
                  onClick={() => handleFileClick(fileWithUrl)}
                  className="p-2 text-gray-400 hover:text-primary rounded-full hover:bg-gray-200 dark:hover:bg-gray-600"
                  title="Preview file"
                >
                  <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M15 12a3 3 0 11-6 0 3 3 0 016 0z" />
                    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M2.458 12C3.732 7.943 7.523 5 12 5c4.478 0 8.268 2.943 9.542 7-1.274 4.057-5.064 7-9.542 7-4.477 0-8.268-2.943-9.542-7z" />
                  </svg>
                </button>
              )}
              <button
                onClick={() => downloadFile(fileWithUrl)}
                className="p-2 text-gray-400 hover:text-primary rounded-full hover:bg-gray-200 dark:hover:bg-gray-600"
                title="Download file"
              >
                <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 10v6m0 0l-3-3m3 3l3-3m2 8H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" />
                </svg>
              </button>
            </div>
          </div>
        );
      })}

      {/* Preview Modal */}
      {selectedFile && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black bg-opacity-75">
          <div className="relative max-w-4xl max-h-full p-4">
            <button
              onClick={closePreview}
              className="absolute top-4 right-4 z-10 p-2 bg-black bg-opacity-50 text-white rounded-full hover:bg-opacity-75"
            >
              <svg className="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M6 18L18 6M6 6l12 12" />
              </svg>
            </button>
            
            {selectedFile.file.file_type === 'image' ? (
              <img
                src={selectedFile.url}
                alt={selectedFile.file.original_name}
                className="max-w-full max-h-full object-contain"
                onError={() => setPreviewError('Failed to load image')}
              />
            ) : selectedFile.file.mime_type === 'application/pdf' ? (
              <iframe
                src={selectedFile.url}
                title={selectedFile.file.original_name}
                className="w-full h-96 bg-white"
                onError={() => setPreviewError('Failed to load PDF')}
              />
            ) : null}
            
            <div className="absolute bottom-4 left-4 bg-black bg-opacity-50 text-white px-3 py-2 rounded">
              <p className="text-sm font-medium">{selectedFile.file.original_name}</p>
              <p className="text-xs">{FileService.formatFileSize(selectedFile.file.size)}</p>
            </div>
          </div>
        </div>
      )}

      {/* Error Message */}
      {previewError && (
        <div className="p-3 bg-red-50 dark:bg-red-900/20 border border-red-200 dark:border-red-800 rounded-lg">
          <p className="text-sm text-red-600 dark:text-red-400">{previewError}</p>
        </div>
      )}
    </div>
  );
};

export default FileViewer;
