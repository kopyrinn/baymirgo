import React from 'react';
import { cn } from '@/lib/utils';

interface ButtonProps extends React.ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: 'primary' | 'secondary' | 'outline' | 'ghost' | 'danger';
  size?: 'sm' | 'md' | 'lg';
  isLoading?: boolean;
  loading?: boolean;
  leftIcon?: React.ReactNode;
  rightIcon?: React.ReactNode;
}

const Button = React.forwardRef<HTMLButtonElement, ButtonProps>(
  (
    {
      className,
      variant = 'primary',
      size = 'md',
      isLoading = false,
      loading = false,
      leftIcon,
      rightIcon,
      children,
      disabled,
      ...props
    },
    ref
  ) => {
    const baseClasses = [
      'inline-flex items-center justify-center rounded-lg font-medium transition-all duration-200',
      'focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary',
      'disabled:opacity-50 disabled:cursor-not-allowed',
    ];

    const variantClasses = {
      primary: [
        'bg-primary text-white shadow-sm',
        'hover:bg-primary-dark hover:shadow-md',
        'active:bg-primary-dark active:scale-95',
      ],
      secondary: [
        'bg-surface-light dark:bg-surface-dark text-text-light dark:text-text-dark',
        'border border-border-light dark:border-border-dark shadow-sm',
        'hover:bg-background-light dark:hover:bg-background-dark hover:shadow-md',
        'active:scale-95',
      ],
      outline: [
        'bg-transparent text-primary border border-primary',
        'hover:bg-primary hover:text-white',
        'active:scale-95',
      ],
      ghost: [
        'bg-transparent text-text-light dark:text-text-dark',
        'hover:bg-background-light dark:hover:bg-background-dark',
        'active:scale-95',
      ],
      danger: [
        'bg-error text-white shadow-sm',
        'hover:bg-red-600 hover:shadow-md',
        'active:bg-red-600 active:scale-95',
      ],
    };

    const sizeClasses = {
      sm: 'px-3 py-1.5 text-sm gap-1.5',
      md: 'px-4 py-2 text-sm gap-2',
      lg: 'px-6 py-3 text-base gap-2.5',
    };

    const classes = cn(
      baseClasses,
      variantClasses[variant],
      sizeClasses[size],
      className
    );

    return (
      <button
        ref={ref}
        className={classes}
        disabled={disabled || isLoading || loading}
        {...props}
      >
        {isLoading || loading ? (
          <>
            <div className="h-4 w-4 animate-spin rounded-full border-2 border-current border-t-transparent" />
            Loading...
          </>
        ) : (
          <>
            {leftIcon && <span className="flex-shrink-0">{leftIcon}</span>}
            {children}
            {rightIcon && <span className="flex-shrink-0">{rightIcon}</span>}
          </>
        )}
      </button>
    );
  }
);

Button.displayName = 'Button';

export default Button;
