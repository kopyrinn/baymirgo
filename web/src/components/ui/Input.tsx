import React from 'react';
import { cn } from '@/lib/utils';

interface InputProps extends React.InputHTMLAttributes<HTMLInputElement> {
  label?: string;
  error?: string;
  helperText?: string;
  leftIcon?: React.ReactNode;
  rightIcon?: React.ReactNode;
  isLoading?: boolean;
}

const Input = React.forwardRef<HTMLInputElement, InputProps>(
  (
    {
      className,
      type = 'text',
      label,
      error,
      helperText,
      leftIcon,
      rightIcon,
      isLoading,
      disabled,
      ...props
    },
    ref
  ) => {
    const inputClasses = cn(
      // Base styles
      'flex w-full rounded-lg border bg-surface-light dark:bg-surface-dark px-3 py-2 text-sm',
      'text-text-light dark:text-text-dark placeholder:text-text-muted-light dark:placeholder:text-text-muted-dark',
      'transition-colors duration-200',
      
      // Focus styles
      'focus:outline-none focus:ring-2 focus:ring-primary focus:border-transparent',
      
      // Error styles
      error
        ? 'border-error focus:ring-error'
        : 'border-border-light dark:border-border-dark',
      
      // Disabled styles
      'disabled:cursor-not-allowed disabled:opacity-50',
      
      // Icon padding
      leftIcon && 'pl-10',
      rightIcon && 'pr-10',
      
      className
    );

    return (
      <div className="space-y-1">
        {label && (
          <label className="block text-sm font-medium text-text-light dark:text-text-dark">
            {label}
            {props.required && <span className="ml-1 text-error">*</span>}
          </label>
        )}
        
        <div className="relative">
          {leftIcon && (
            <div className="absolute left-3 top-1/2 -translate-y-1/2 text-text-muted-light dark:text-text-muted-dark">
              {leftIcon}
            </div>
          )}
          
          <input
            ref={ref}
            type={type}
            className={inputClasses}
            disabled={disabled || isLoading}
            {...props}
          />
          
          {rightIcon && (
            <div className="absolute right-3 top-1/2 -translate-y-1/2 text-text-muted-light dark:text-text-muted-dark">
              {rightIcon}
            </div>
          )}
          
          {isLoading && (
            <div className="absolute right-3 top-1/2 -translate-y-1/2">
              <div className="h-4 w-4 animate-spin rounded-full border-2 border-primary border-t-transparent" />
            </div>
          )}
        </div>
        
        {error && (
          <p className="text-sm text-error flex items-center gap-1">
            <span className="material-symbols-outlined text-sm">error</span>
            {error}
          </p>
        )}
        
        {helperText && !error && (
          <p className="text-sm text-text-muted-light dark:text-text-muted-dark">
            {helperText}
          </p>
        )}
      </div>
    );
  }
);

Input.displayName = 'Input';

export default Input;
