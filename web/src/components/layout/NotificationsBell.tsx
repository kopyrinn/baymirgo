'use client';

import React, { useEffect, useRef, useState } from 'react';
import { useRouter } from 'next/navigation';
import { useAuth } from '@/contexts/AuthContext';
import { useLanguage } from '@/contexts/LanguageContext';
import {
  useMarkNotificationAsRead,
  useUnreadNotificationsCount,
  useUserNotifications,
} from '@/hooks/useNotifications';
import { NotificationItem } from '@/services/notifications';

const formatRelativeTime = (iso: string, language: 'ru' | 'kz') => {
  if (!iso) return '';
  const date = new Date(iso);
  const diffMs = Date.now() - date.getTime();
  const diffMin = Math.floor(diffMs / 60000);

  const dict =
    language === 'kz'
      ? { now: 'қазір', minute: 'мин', hour: 'сағ', day: 'күн' }
      : { now: 'только что', minute: 'мин', hour: 'ч', day: 'д' };

  if (diffMin < 1) return dict.now;
  if (diffMin < 60) return `${diffMin} ${dict.minute}`;
  const diffH = Math.floor(diffMin / 60);
  if (diffH < 24) return `${diffH} ${dict.hour}`;
  const diffD = Math.floor(diffH / 24);
  return `${diffD} ${dict.day}`;
};

const formatNotificationMoney = (value: string) => {
  const amount = Number(value);
  if (!Number.isFinite(amount)) return `₸${value}`;
  return `₸${amount.toLocaleString('ru-RU', { maximumFractionDigits: 2 })}`;
};

const translateNotification = (notification: NotificationItem) => {
  const title = notification.title.trim();
  const message = notification.message.trim();

  if (title === 'Your Offer Was Accepted!') {
    return {
      title: 'Ваше предложение принято',
      message: 'Клиент принял ваше предложение. Можно приступать к работе по заявке.',
    };
  }

  if (title === 'New Message') {
    return {
      title: 'Новое сообщение',
      message: 'Вы получили новое сообщение по заявке на ремонт.',
    };
  }

  if (title === 'Repair Completed') {
    return {
      title: 'Ремонт завершён',
      message: 'Ремонт завершён. Проверьте работу и оставьте отзыв.',
    };
  }

  if (title === 'Repair Request Created') {
    const match = message.match(
      /^Your repair request for (.+) has been created and is waiting for offers from engineers\.$/
    );

    return {
      title: 'Заявка создана',
      message: match?.[1]
        ? `Ваша заявка «${match[1]}» создана и ожидает предложений инженеров.`
        : 'Ваша заявка создана и ожидает предложений инженеров.',
    };
  }

  if (title === 'New Offer Received') {
    const match = message.match(
      /^A new engineer offer for ([\d.]+) has been submitted for your request "(.+)"\.$/
    );

    return {
      title: 'Новое предложение',
      message: match?.[1] && match?.[2]
        ? `По вашей заявке «${match[2]}» поступило предложение инженера на ${formatNotificationMoney(match[1])}.`
        : 'По вашей заявке поступило новое предложение инженера.',
    };
  }

  return {
    title: notification.title,
    message: notification.message,
  };
};

