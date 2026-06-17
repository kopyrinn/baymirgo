import React from 'react';
import { cn } from '@/lib/utils';

interface CardProps extends React.HTMLAttributes<HTMLDivElement> {
  variant?: 'default' | 'outlined' | 'elevated';
  padding?: 'none' | 'sm' | 'md' | 'lg';
}

const Card = React.forwardRef<HTMLDivElement, CardProps>(
  ({ className, variant = 'default', padding = 'md', children, ...props }, ref) => {
    const baseClasses = [
      'rounded-xl transition-all duration-200',
    ];

    const variantClasses = {
      default: [
        'bg-surface-light dark:bg-surface-dark',
        'border border-border-light dark:border-border-dark',
      ],
      outlined: [
        'bg-transparent',
        'border-2 border-border-light dark:border-border-dark',
      ],
      elevated: [
        'bg-surface-light dark:bg-surface-dark',
        'shadow-lg shadow-black/5 dark:shadow-black/20',
        'border border-border-light/50 dark:border-border-dark/50',
      ],
    };

    const paddingClasses = {
      none: '',
      sm: 'p-4',
      md: 'p-6',
      lg: 'p-8',
    };

    const classes = cn(
      baseClasses,
      variantClasses[variant],
      paddingClasses[padding],
      className
    );

    return (
      <div ref={ref} className={classes} {...props}>
        {children}
      </div>
    );
  }
);

Card.displayName = 'Card';

// Card Header component
interface CardHeaderProps extends React.HTMLAttributes<HTMLDivElement> {
  title?: string;
  subtitle?: string;
  action?: React.ReactNode;
}

const CardHeader = React.forwardRef<HTMLDivElement, CardHeaderProps>(
  ({ className, title, subtitle, action, children, ...props }, ref) => {
    const classes = cn(
      'flex items-center justify-between',
      !children && 'pb-4 border-b border-border-light dark:border-border-dark',
      className
    );

    if (children) {
      return (
        <div ref={ref} className={classes} {...props}>
          {children}
        </div>
      );
    }

    return (
      <div ref={ref} className={classes} {...props}>
        <div className="space-y-1">
          {title && (
            <h3 className="text-lg font-semibold text-text-light dark:text-text-dark">
              {title}
            </h3>
          )}
          {subtitle && (
            <p className="text-sm text-text-muted-light dark:text-text-muted-dark">
              {subtitle}
            </p>
          )}
        </div>
        {action && <div className="flex-shrink-0">{action}</div>}
      </div>
    );
  }
);

CardHeader.displayName = 'CardHeader';

// Card Content component
type CardContentProps = React.HTMLAttributes<HTMLDivElement>;

const CardContent = React.forwardRef<HTMLDivElement, CardContentProps>(
  ({ className, ...props }, ref) => {
    const classes = cn('pt-4', className);

    return <div ref={ref} className={classes} {...props} />;
  }
);

CardContent.displayName = 'CardContent';

// Card Footer component
type CardFooterProps = React.HTMLAttributes<HTMLDivElement>;

const CardFooter = React.forwardRef<HTMLDivElement, CardFooterProps>(
  ({ className, ...props }, ref) => {
    const classes = cn(
      'pt-4 border-t border-border-light dark:border-border-dark',
      className
    );

    return <div ref={ref} className={classes} {...props} />;
  }
);

CardFooter.displayName = 'CardFooter';

export { Card, CardHeader, CardContent, CardFooter };
