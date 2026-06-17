'use client';

import React, { useState, useEffect } from 'react';
import Link from 'next/link';
import { usePathname } from 'next/navigation';
import { useAuth } from '@/contexts/AuthContext';
import { Button, Avatar, Dropdown, DropdownItem, DropdownSeparator } from '@/components/ui';
import { cn } from '@/lib/utils';
import { UserRole } from '@/types';
import { USER_ROLES, APP_CONFIG } from '@/constants';

interface NavigationItem {
  id: string;
  label: string;
  href: string;
  icon?: string;
  roles?: UserRole[];
  badge?: string | number;
}

interface MobileNavigationProps {
  items: NavigationItem[];
  className?: string;
}

const MobileNavigation: React.FC<MobileNavigationProps> = ({
  items,
  className,
}) => {
  const [isOpen, setIsOpen] = useState(false);
  const pathname = usePathname();
  const { user, logout } = useAuth();

  // Close menu when route changes
  useEffect(() => {
    setIsOpen(false);
  }, [pathname]);

  // Close menu on escape key
  useEffect(() => {
    const handleEscape = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        setIsOpen(false);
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
  }, [isOpen]);

  const isItemVisible = (item: NavigationItem) => {
    if (!item.roles || !user) return true;
    return item.roles.includes(user.role);
  };

  const isItemActive = (item: NavigationItem): boolean => {
    if (pathname === item.href) return true;
    if (item.href !== '/' && pathname.startsWith(item.href)) return true;
    return false;
  };

  const handleLogout = async () => {
    try {
      await logout();
      window.location.href = '/auth/login';
    } catch (error) {
      console.error('Logout error:', error);
    }
  };

  const visibleItems = items.filter(isItemVisible);

  return (
    <>
      {/* Mobile Header */}
      <header className={cn('lg:hidden flex items-center justify-between p-4 bg-surface-light dark:bg-surface-dark border-b border-border-light dark:border-border-dark', className)}>
        {/* Logo */}
        <Link href="/" className="flex items-center gap-2 text-primary">
          <img src="/baimir-logo.png" alt={APP_CONFIG.name} className="h-10 w-10 object-contain" />
          <h1 className="text-lg font-bold">{APP_CONFIG.name}</h1>
        </Link>

        {/* Menu Button */}
        <Button
          variant="ghost"
          size="sm"
          onClick={() => setIsOpen(true)}
          className="p-2"
        >
          <span className="material-symbols-outlined text-xl">menu</span>
        </Button>
      </header>

      {/* Mobile Menu Overlay */}
      {isOpen && (
        <div className="lg:hidden fixed inset-0 z-50 bg-black/50 backdrop-blur-sm">
          <div className="fixed inset-y-0 right-0 w-80 max-w-full bg-surface-light dark:bg-surface-dark shadow-xl">
            {/* Menu Header */}
            <div className="flex items-center justify-between p-4 border-b border-border-light dark:border-border-dark">
              <div className="flex items-center gap-2 text-primary">
                <img src="/baimir-logo.png" alt={APP_CONFIG.name} className="h-10 w-10 object-contain" />
                <h2 className="text-lg font-bold">{APP_CONFIG.name}</h2>
              </div>
              <Button
                variant="ghost"
                size="sm"
                onClick={() => setIsOpen(false)}
                className="p-2"
              >
                <span className="material-symbols-outlined text-xl">close</span>
              </Button>
            </div>

            {/* User Info */}
            {user && (
              <div className="p-4 border-b border-border-light dark:border-border-dark">
                <div className="flex items-center gap-3">
                  <Avatar
                    size="md"
                    fallback={`${user.firstName} ${user.lastName}`}
                    src={user.avatar}
                  />
                  <div>
                    <p className="font-medium text-text-light dark:text-text-dark">
                      {user.firstName} {user.lastName}
                    </p>
                    <p className="text-sm text-text-muted-light dark:text-text-muted-dark">
                      {USER_ROLES[user.role].label}
                    </p>
                  </div>
                </div>
              </div>
            )}

            {/* Navigation Items */}
            <nav className="flex-1 overflow-y-auto p-4">
              <div className="space-y-2">
                {visibleItems.map((item) => {
                  const isActive = isItemActive(item);
                  
                  return (
                    <Link
                      key={item.id}
                      href={item.href}
                      className={cn(
                        'flex items-center gap-3 px-3 py-3 rounded-lg text-sm font-medium transition-colors',
                        'hover:bg-background-light dark:hover:bg-background-dark',
                        isActive
                          ? 'bg-primary/10 text-primary'
                          : 'text-text-light dark:text-text-dark'
                      )}
                    >
                      {item.icon && (
                        <span className="material-symbols-outlined text-lg flex-shrink-0">
                          {item.icon}
                        </span>
                      )}
                      <span className="flex-1">{item.label}</span>
                      {item.badge && (
                        <span className="inline-flex items-center justify-center px-2 py-0.5 text-xs font-medium bg-primary text-white rounded-full">
                          {item.badge}
                        </span>
                      )}
                    </Link>
                  );
                })}
              </div>
            </nav>

            {/* Menu Footer */}
            {user && (
              <div className="p-4 border-t border-border-light dark:border-border-dark space-y-2">
                <Link
                  href="/profile"
                  className="flex items-center gap-3 px-3 py-2 rounded-lg text-sm font-medium text-text-light dark:text-text-dark hover:bg-background-light dark:hover:bg-background-dark transition-colors"
                >
                  <span className="material-symbols-outlined text-lg">person</span>
                  Profile
                </Link>
                
                <Link
                  href="/settings"
                  className="flex items-center gap-3 px-3 py-2 rounded-lg text-sm font-medium text-text-light dark:text-text-dark hover:bg-background-light dark:hover:bg-background-dark transition-colors"
                >
                  <span className="material-symbols-outlined text-lg">settings</span>
                  Settings
                </Link>
                
                <button
                  onClick={handleLogout}
                  className="flex items-center gap-3 px-3 py-2 rounded-lg text-sm font-medium text-error hover:bg-error/10 transition-colors w-full text-left"
                >
                  <span className="material-symbols-outlined text-lg">logout</span>
                  Sign Out
                </button>
              </div>
            )}
          </div>
        </div>
      )}
    </>
  );
};

export default MobileNavigation;
