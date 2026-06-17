'use client';

import React from 'react';
import Link from 'next/link';
import { useAuth } from '@/contexts/AuthContext';
import { useLanguage } from '@/contexts/LanguageContext';
import { Avatar, Button, Dropdown, DropdownItem, DropdownSeparator, SearchInput, LanguageSwitcher } from '@/components/ui';
import Navigation from './Navigation';
import NotificationsBell from './NotificationsBell';
import { APP_CONFIG } from '@/constants';
import { UserRole } from '@/types';

interface NavigationItem {
  id: string;
  label: string;
  href: string;
  icon?: string;
  roles?: UserRole[];
  badge?: string | number;
}

interface HeaderProps {
  title?: string;
  showUserMenu?: boolean;
  showNavigation?: boolean;
  showSearch?: boolean;
  actions?: React.ReactNode;
  onSearch?: (query: string) => void;
  navigationItems?: NavigationItem[];
}

const defaultNavigationItems: NavigationItem[] = [];

const Header: React.FC<HeaderProps> = ({
  showUserMenu = true,
  showNavigation = true,
  showSearch = true,
  actions,
  onSearch,
  navigationItems = defaultNavigationItems,
}) => {
  const { user, logout } = useAuth();
  const { t } = useLanguage();

  const handleLogout = async () => {
    try {
      await logout();
      window.location.href = '/auth/login';
    } catch (error) {
      console.error('Logout error:', error);
    }
  };

  const roleLabel: Record<string, string> = {
    admin: t.roles.admin,
    customer: t.roles.customer,
    engineer: t.roles.engineer,
  };

  return (
    <header className="flex w-full min-w-0 items-center justify-between gap-6 whitespace-nowrap border-b border-white/10 bg-surface-dark px-10 py-4">
      {/* Left side - Logo and Navigation */}
      <div className="flex min-w-0 flex-1 items-center gap-10 overflow-hidden">
        <Link href="/" className="flex flex-shrink-0 items-center gap-3 hover:opacity-80 transition-opacity">
          <img src="/baimir-logo.png" alt={APP_CONFIG.name} className="h-11 w-11 object-contain" />
          <h1 className="text-lg font-bold tracking-wide text-white">
            {APP_CONFIG.name}
          </h1>
        </Link>

        {showNavigation && user && (
          <Navigation
            items={navigationItems}
            variant="horizontal"
            className="min-w-0 overflow-x-auto scrollbar-hide"
          />
        )}
      </div>

      {/* Right side */}
      <div className="flex min-w-0 flex-shrink-0 items-center gap-4">
        <LanguageSwitcher />

        {showSearch && (
          <div className="relative w-56 flex-shrink-0">
            <SearchInput
              placeholder={t.header.search}
              onSearch={onSearch}
              className="w-full"
            />
          </div>
        )}

        {/* Notifications */}
        {user && <NotificationsBell />}

        {actions && (
          <>
            {actions}
            <div className="h-6 w-px bg-white/10" />
          </>
        )}

        {showUserMenu && user && (
          <Dropdown
            align="right"
            className="min-w-0 flex-shrink-0"
            trigger={
              <div className="flex max-w-52 min-w-0 items-center gap-3 cursor-pointer rounded-lg p-2 transition-colors hover:bg-white/5">
                <Avatar
                  size="sm"
                  fallback={`${user.firstName} ${user.lastName}`}
                  src={user.avatar}
                  className="flex-shrink-0"
                />
                <div className="min-w-0 text-left">
                  <p className="truncate text-sm font-medium text-white" title={`${user.firstName} ${user.lastName}`}>
                    {user.firstName} {user.lastName}
                  </p>
                  <p className="truncate text-xs text-white/50">
                    {roleLabel[user.role] ?? user.role}
                  </p>
                </div>
                <span className="material-symbols-outlined flex-shrink-0 text-sm text-white/50">
                  expand_more
                </span>
              </div>
            }
          >
            <DropdownItem
              icon={<span className="material-symbols-outlined text-sm">person</span>}
              onClick={() => window.location.href = '/profile'}
            >
              {t.header.profile}
            </DropdownItem>

            <DropdownItem
              icon={<span className="material-symbols-outlined text-sm">settings</span>}
              onClick={() => window.location.href = '/settings'}
            >
              {t.header.settings}
            </DropdownItem>

            {user.role === 'admin' && (
              <>
                <DropdownSeparator />
                <DropdownItem
                  icon={<span className="material-symbols-outlined text-sm">admin_panel_settings</span>}
                  onClick={() => window.location.href = '/admin'}
                >
                  {t.header.adminPanel}
                </DropdownItem>
              </>
            )}

            <DropdownSeparator />

            <DropdownItem
              icon={<span className="material-symbols-outlined text-sm">help</span>}
              onClick={() => window.location.href = '/help'}
            >
              {t.header.help}
            </DropdownItem>

            <DropdownSeparator />

            <DropdownItem
              icon={<span className="material-symbols-outlined text-sm">logout</span>}
              onClick={handleLogout}
              destructive
            >
              {t.header.signOut}
            </DropdownItem>
          </Dropdown>
        )}

        {!user && (
          <div className="flex items-center gap-2">
            <Button variant="ghost" size="sm" onClick={() => window.location.href = '/auth/login'}>
              <span className="text-white/80">{t.header.signIn}</span>
            </Button>
            <Button size="sm" onClick={() => window.location.href = '/auth/register'}>
              {t.header.signUp}
            </Button>
          </div>
        )}
      </div>
    </header>
  );
};

export default Header;
