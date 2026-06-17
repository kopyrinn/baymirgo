import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { NotificationService } from '@/services/notifications';

export const notificationKeys = {
  all: ['notifications'] as const,
  list: (userId: number | string) => [...notificationKeys.all, 'list', String(userId)] as const,
  unreadCount: (userId: number | string) =>
    [...notificationKeys.all, 'unreadCount', String(userId)] as const,
};

export function useUserNotifications(userId: number | string | null | undefined, limit = 20) {
  return useQuery({
    queryKey: notificationKeys.list(userId ?? ''),
    queryFn: () => NotificationService.listForUser(userId!, limit, 0),
    enabled: !!userId,
    staleTime: 30 * 1000,
  });
}

export function useUnreadNotificationsCount(userId: number | string | null | undefined) {
  return useQuery({
    queryKey: notificationKeys.unreadCount(userId ?? ''),
    queryFn: () => NotificationService.getUnreadCount(userId!),
    enabled: !!userId,
    refetchInterval: 60 * 1000,
    staleTime: 30 * 1000,
  });
}

export function useMarkNotificationAsRead(userId: number | string | null | undefined) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (id: number | string) => NotificationService.markAsRead(id),
    onSuccess: () => {
      if (userId) {
        queryClient.invalidateQueries({ queryKey: notificationKeys.list(userId) });
        queryClient.invalidateQueries({ queryKey: notificationKeys.unreadCount(userId) });
      }
    },
  });
}
