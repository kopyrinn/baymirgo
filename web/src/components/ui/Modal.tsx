'use client';

import React, { useEffect } from 'react';
import { cn } from '@/lib/utils';
import Button from './Button';

interface ModalProps {
  isOpen: boolean;
  onClose: () => void;
  title?: string;
  description?: string;
  children: React.ReactNode;
  size?: 'sm' | 'md' | 'lg' | 'xl' | 'compact' | 'full';
  className?: string;
  overlayClassName?: string;
  closeOnOverlayClick?: boolean;
  showCloseButton?: boolean;
}

const Modal: React.FC<ModalProps> = ({
  isOpen,
  onClose,
  title,
  description,
  children,
  size = 'md',
  className,
  overlayClassName,
  closeOnOverlayClick = true,
  showCloseButton = true,
}) => {
  useEffect(() => {
    const handleEscape = (event: KeyboardEvent) => {
      if (event.key === 'Escape') {
        onClose();
      }
    };

    if (isOpen) {
      document.addEventListener('keydown', handleEscape);
      document.body.style.overflow = 'hidden';
    }

    return () => {
      document.removeEventListener('keydown', handleEscape);
      document.body.style.overflow = 'unset';
    };
  }, [isOpen, onClose]);

  if (!isOpen) return null;

  const sizeClasses = {
    sm: 'max-w-md',
    md: 'max-w-lg',
    lg: 'max-w-2xl',
    xl: 'max-w-4xl',
    compact: 'max-w-5xl',
    full: 'max-w-full mx-4',
  };

  const handleOverlayClick = (e: React.MouseEvent) => {
    if (e.target === e.currentTarget && closeOnOverlayClick) {
      onClose();
    }
  };

  return (
    <div
      className={cn(
        'fixed inset-0 z-50 flex items-center justify-center p-4',
        'bg-black/50 backdrop-blur-sm',
        overlayClassName
      )}
      onClick={handleOverlayClick}
    >
      <div
        className={cn(
          'relative w-full rounded-xl',
          'bg-surface-light dark:bg-surface-dark',
          'border border-border-light dark:border-border-dark',
          'shadow-xl',
          size === 'compact' ? 'max-h-[84vh] overflow-hidden' : 'max-h-[90vh] overflow-hidden',
          sizeClasses[size],
          className
        )}
      >
        {/* Header */}
        {(title || showCloseButton) && (
          <div
            className={cn(
              'flex items-center justify-between border-b border-border-light dark:border-border-dark',
              size === 'compact' ? 'p-4 sm:p-5' : 'p-6'
            )}
          >
            <div>
              {title && (
                <h2 className="text-lg font-semibold text-text-light dark:text-text-dark">
                  {title}
                </h2>
              )}
              {description && (
                <p className="mt-1 text-sm text-text-muted-light dark:text-text-muted-dark">
                  {description}
                </p>
              )}
            </div>
            
            {showCloseButton && (
              <Button
                variant="ghost"
                size="sm"
                onClick={onClose}
                className="flex-shrink-0"
              >
                <span className="material-symbols-outlined text-lg">close</span>
              </Button>
            )}
          </div>
        )}

        {/* Content */}
        <div
          className={cn(
            'overflow-y-auto',
            size === 'compact' ? 'max-h-[calc(84vh-4.5rem)]' : 'max-h-[calc(90vh-8rem)]'
          )}
        >
          {children}
        </div>
      </div>
    </div>
  );
};

// Modal Content component
type ModalContentProps = React.HTMLAttributes<HTMLDivElement>;

const ModalContent = React.forwardRef<HTMLDivElement, ModalContentProps>(
  ({ className, ...props }, ref) => {
    return (
      <div
        ref={ref}
        className={cn('p-6', className)}
        {...props}
      />
    );
  }
);

ModalContent.displayName = 'ModalContent';

// Modal Footer component
type ModalFooterProps = React.HTMLAttributes<HTMLDivElement>;

const ModalFooter = React.forwardRef<HTMLDivElement, ModalFooterProps>(
  ({ className, ...props }, ref) => {
    return (
      <div
        ref={ref}
        className={cn(
          'flex items-center justify-end gap-3 p-6',
          'border-t border-border-light dark:border-border-dark',
          className
        )}
        {...props}
      />
    );
  }
);

ModalFooter.displayName = 'ModalFooter';

export { Modal, ModalContent, ModalFooter };
