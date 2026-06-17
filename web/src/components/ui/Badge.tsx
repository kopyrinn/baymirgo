import React from 'react';
import { cn } from '@/lib/utils';

interface BadgeProps extends React.HTMLAttributes<HTMLSpanElement> {
  variant?: 'default' | 'primary' | 'secondary' | 'success' | 'warning' | 'error' | 'info' | 'outline';
  size?: 'sm' | 'md' | 'lg';
  icon?: React.ReactNode;
  dot?: boolean;
}

const Badge = React.forwardRef<HTMLSpanElement, BadgeProps>(
  (
    {
      className,
      variant = 'default',
      size = 'md',
      icon,
      dot = false,
      children,
      ...props
    },
    ref
  ) => {
    const baseClasses = [
      'inline-flex items-center font-medium rounded-full transition-colors',
      'whitespace-nowrap',
    ];

    const variantClasses = {
      default: [
        'bg-background-light dark:bg-background-dark',
        'text-text-light dark:text-text-dark',
        'border border-border-light dark:border-border-dark',
      ],
      primary: [
        'bg-primary text-white',
      ],
      secondary: [
        'bg-surface-light dark:bg-surface-dark text-text-muted-light dark:text-text-muted-dark',
        'border border-border-light dark:border-border-dark',
      ],
      success: [
        'bg-success/10 text-success',
        'border border-success/20',
      ],
      warning: [
        'bg-warning/10 text-warning',
        'border border-warning/20',
      ],
      error: [
        'bg-error/10 text-error',
        'border border-error/20',
      ],
      info: [
        'bg-info/10 text-info',
        'border border-info/20',
      ],
      outline: [
        'bg-transparent text-text-light dark:text-text-dark',
        'border border-border-light dark:border-border-dark',
      ],
    };

    const sizeClasses = {
      sm: dot ? 'h-2 w-2' : 'px-2 py-0.5 text-xs gap-1',
      md: dot ? 'h-2.5 w-2.5' : 'px-2.5 py-1 text-xs gap-1.5',
      lg: dot ? 'h-3 w-3' : 'px-3 py-1.5 text-sm gap-2',
    };

    const classes = cn(
      baseClasses,
      variantClasses[variant],
      sizeClasses[size],
      dot && 'rounded-full',
      className
    );

    if (dot) {
      return <span ref={ref} className={classes} {...props} />;
    }

    return (
      <span ref={ref} className={classes} {...props}>
        {icon && <span className="flex-shrink-0">{icon}</span>}
        {children}
      </span>
    );
  }
);

Badge.displayName = 'Badge';

export default Badge;
