'use client';

import React, { useEffect, useState } from 'react';
import { useAuth } from '@/contexts/AuthContext';
import { useLanguage } from '@/contexts/LanguageContext';
import Header from './Header';
import Sidebar from './Sidebar';
import MobileNavigation from './MobileNavigation';
import Breadcrumbs from '../ui/Breadcrumbs';
import { UserRole } from '@/types';
import { NAVIGATION } from '@/constants';

interface SidebarItem {
  id: string;
  label: string;
  icon: string;
  href: string;
  badge?: string | number;
  roles?: UserRole[];
  children?: SidebarItem[];
}

const navigationTranslationKeyMap = {
  dashboard: 'dashboard',
  machines: 'machines',
  requests: 'requests',
  users: 'users',
  reports: 'reports',
  settings: 'settings',
  history: 'history',
  profile: 'profile',
  engineers: 'engineers',
  'browse-requests': 'browseRequests',
  'my-offers': 'myOffers',
  'active-jobs': 'activeJobs',
  'create-request': 'createRequest',
} as const;

const getNavigationItems = (
  userRole: UserRole | null,
  navTranslations: Record<string, string>
): SidebarItem[] => {
  if (!userRole || !NAVIGATION[userRole]) {
    return [];
  }

  return NAVIGATION[userRole].map(item => {
    const translationKey =
      navigationTranslationKeyMap[item.key as keyof typeof navigationTranslationKeyMap];

    return {
      id: item.key,
      label: (translationKey ? navTranslations[translationKey] : undefined) ?? item.label,
      icon: item.icon,
      href: item.href,
    };
  });
};

interface BreadcrumbItem {
  label: string;
  href?: string;
  icon?: React.ReactNode;
}

interface LayoutProps {
  children: React.ReactNode;
  title?: string;
  showSidebar?: boolean;
  showHeader?: boolean;
  showNavigation?: boolean;
  showSearch?: boolean;
  headerActions?: React.ReactNode;
  breadcrumbs?: BreadcrumbItem[];
  onSearch?: (query: string) => void;
  className?: string;
}

const Layout: React.FC<LayoutProps> = ({
  children,
  title,
  showSidebar = true,
  showHeader = true,
  showNavigation = true,
  showSearch,
  headerActions,
  breadcrumbs,
  onSearch,
  className,
}) => {
  const effectiveShowSearch = showSearch ?? !!onSearch;
  const { user, isLoading } = useAuth();
  const { t } = useLanguage();
  const [sidebarCollapsed, setSidebarCollapsed] = useState(false);
  const [isMobile, setIsMobile] = useState(false);

  const navigationItems = getNavigationItems(user?.role || null, t.nav as Record<string, string>);

  useEffect(() => {
    const checkMobile = () => {
      setIsMobile(window.innerWidth < 1024);
    };

    checkMobile();
    window.addEventListener('resize', checkMobile);

    return () => window.removeEventListener('resize', checkMobile);
  }, []);

  if (isLoading) {
    return (
      <div className="bg-background-light dark:bg-background-dark flex min-h-screen items-center justify-center">
        <div className="text-center">
          <div className="border-primary mx-auto h-8 w-8 animate-spin rounded-full border-4 border-t-transparent"></div>
          <p className="text-text-muted-light dark:text-text-muted-dark mt-2">{t.common.loading}</p>
        </div>
      </div>
    );
  }

  if (isMobile) {
    return (
      <div className="bg-background-light dark:bg-background-dark flex h-screen w-full flex-col">
        <MobileNavigation items={navigationItems} />

        <div className="flex flex-1 flex-col overflow-hidden">
          {breadcrumbs && breadcrumbs.length > 0 && (
            <div className="border-border-light dark:border-border-dark border-b px-4 py-3">
              <Breadcrumbs items={breadcrumbs} />
            </div>
          )}

          <main className={`flex-1 overflow-y-auto ${className || 'p-4'}`}>
            {title && (
              <div className="mb-6">
                <h1 className="text-text-light dark:text-text-dark text-2xl font-bold">{title}</h1>
              </div>
            )}
            {children}
          </main>
        </div>
      </div>
    );
  }

  return (
    <div className="bg-background-light dark:bg-background-dark flex h-screen w-full">
      {showSidebar && user && !showNavigation && (
        <Sidebar
          items={navigationItems}
          collapsed={sidebarCollapsed}
          onCollapsedChange={setSidebarCollapsed}
        />
      )}

      <div className="flex flex-1 flex-col overflow-hidden">
        {showHeader && (
          <Header
            title={title}
            actions={headerActions}
            showUserMenu={!!user}
            showNavigation={showNavigation}
            showSearch={effectiveShowSearch}
            onSearch={onSearch}
            navigationItems={navigationItems}
          />
        )}

        {breadcrumbs && breadcrumbs.length > 0 && (
          <div className="border-border-light dark:border-border-dark border-b px-10 py-4">
            <Breadcrumbs items={breadcrumbs} />
          </div>
        )}

        <main className={`flex-1 overflow-y-auto ${className || 'p-10'}`}>
          <div className="mx-auto max-w-7xl">
            {title && !showNavigation && (
              <div className="mb-8">
                <h1 className="text-text-light dark:text-text-dark text-3xl font-bold tracking-tight">
                  {title}
                </h1>
              </div>
            )}
            {children}
          </div>
        </main>
      </div>
    </div>
  );
};

export default Layout;
