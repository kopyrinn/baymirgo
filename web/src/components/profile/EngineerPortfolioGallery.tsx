'use client';

import type { ReactNode } from 'react';
import { Button } from '@/components/ui';
import { cn } from '@/lib/utils';
import { FileInfo, FileService } from '@/services/files';

export interface PendingPortfolioPhoto {
  id: string;
  name: string;
  previewUrl: string;
  file?: File;
}

interface EngineerPortfolioGalleryProps {
  photos: FileInfo[];
  pendingPhotos?: PendingPortfolioPhoto[];
  isLoading?: boolean;
  editable?: boolean;
  deletingFileIds?: Array<string | number>;
  emptyMessage?: string;
  className?: string;
  onDelete?: (photo: FileInfo) => void;
  onRemovePending?: (photoId: string) => void;
}

function ImageCard({ title, src, action }: { title: string; src: string; action?: ReactNode }) {
  return (
    <div className="overflow-hidden rounded-2xl border border-white/10 bg-white/5">
      <div className="relative aspect-[4/3] bg-black/20">
        <img src={src} alt={title} className="h-full w-full object-cover" />
        {action && <div className="absolute top-3 right-3">{action}</div>}
      </div>
      <div className="border-t border-white/10 px-3 py-2">
        <p className="text-text-muted-dark truncate text-sm">{title}</p>
      </div>
    </div>
  );
}

export default function EngineerPortfolioGallery({
  photos,
  pendingPhotos = [],
  isLoading = false,
  editable = false,
  deletingFileIds = [],
  emptyMessage = 'Пока нет загруженных фотографий.',
  className,
  onDelete,
  onRemovePending,
}: EngineerPortfolioGalleryProps) {
  if (isLoading && photos.length === 0 && pendingPhotos.length === 0) {
    return (
      <div
        className={cn(
          'text-text-muted-dark rounded-2xl border border-white/10 bg-white/5 px-4 py-5 text-sm',
          className
        )}
      >
        Загружаем фотографии портфолио...
      </div>
    );
  }

  if (photos.length === 0 && pendingPhotos.length === 0) {
    return (
      <div
        className={cn(
          'text-text-muted-dark rounded-2xl border border-dashed border-white/10 bg-white/5 px-4 py-5 text-sm',
          className
        )}
      >
        {emptyMessage}
      </div>
    );
  }

  return (
    <div className={cn('grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-3', className)}>
      {photos.map(photo => {
        const isDeleting = deletingFileIds.includes(photo.id);

        return (
          <ImageCard
            key={photo.id}
            title={photo.original_name}
            src={FileService.getDirectFileUrl(photo.storage_path)}
            action={
              editable && onDelete ? (
                <Button
                  size="sm"
                  variant="outline"
                  className="border-red-500/40 bg-black/40 text-red-200 hover:bg-red-500/20"
                  onClick={() => onDelete(photo)}
                  disabled={isDeleting}
                >
                  {isDeleting ? 'Удаляем...' : 'Удалить'}
                </Button>
              ) : undefined
            }
          />
        );
      })}

      {pendingPhotos.map(photo => (
        <ImageCard
          key={photo.id}
          title={`${photo.name} · ждёт загрузки`}
          src={photo.previewUrl}
          action={
            editable && onRemovePending ? (
              <Button
                size="sm"
                variant="outline"
                className="bg-black/40"
                onClick={() => onRemovePending(photo.id)}
              >
                Убрать
              </Button>
            ) : undefined
          }
        />
      ))}
    </div>
  );
}
