import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useAuth } from '@/contexts/AuthContext';
import { CreateEngineerAvailabilityData } from '@/types';
import { EngineerAvailabilityService } from '@/services/availability';

export const engineerAvailabilityKeys = {
  all: ['engineer-availability'] as const,
  my: () => [...engineerAvailabilityKeys.all, 'my'] as const,
  publicByEngineer: (engineerId: string | number) =>
    [...engineerAvailabilityKeys.all, 'public', engineerId] as const,
};

export function useMyEngineerAvailability() {
  const { user } = useAuth();

  return useQuery({
    queryKey: engineerAvailabilityKeys.my(),
    queryFn: () => EngineerAvailabilityService.getMyAvailability(),
    select: data => data.data ?? [],
    enabled: user?.role === 'engineer',
  });
}

export function usePublicEngineerAvailability(engineerId?: string | number | null) {
  return useQuery({
    queryKey: engineerAvailabilityKeys.publicByEngineer(String(engineerId ?? '')),
    queryFn: () => EngineerAvailabilityService.getEngineerAvailability(String(engineerId)),
    select: data => data.data ?? [],
    enabled: Boolean(engineerId),
  });
}

export function useCreateEngineerAvailability() {
  const queryClient = useQueryClient();
  const { user } = useAuth();

  return useMutation({
    mutationFn: (data: CreateEngineerAvailabilityData) =>
      EngineerAvailabilityService.createMyAvailability(data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: engineerAvailabilityKeys.my() });
      if (user?.id) {
        queryClient.invalidateQueries({
          queryKey: engineerAvailabilityKeys.publicByEngineer(String(user.id)),
        });
      }
    },
  });
}

export function useUpdateEngineerAvailability() {
  const queryClient = useQueryClient();
  const { user } = useAuth();

  return useMutation({
    mutationFn: ({ slotId, data }: { slotId: string; data: CreateEngineerAvailabilityData }) =>
      EngineerAvailabilityService.updateMyAvailability(slotId, data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: engineerAvailabilityKeys.my() });
      if (user?.id) {
        queryClient.invalidateQueries({
          queryKey: engineerAvailabilityKeys.publicByEngineer(String(user.id)),
        });
      }
    },
  });
}

export function useDeleteEngineerAvailability() {
  const queryClient = useQueryClient();
  const { user } = useAuth();

  return useMutation({
    mutationFn: (slotId: string) => EngineerAvailabilityService.deleteMyAvailability(slotId),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: engineerAvailabilityKeys.my() });
      if (user?.id) {
        queryClient.invalidateQueries({
          queryKey: engineerAvailabilityKeys.publicByEngineer(String(user.id)),
        });
      }
    },
  });
}