const NotificationsBell: React.FC = () => {
  const router = useRouter();
  const { user } = useAuth();
  const { language } = useLanguage();
  const [isOpen, setIsOpen] = useState(false);
  const containerRef = useRef<HTMLDivElement>(null);

  const userId = user?.id;
  const { data: unreadCount = 0 } = useUnreadNotificationsCount(userId);
  const { data: notifications = [], isLoading } = useUserNotifications(userId, 20);
  const markAsReadMutation = useMarkNotificationAsRead(userId);

  useEffect(() => {
    const handleClickOutside = (event: MouseEvent) => {
      if (containerRef.current && !containerRef.current.contains(event.target as Node)) {
        setIsOpen(false);
      }
    };
    const handleEscape = (event: KeyboardEvent) => {
      if (event.key === 'Escape') setIsOpen(false);
    };
    if (isOpen) {
      document.addEventListener('mousedown', handleClickOutside);
      document.addEventListener('keydown', handleEscape);
    }
    return () => {
      document.removeEventListener('mousedown', handleClickOutside);
      document.removeEventListener('keydown', handleEscape);
    };
  }, [isOpen]);

  const labels =
    language === 'kz'
      ? {
          title: 'Хабарландырулар',
          empty: 'Жаңа хабарландырулар жоқ',
          loading: 'Жүктелуде...',
          markedAsRead: 'Оқылған',
        }
      : {
          title: 'Уведомления',
          empty: 'Новых уведомлений нет',
          loading: 'Загрузка...',
          markedAsRead: 'Прочитано',
        };

  const handleClick = async (notification: NotificationItem) => {
    if (notification.status === 'unread') {
      try {
        await markAsReadMutation.mutateAsync(notification.id);
      } catch (e) {
        console.error('Failed to mark notification as read:', e);
      }
    }
    setIsOpen(false);
    if (notification.action_url) {
      router.push(notification.action_url);
    }
  };

  if (!user) return null;

  return (
    <div ref={containerRef} className="relative">
      <button
        type="button"
        onClick={() => setIsOpen(prev => !prev)}
        className="relative inline-flex h-9 w-9 items-center justify-center rounded-full text-white/70 transition-colors hover:bg-white/10 hover:text-white"
        aria-label={labels.title}
      >
        <span className="material-symbols-outlined">notifications</span>
        {unreadCount > 0 && (
          <span className="bg-primary absolute -top-1 -right-1 flex h-5 min-w-5 items-center justify-center rounded-full px-1 text-xs font-medium text-white">
            {unreadCount > 9 ? '9+' : unreadCount}
          </span>
        )}
      </button>

      {isOpen && (
        <div className="bg-surface-light dark:bg-surface-dark border-border-light dark:border-border-dark absolute top-full right-0 z-50 mt-2 w-96 max-w-[calc(100vw-2rem)] overflow-hidden rounded-lg border shadow-xl">
          <div className="border-border-light dark:border-border-dark flex items-center justify-between border-b px-4 py-3">
            <h3 className="text-text-light dark:text-text-dark text-sm font-semibold">
              {labels.title}
            </h3>
            {unreadCount > 0 && (
              <span className="bg-primary/15 text-primary rounded-full px-2 py-0.5 text-xs font-medium">
                {unreadCount}
              </span>
            )}
          </div>

          <div className="max-h-96 overflow-y-auto">
            {isLoading ? (
              <div className="text-text-muted-light dark:text-text-muted-dark px-4 py-8 text-center text-sm">
                {labels.loading}
              </div>
            ) : notifications.length === 0 ? (
              <div className="px-4 py-8 text-center">
                <div className="bg-primary/10 mx-auto mb-3 flex h-12 w-12 items-center justify-center rounded-full">
                  <span className="material-symbols-outlined text-primary">notifications_off</span>
                </div>
                <p className="text-text-muted-light dark:text-text-muted-dark text-sm">
                  {labels.empty}
                </p>
              </div>
            ) : (
              <ul className="divide-border-light dark:divide-border-dark divide-y">
                {notifications.map((n) => {
                  const isUnread = n.status === 'unread';
                  const translated = translateNotification(n);
                  return (
                    <li key={n.id}>
                      <button
                        type="button"
                        onClick={() => handleClick(n)}
                        className={`hover:bg-primary/5 w-full px-4 py-3 text-left transition-colors ${
                          isUnread ? 'bg-primary/5' : ''
                        }`}
                      >
                        <div className="flex items-start gap-3">
                          {isUnread && (
                            <span className="bg-primary mt-1.5 h-2 w-2 flex-shrink-0 rounded-full" />
                          )}
                          <div className={`flex-1 ${isUnread ? '' : 'pl-5'}`}>
                            <p
                              className={`text-text-light dark:text-text-dark text-sm ${
                                isUnread ? 'font-semibold' : 'font-medium'
                              }`}
                            >
                              {translated.title}
                            </p>
                            {translated.message && (
                              <p className="text-text-muted-light dark:text-text-muted-dark mt-0.5 line-clamp-2 text-xs">
                                {translated.message}
                              </p>
                            )}
                            <p className="text-text-muted-light dark:text-text-muted-dark mt-1 text-xs">
                              {formatRelativeTime(n.created_at, language)}
                            </p>
                          </div>
                        </div>
                      </button>
                    </li>
                  );
                })}
              </ul>
            )}
          </div>
        </div>
      )}
    </div>
  );
};

export default NotificationsBell;
