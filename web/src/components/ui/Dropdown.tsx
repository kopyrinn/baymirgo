'use client';

import React, { useState, useRef, useEffect } from 'react';
import { cn } from '@/lib/utils';

interface DropdownProps {
  trigger: React.ReactNode;
  children: React.ReactNode;
  align?: 'left' | 'right' | 'center';
  className?: string;
  contentClassName?: string;
}

const Dropdown: React.FC<DropdownProps> = ({
  trigger,
  children,
  align = 'left',
  className,
  contentClassName,
}) => {
  const [isOpen, setIsOpen] = useState(false);
  const dropdownRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    const handleClickOutside = (event: MouseEvent) => {
      if (dropdownRef.current && !dropdownRef.current.contains(event.target as Node)) {
        setIsOpen(false);
      }
    };

    const handleEscape = (event: KeyboardEvent) => {
      if (event.key === 'Escape') {
        setIsOpen(false);
      }
    };

    if (isOpen) {
      document.addEventListener('mousedown', handleClickOutside);
      document.addEventListener('keydown', handleEscape);
    }

    return () => {
      document.removeEventListener('mousedown', handleClickOutside);
      document.removeEventListener('keydown', handleEscape);
    };
  }, [isOpen]);

  const alignClasses = {
    left: 'left-0',
    right: 'right-0',
    center: 'left-1/2 -translate-x-1/2',
  };

  return (
    <div ref={dropdownRef} className={cn('relative inline-block', className)}>
      <div onClick={() => setIsOpen(!isOpen)} className="cursor-pointer">
        {trigger}
      </div>
      
      {isOpen && (
        <div
          className={cn(
            'absolute top-full mt-2 z-50 min-w-48',
            'bg-surface-light dark:bg-surface-dark',
            'border border-border-light dark:border-border-dark',
            'rounded-lg shadow-lg',
            'py-1',
            alignClasses[align],
            contentClassName
          )}
        >
          {children}
        </div>
      )}
    </div>
  );
};

// Dropdown Item component
interface DropdownItemProps extends React.ButtonHTMLAttributes<HTMLButtonElement> {
  icon?: React.ReactNode;
  destructive?: boolean;
}

const DropdownItem = React.forwardRef<HTMLButtonElement, DropdownItemProps>(
  ({ className, icon, destructive = false, children, ...props }, ref) => {
    const classes = cn(
      'flex w-full items-center gap-3 px-4 py-2 text-sm text-left',
      'hover:bg-background-light dark:hover:bg-background-dark',
      'transition-colors duration-150',
      'disabled:opacity-50 disabled:cursor-not-allowed',
      destructive
        ? 'text-error hover:bg-error/10'
        : 'text-text-light dark:text-text-dark',
      className
    );

    return (
      <button ref={ref} className={classes} {...props}>
        {icon && <span className="flex-shrink-0">{icon}</span>}
        {children}
      </button>
    );
  }
);

DropdownItem.displayName = 'DropdownItem';

// Dropdown Separator component
const DropdownSeparator: React.FC<{ className?: string }> = ({ className }) => {
  return (
    <div
      className={cn(
        'my-1 h-px bg-border-light dark:bg-border-dark',
        className
      )}
    />
  );
};

export { Dropdown, DropdownItem, DropdownSeparator };
