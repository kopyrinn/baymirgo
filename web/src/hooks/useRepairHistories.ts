import { useQuery } from '@tanstack/react-query';
import {
  RepairHistoryFilters,
  RepairHistoryService,
  RepairHistoryStatsFilters,
  defaultRepairHistoryStats,
} from '@/services/repairHistories';

export const repairHistoryKeys = {
  all: ['repair-histories'] as const,
  lists: () => [...repairHistoryKeys.all, 'list'] as const,
  list: (filters: RepairHistoryFilters = {}) => [...repairHistoryKeys.lists(), filters] as const,
  stats: () => [...repairHistoryKeys.all, 'stats'] as const,
  statsBy: (filters: RepairHistoryStatsFilters = {}) =>
    [...repairHistoryKeys.stats(), filters] as const,
};

export function useRepairHistories(filters: RepairHistoryFilters = {}) {
  return useQuery({
    queryKey: repairHistoryKeys.list(filters),
    queryFn: () => RepairHistoryService.list(filters),
    select: response => response.data?.items ?? [],
  });
}

export function useRepairHistoryStats(filters: RepairHistoryStatsFilters = {}) {
  return useQuery({
    queryKey: repairHistoryKeys.statsBy(filters),
    queryFn: () => RepairHistoryService.getStats(filters),
    select: response => response.data ?? defaultRepairHistoryStats,
  });
}
