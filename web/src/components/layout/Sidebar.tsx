'use client';

import React, { useState } from 'react';
import Link from 'next/link';
import { usePathname } from 'next/navigation';
import { useAuth } from '@/contexts/AuthContext';
import { Button, Badge } from '@/components/ui';
import { cn } from '@/lib/utils';

interface SidebarItem {
  id: string;
  label: string;
  icon: string;
  href: string;
  badge?: string | number;
  roles?: string[];
  children?: SidebarItem[];
}

interface SidebarProps {
  items: SidebarItem[];
  className?: string;
  collapsed?: boolean;
  onCollapsedChange?: (collapsed: boolean) => void;
}

const Sidebar: React.FC<SidebarProps> = ({
  items,
  className,
  collapsed = false,
  onCollapsedChange,
}) => {
  const pathname = usePathname();
  const { user } = useAuth();
  const [expandedItems, setExpandedItems] = useState<string[]>([]);

  const toggleExpanded = (itemId: string) => {
    setExpandedItems(prev =>
      prev.includes(itemId)
        ? prev.filter(id => id !== itemId)
        : [...prev, itemId]
    );
  };

  const isItemVisible = (item: SidebarItem) => {
    if (!item.roles || !user) return true;
    return item.roles.includes(user.role);
  };

  const isItemActive = (item: SidebarItem): boolean => {
    if (pathname === item.href) return true;
    if (item.children) {
      return item.children.some(child => isItemActive(child));
    }
    return false;
  };

  const renderSidebarItem = (item: SidebarItem, level = 0) => {
    if (!isItemVisible(item)) return null;

    const isActive = isItemActive(item);
    const isExpanded = expandedItems.includes(item.id);
    const hasChildren = item.children && item.children.length > 0;

    const itemClasses = cn(
      'flex items-center gap-3 px-3 py-2 rounded-lg text-sm font-medium transition-all duration-200',
      'hover:bg-background-light dark:hover:bg-background-dark',
      isActive
        ? 'bg-primary/10 text-primary border-r-2 border-primary'
        : 'text-text-light dark:text-text-dark',
      level > 0 && 'ml-6 text-xs',
      collapsed && level === 0 && 'justify-center px-2'
    );

    const content = (
      <>
        <span className="material-symbols-outlined text-lg flex-shrink-0">
          {item.icon}
        </span>
        {!collapsed && (
          <>
            <span className="flex-1 truncate">{item.label}</span>
            {item.badge && (
              <Badge size="sm" variant={isActive ? 'primary' : 'default'}>
                {item.badge}
              </Badge>
            )}
            {hasChildren && (
              <span
                className={cn(
                  'material-symbols-outlined text-sm transition-transform duration-200',
                  isExpanded && 'rotate-90'
                )}
              >
                chevron_right
              </span>
            )}
          </>
        )}
      </>
    );

    return (
      <div key={item.id}>
        {hasChildren ? (
          <button
            className={itemClasses}
            onClick={() => toggleExpanded(item.id)}
          >
            {content}
          </button>
        ) : (
          <Link href={item.href} className={itemClasses}>
            {content}
          </Link>
        )}

        {hasChildren && isExpanded && !collapsed && (
          <div className="mt-1 space-y-1">
            {item.children!.map(child => renderSidebarItem(child, level + 1))}
          </div>
        )}
      </div>
    );
  };

  return (
    <aside
      className={cn(
        'flex flex-col bg-surface-light dark:bg-surface-dark border-r border-border-light dark:border-border-dark transition-all duration-300',
        collapsed ? 'w-16' : 'w-64',
        className
      )}
    >
      {/* Collapse toggle */}
      <div className="flex items-center justify-between p-4 border-b border-border-light dark:border-border-dark">
        {!collapsed && (
          <h2 className="text-sm font-semibold text-text-light dark:text-text-dark">
            Navigation
          </h2>
        )}
        <Button
          variant="ghost"
          size="sm"
          onClick={() => onCollapsedChange?.(!collapsed)}
          className="flex-shrink-0"
        >
          <span className="material-symbols-outlined text-lg">
            {collapsed ? 'menu_open' : 'menu'}
          </span>
        </Button>
      </div>

      {/* Navigation items */}
      <nav className="flex-1 p-4 space-y-2 overflow-y-auto">
        {items.map(item => renderSidebarItem(item))}
      </nav>

      {/* Footer */}
      {!collapsed && (
        <div className="p-4 border-t border-border-light dark:border-border-dark">
          <div className="text-xs text-text-muted-light dark:text-text-muted-dark text-center">
            <p>Baimir v1.0.0</p>
            <p>Industrial Equipment Repair</p>
          </div>
        </div>
      )}
    </aside>
  );
};

export default Sidebar;
