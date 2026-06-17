'use client';

import React, { useState, useEffect } from 'react';
import { AuthService } from '@/services/auth';

interface MachineImageProps {
  storagePath: string;
  alt: string;
  className?: string;
  onClick?: () => void;
}

const API_BASE_URL = process.env.NEXT_PUBLIC_API_URL || '/api/v1';

export default function MachineImage({ storagePath, alt, className = '', onClick }: MachineImageProps) {
  const [imageUrl, setImageUrl] = useState<string | null>(null);
  const [isLoading, setIsLoading] = useState(true);
  const [hasError, setHasError] = useState(false);

  useEffect(() => {
    let isMounted = true;

    const loadImage = async () => {
      const token = AuthService.getToken();

      if (!token || !storagePath) {
        setHasError(true);
        setIsLoading(false);
        return;
      }

      try {
        const response = await fetch(`${API_BASE_URL}/files/serve/${encodeURIComponent(storagePath)}`, {
          headers: {
            'Authorization': `Bearer ${token}`,
          },
        });

        if (!response.ok) {
          throw new Error(`HTTP error! status: ${response.status}`);
        }

        const blob = await response.blob();
        const url = URL.createObjectURL(blob);
        
        if (isMounted) {
          setImageUrl(url);
          setIsLoading(false);
        }
      } catch (error) {
        console.error('Failed to load machine image:', error);
        if (isMounted) {
          setHasError(true);
          setIsLoading(false);
        }
      }
    };

    loadImage();

    return () => {
      isMounted = false;
      if (imageUrl) {
        URL.revokeObjectURL(imageUrl);
      }
    };
  }, [storagePath]);

  // Cleanup on unmount
  useEffect(() => {
    return () => {
      if (imageUrl) {
        URL.revokeObjectURL(imageUrl);
      }
    };
  }, [imageUrl]);

  if (isLoading) {
    return (
      <div className={`bg-gray-200 dark:bg-gray-600 rounded-lg flex items-center justify-center ${className}`}>
        <div className="animate-spin rounded-full h-6 w-6 border-2 border-blue-500 border-t-transparent"></div>
      </div>
    );
  }

  if (hasError || !imageUrl) {
    return (
      <div className={`bg-gray-200 dark:bg-gray-600 rounded-lg flex items-center justify-center ${className}`}>
        <div className="text-center">
          <span className="material-symbols-outlined text-gray-400 text-lg">broken_image</span>
          <p className="text-xs text-gray-500 dark:text-gray-400 mt-1">Failed to load</p>
        </div>
      </div>
    );
  }

  return (
    <img
      src={imageUrl}
      alt={alt}
      className={className}
      onClick={onClick}
      onError={() => setHasError(true)}
    />
  );
}
