import { apiClient } from '@/lib/api';

export interface NotificationItem {
  id: number;
  user_id: number;
  type: string;
  status: 'unread' | 'read' | 'hidden' | string;
  priority: string;
  title: string;
  message: string;
  entity_type: string;
  entity_id?: number;
  action_url: string;
  action_text: string;
  metadata?: string;
  expires_at?: string;
  read_at?: string;
  created_at: string;
  updated_at: string;
}

export class NotificationService {
  static async listForUser(
    userID: number | string,
    limit = 20,
    offset = 0
  ): Promise<NotificationItem[]> {
    const response = await apiClient.get<{ notifications: NotificationItem[] }>(
      `/user-notifications/${userID}?limit=${limit}&offset=${offset}`
    );
    const data: any = response.data;
    return data?.notifications ?? data?.items ?? [];
  }

  static async getUnreadCount(userID: number | string): Promise<number> {
    const response = await apiClient.get<{ unread_count: number }>(
      `/user-notifications/${userID}/unread/count`
    );
    const data: any = response.data;
    return Number(data?.unread_count ?? 0);
  }

  static async markAsRead(id: number | string): Promise<void> {
    await apiClient.put(`/notifications/${id}/read`, {});
  }
}
