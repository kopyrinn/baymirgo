import { useQuery } from '@tanstack/react-query';
import { FileService, FileWithURL } from '@/services/files';

// Query keys for files
export const fileKeys = {
  all: ['files'] as const,
  byPaths: (paths: string[]) => [...fileKeys.all, 'by-paths', paths] as const,
};

// Get files by storage paths
export function useFilesByPaths(paths: string[], enabled = true) {
  return useQuery({
    queryKey: fileKeys.byPaths(paths),
    queryFn: () => FileService.getFilesByPaths(paths),
    select: (data) => data.data,
    enabled: enabled && paths.length > 0,
    staleTime: 5 * 60 * 1000, // 5 minutes
    gcTime: 10 * 60 * 1000, // 10 minutes
  });
}

// Custom hook for request attachments
export function useRequestAttachments(attachmentPaths: string[]) {
  return useFilesByPaths(attachmentPaths, attachmentPaths.length > 0);
}
