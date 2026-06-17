import { apiClient } from '@/lib/api';
import { ApiResponse } from '@/types';

export type RepairHistoryStatus = 'in_progress' | 'completed' | 'failed' | 'cancelled';
export type RepairHistoryPriority = 'low' | 'medium' | 'high' | 'critical';

export interface RepairHistoryRecord {
  id: number;
  request_id: number;
  machine_id: number;
  engineer_id: number;
  customer_id: number;
  title: string;
  description: string;
  status: RepairHistoryStatus;
  priority: RepairHistoryPriority;
  start_date: string;
  end_date?: string;
  estimated_duration: number;
  actual_duration?: number;
  cost: number;
  parts_used: string[];
  work_performed: string;
  issues: string;
  resolution: string;
  quality_rating?: number;
  customer_feedback: string;
  attachments: string[];
  created_at: string;
  updated_at: string;
  engineer_phone?: string;
  customer_phone?: string;
}

export interface RepairHistoryFilters {
  requestId?: string | number;
  machineId?: string | number;
  engineerId?: string | number;
  customerId?: string | number;
  status?: RepairHistoryStatus;
  priority?: RepairHistoryPriority;
  search?: string;
  minRating?: number;
  limit?: number;
  offset?: number;
}

export interface RepairHistoryStatsFilters {
  engineerId?: string | number;
  customerId?: string | number;
}

export interface RepairHistoryListData {
  items: RepairHistoryRecord[];
  total: number;
}

export interface RepairHistoryStats {
  total_repairs: number;
  completed_repairs: number;
  in_progress_repairs: number;
  failed_repairs: number;
  cancelled_repairs: number;
  average_cost?: number;
  total_cost?: number;
  average_rating?: number;
  average_duration?: number;
}

export const defaultRepairHistoryStats: RepairHistoryStats = {
  total_repairs: 0,
  completed_repairs: 0,
  in_progress_repairs: 0,
  failed_repairs: 0,
  cancelled_repairs: 0,
};

function appendFilterValue(
  params: URLSearchParams,
  key: string,
  value: string | number | undefined
): void {
  if (value === undefined || value === null || value === '') {
    return;
  }

  params.append(key, String(value));
}

export class RepairHistoryService {
  static async list(
    filters: RepairHistoryFilters = {}
  ): Promise<ApiResponse<RepairHistoryListData>> {
    try {
      const params = new URLSearchParams();

      appendFilterValue(params, 'request_id', filters.requestId);
      appendFilterValue(params, 'machine_id', filters.machineId);
      appendFilterValue(params, 'engineer_id', filters.engineerId);
      appendFilterValue(params, 'customer_id', filters.customerId);
      appendFilterValue(params, 'status', filters.status);
      appendFilterValue(params, 'priority', filters.priority);
      appendFilterValue(params, 'search', filters.search);
      appendFilterValue(params, 'min_rating', filters.minRating);
      appendFilterValue(params, 'limit', filters.limit ?? 20);
      appendFilterValue(params, 'offset', filters.offset ?? 0);

      const query = params.toString();
      const response = await apiClient.get(`/repair-histories${query ? `?${query}` : ''}`);
      const payload = response.data as
        | {
            repair_histories?: RepairHistoryRecord[];
            total?: number;
          }
        | undefined;

      return {
        success: true,
        data: {
          items: payload?.repair_histories ?? [],
          total: payload?.total ?? 0,
        },
        message: response.message ?? 'Success',
      };
    } catch (error: unknown) {
      const message = error instanceof Error ? error.message : 'Failed to fetch repair histories';
      throw new Error(message);
    }
  }

  static async listByEngineer(
    engineerId: string | number,
    limit = 8
  ): Promise<ApiResponse<RepairHistoryListData>> {
    return this.list({
      engineerId,
      limit,
    });
  }

  static async getStats(
    filters: RepairHistoryStatsFilters = {}
  ): Promise<ApiResponse<RepairHistoryStats>> {
    try {
      const params = new URLSearchParams();

      appendFilterValue(params, 'engineer_id', filters.engineerId);
      appendFilterValue(params, 'customer_id', filters.customerId);

      const query = params.toString();
      const response = await apiClient.get(`/repair-histories/stats${query ? `?${query}` : ''}`);
      const payload = response.data as { stats?: RepairHistoryStats } | undefined;

      return {
        success: true,
        data: payload?.stats ?? defaultRepairHistoryStats,
        message: response.message ?? 'Success',
      };
    } catch (error: unknown) {
      const message = error instanceof Error ? error.message : 'Failed to fetch repair stats';
      throw new Error(message);
    }
  }

  static async getEngineerStats(engineerId: string | number): Promise<ApiResponse<RepairHistoryStats>> {
    return this.getStats({ engineerId });
  }
}
