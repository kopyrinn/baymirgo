'use client';

import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { FileInfo, FileService } from '@/services/files';

export const ENGINEER_PORTFOLIO_PUBLIC_TAG = 'public-engineer-portfolio';
export const ENGINEER_PORTFOLIO_MACHINE_TAG = 'engineer-machine-photo';

export const engineerPortfolioKeys = {
  all: ['engineer-portfolio'] as const,
  byEngineer: (engineerId: string | number) =>
    [...engineerPortfolioKeys.all, String(engineerId)] as const,
};

function isPortfolioImage(file: FileInfo): boolean {
  return (
    file.status === 'active' &&
    file.file_type === 'image' &&
    Array.isArray(file.tags) &&
    file.tags.includes(ENGINEER_PORTFOLIO_PUBLIC_TAG)
  );
}

function sortPortfolioFiles(files: FileInfo[]): FileInfo[] {
  return [...files].sort((left, right) => {
    return new Date(right.created_at).getTime() - new Date(left.created_at).getTime();
  });
}

export function useEngineerPortfolioFiles(engineerId?: string | number | null) {
  return useQuery({
    queryKey: engineerId ? engineerPortfolioKeys.byEngineer(engineerId) : engineerPortfolioKeys.all,
    enabled: Boolean(engineerId),
    staleTime: 60 * 1000,
    queryFn: async () => {
      const response = await FileService.getEntityFiles('user', String(engineerId), 24, 0);
      return sortPortfolioFiles((response.data ?? []).filter(isPortfolioImage));
    },
  });
}

export function useUploadEngineerPortfolioFiles() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async ({ engineerId, files }: { engineerId: string | number; files: File[] }) => {
      const uploadedFiles: FileInfo[] = [];

      for (const file of files) {
        const response = await FileService.uploadEntityFile(file, {
          entityType: 'user',
          entityId: engineerId,
          description: 'Engineer portfolio machine photo',
          tags: [ENGINEER_PORTFOLIO_PUBLIC_TAG, ENGINEER_PORTFOLIO_MACHINE_TAG],
        });

        if (response.data) {
          uploadedFiles.push(response.data);
        }
      }

      return uploadedFiles;
    },
    onSuccess: (_, { engineerId }) => {
      queryClient.invalidateQueries({
        queryKey: engineerPortfolioKeys.byEngineer(engineerId),
      });
    },
  });
}

export function useDeleteEngineerPortfolioFile() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async ({
      engineerId,
      fileId,
    }: {
      engineerId: string | number;
      fileId: string | number;
    }) => {
      await FileService.deleteFile(fileId);
      return { engineerId, fileId };
    },
    onSuccess: ({ engineerId }) => {
      queryClient.invalidateQueries({
        queryKey: engineerPortfolioKeys.byEngineer(engineerId),
      });
    },
  });
}
