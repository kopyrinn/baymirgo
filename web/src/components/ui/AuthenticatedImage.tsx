'use client';

import React, { useState, useEffect } from 'react';
import { FileService } from '@/services/files';

interface AuthenticatedImageProps {
  storagePath: string;
  alt: string;
  className?: string;
  fallback?: React.ReactNode;
  onClick?: () => void;
  onError?: () => void;
}

const AuthenticatedImage: React.FC<AuthenticatedImageProps> = ({
  storagePath,
  alt,
  className = '',
  fallback,
  onClick,
  onError
}) => {
  const [imageSrc, setImageSrc] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(false);

  useEffect(() => {
    const loadImage = async () => {
      try {
        setLoading(true);
        setError(false);

        const token = localStorage.getItem('baimir_token');
        if (!token) {
          throw new Error('No authentication token');
        }

        const response = await fetch(FileService.getDirectFileUrl(storagePath), {
          headers: {
            'Authorization': `Bearer ${token}`,
          },
        });

        if (!response.ok) {
          throw new Error(`HTTP error! status: ${response.status}`);
        }

        const blob = await response.blob();
        const url = URL.createObjectURL(blob);
        setImageSrc(url);
      } catch (err) {
        console.error('Failed to load authenticated image:', err);
        setError(true);
        onError?.();
      } finally {
        setLoading(false);
      }
    };

    loadImage();

    // Cleanup function to revoke object URL
    return () => {
      if (imageSrc) {
        URL.revokeObjectURL(imageSrc);
      }
    };
  }, [storagePath]);

  if (loading) {
    return (
      <div className={`flex items-center justify-center bg-gray-100 dark:bg-gray-800 ${className}`}>
        <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-primary"></div>
      </div>
    );
  }

  if (error || !imageSrc) {
    return fallback || (
      <div className={`flex items-center justify-center bg-gray-100 dark:bg-gray-800 ${className}`}>
        <span className="text-gray-400 dark:text-gray-500 text-sm">Failed to load image</span>
      </div>
    );
  }

  return (
    <img
      src={imageSrc}
      alt={alt}
      className={className}
      onClick={onClick}
      onError={() => {
        setError(true);
        onError?.();
      }}
    />
  );
};

export default AuthenticatedImage;
