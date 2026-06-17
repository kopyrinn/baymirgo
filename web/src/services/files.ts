import { apiClient } from '@/lib/api';
import { ApiResponse } from '@/types';

export interface FileInfo {
  id: number;
  original_name: string;
  storage_name: string;
  storage_path: string;
  mime_type: string;
  file_type: 'image' | 'document' | 'video' | 'audio' | 'other';
  size: number;
  status: 'active' | 'archived' | 'deleted' | 'corrupted';
  uploader_id: number;
  entity_type: string;
  entity_id: number;
  description: string;
  tags: string[];
  metadata: string;
  created_at: string;
  updated_at: string;
}

export interface FileWithURL {
  file: FileInfo;
  url: string;
}

export interface FilesByPathsResponse {
  files: FileWithURL[];
  count: number;
}

export interface EntityFilesResponse {
  files: FileInfo[];
  total?: number;
  limit?: number;
  offset?: number;
}

export interface UploadEntityFileOptions {
  entityType: string;
  entityId: string | number;
  description?: string;
  tags?: string[];
}

export class FileService {
  // Get files by storage paths
  static async getFilesByPaths(paths: string[]): Promise<ApiResponse<FilesByPathsResponse>> {
    try {
      if (!paths || paths.length === 0) {
        throw new Error('At least one file path is required');
      }

      if (paths.length > 50) {
        throw new Error('Maximum 50 file paths allowed');
      }

      return await apiClient.post<FilesByPathsResponse>('/files/by-paths', {
        paths,
      });
    } catch (error: any) {
      throw new Error(
        error.response?.data?.error || error.message || 'Failed to get files by paths'
      );
    }
  }

  // Get files attached to a specific entity
  static async getEntityFiles(
    entityType: string,
    entityId: string | number,
    limit = 50,
    offset = 0
  ): Promise<ApiResponse<FileInfo[]>> {
    try {
      const response = await apiClient.get<EntityFilesResponse>(
        `/entities/${entityType}/${entityId}/files?limit=${limit}&offset=${offset}`
      );
      const payload = response.data as EntityFilesResponse | undefined;

      return {
        success: true,
        data: Array.isArray(payload?.files) ? payload.files : [],
        message: response.message || 'Success',
      };
    } catch (error: any) {
      throw new Error(error.response?.data?.error || error.message || 'Failed to get entity files');
    }
  }

  // Upload file for a specific entity
  static async uploadEntityFile(
    file: File,
    options: UploadEntityFileOptions
  ): Promise<ApiResponse<FileInfo>> {
    try {
      const formData = new FormData();
      formData.append('file', file);
      formData.append('entity_type', options.entityType);
      formData.append('entity_id', String(options.entityId));

      if (options.description) {
        formData.append('description', options.description);
      }

      options.tags?.forEach(tag => {
        formData.append('tags', tag);
      });

      const response = (await apiClient.upload('/files', formData)) as {
        file?: FileInfo;
        message?: string;
      };
      const payload = response.file;

      if (!payload) {
        throw new Error('Failed to upload file');
      }

      return {
        success: true,
        data: payload,
        message: response.message || 'File uploaded successfully',
      };
    } catch (error: any) {
      throw new Error(error.response?.data?.error || error.message || 'Failed to upload file');
    }
  }

  // Delete file by ID
  static async deleteFile(id: string | number): Promise<ApiResponse<void>> {
    try {
      return await apiClient.delete<void>(`/files/${id}`);
    } catch (error: any) {
      throw new Error(error.response?.data?.error || error.message || 'Failed to delete file');
    }
  }

  // Get direct file URL for serving
  static getDirectFileUrl(storagePath: string): string {
    return `${process.env.NEXT_PUBLIC_API_URL}/files/serve/${encodeURIComponent(storagePath)}`;
  }

  // Download file directly
  static async downloadFile(storagePath: string, filename?: string): Promise<void> {
    try {
      const token = localStorage.getItem('baimir_token');
      const response = await fetch(this.getDirectFileUrl(storagePath), {
        headers: {
          Authorization: `Bearer ${token}`,
        },
      });

      if (!response.ok) {
        throw new Error(`HTTP error! status: ${response.status}`);
      }

      const blob = await response.blob();
      const url = window.URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.style.display = 'none';
      a.href = url;
      a.download = filename || storagePath.split('/').pop() || 'download';
      document.body.appendChild(a);
      a.click();
      window.URL.revokeObjectURL(url);
      document.body.removeChild(a);
    } catch (error: any) {
      throw new Error(error.message || 'Failed to download file');
    }
  }

  // Helper method to format file size
  static formatFileSize(bytes: number): string {
    if (bytes === 0) return '0 Bytes';
    const k = 1024;
    const sizes = ['Bytes', 'KB', 'MB', 'GB'];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i];
  }

  // Helper method to get file icon based on type
  static getFileIcon(fileType: string, mimeType: string): string {
    switch (fileType) {
      case 'image':
        return '🖼️';
      case 'document':
        if (mimeType === 'application/pdf') return '📄';
        if (mimeType.includes('word') || mimeType.includes('document')) return '📝';
        return '📄';
      case 'video':
        return '🎥';
      case 'audio':
        return '🎵';
      default:
        return '📎';
    }
  }

  // Helper method to check if file is an image
  static isImage(fileType: string): boolean {
    return fileType === 'image';
  }

  // Helper method to check if file can be previewed
  static canPreview(fileType: string, mimeType: string): boolean {
    if (fileType === 'image') return true;
    if (mimeType === 'application/pdf') return true;
    return false;
  }
}
