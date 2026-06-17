import React from 'react';
import Link from 'next/link';
import { cn } from '@/lib/utils';

interface BreadcrumbItem {
  label: string;
  href?: string;
  icon?: React.ReactNode;
}

interface BreadcrumbsProps {
  items: BreadcrumbItem[];
  className?: string;
  separator?: React.ReactNode;
}

const Breadcrumbs: React.FC<BreadcrumbsProps> = ({
  items,
  className,
  separator = <span className="material-symbols-outlined text-sm">chevron_right</span>,
}) => {
  if (!items.length) return null;

  return (
    <nav
      className={cn(
        'flex items-center space-x-2 text-sm',
        className
      )}
      aria-label="Breadcrumb"
    >
      <ol className="flex items-center space-x-2">
        {items.map((item, index) => {
          const isLast = index === items.length - 1;

          return (
            <li key={index} className="flex items-center space-x-2">
              {index > 0 && (
                <span className="text-text-muted-light dark:text-text-muted-dark">
                  {separator}
                </span>
              )}
              
              <div className="flex items-center gap-1.5">
                {item.icon && (
                  <span className="flex-shrink-0 text-text-muted-light dark:text-text-muted-dark">
                    {item.icon}
                  </span>
                )}
                
                {isLast || !item.href ? (
                  <span
                    className={cn(
                      'font-medium',
                      isLast
                        ? 'text-text-light dark:text-text-dark'
                        : 'text-text-muted-light dark:text-text-muted-dark'
                    )}
                  >
                    {item.label}
                  </span>
                ) : (
                  <Link
                    href={item.href}
                    className="text-text-muted-light dark:text-text-muted-dark hover:text-primary transition-colors"
                  >
                    {item.label}
                  </Link>
                )}
              </div>
            </li>
          );
        })}
      </ol>
    </nav>
  );
};

export default Breadcrumbs;
