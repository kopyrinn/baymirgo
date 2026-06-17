'use client';

import React from 'react';
import Link from 'next/link';
import { usePathname } from 'next/navigation';
import { useAuth } from '@/contexts/AuthContext';
import { cn } from '@/lib/utils';
import { UserRole } from '@/types';

interface NavigationItem {
  id: string;
  label: string;
  href: string;
  icon?: string;
  roles?: UserRole[];
  badge?: string | number;
}

interface NavigationProps {
  items: NavigationItem[];
  className?: string;
  variant?: 'horizontal' | 'vertical';
}

const Navigation: React.FC<NavigationProps> = ({
  items,
  className,
  variant = 'horizontal',
}) => {
  const pathname = usePathname();
  const { user } = useAuth();

  const isItemVisible = (item: NavigationItem) => {
    if (!item.roles || !user) return true;
    return item.roles.includes(user.role);
  };

  const isItemActive = (item: NavigationItem): boolean => {
    if (pathname === item.href) return true;
    // Check if current path starts with item href (for nested routes)
    if (item.href !== '/' && pathname.startsWith(item.href)) return true;
    return false;
  };

  const visibleItems = items.filter(isItemVisible);

  if (variant === 'horizontal') {
    return (
      <nav className={cn('flex items-center gap-8', className)}>
        {visibleItems.map((item) => {
          const isActive = isItemActive(item);
          
          return (
            <Link
              key={item.id}
              href={item.href}
              className={cn(
                'flex items-center gap-2 text-sm font-medium transition-colors relative whitespace-nowrap flex-shrink-0',
                'hover:text-primary dark:hover:text-primary',
                isActive
                  ? 'text-primary font-bold'
                  : 'text-text-muted-light dark:text-text-muted-dark'
              )}
            >
              {item.icon && (
                <span className="material-symbols-outlined text-sm flex-shrink-0">
                  {item.icon}
                </span>
              )}
              <span className="whitespace-nowrap">{item.label}</span>
              {item.badge && (
                <span className="ml-1 inline-flex items-center justify-center px-2 py-0.5 text-xs font-medium bg-primary text-white rounded-full">
                  {item.badge}
                </span>
              )}
            </Link>
          );
        })}
      </nav>
    );
  }

  // Vertical variant
  return (
    <nav className={cn('flex flex-col space-y-1', className)}>
      {visibleItems.map((item) => {
        const isActive = isItemActive(item);
        
        return (
          <Link
            key={item.id}
            href={item.href}
            className={cn(
              'flex items-center gap-3 px-3 py-2 rounded-lg text-sm font-medium transition-all duration-200',
              'hover:bg-background-light dark:hover:bg-background-dark',
              isActive
                ? 'bg-primary/10 text-primary border-r-2 border-primary'
                : 'text-text-light dark:text-text-dark'
            )}
          >
            {item.icon && (
              <span className="material-symbols-outlined text-lg flex-shrink-0">
                {item.icon}
              </span>
            )}
            <span className="flex-1 truncate">{item.label}</span>
            {item.badge && (
              <span className="inline-flex items-center justify-center px-2 py-0.5 text-xs font-medium bg-primary text-white rounded-full">
                {item.badge}
              </span>
            )}
          </Link>
        );
      })}
    </nav>
  );
};

export default Navigation;
