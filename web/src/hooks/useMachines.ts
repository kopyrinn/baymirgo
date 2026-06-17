import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { MachineService } from '@/services/machines';
import { 
  MachineStatus, 
  MachineFilters,
  CreateMachineData,
  UpdateMachineData 
} from '@/types';

// Query keys
export const machineKeys = {
  all: ['machines'] as const,
  lists: () => [...machineKeys.all, 'list'] as const,
  list: (filters?: MachineFilters) => [...machineKeys.lists(), { filters }] as const,
  details: () => [...machineKeys.all, 'detail'] as const,
  detail: (id: string) => [...machineKeys.details(), id] as const,
  stats: () => [...machineKeys.all, 'stats'] as const,
  types: () => [...machineKeys.all, 'types'] as const,
  manufacturers: () => [...machineKeys.all, 'manufacturers'] as const,
};

// Get machines with pagination and filters
export function useMachines(
  page = 1,
  limit = 20,
  filters?: MachineFilters
) {
  return useQuery({
    queryKey: machineKeys.list(filters),
    queryFn: () => MachineService.getMachines(page, limit, filters),
    select: (data) => data.data,
  });
}

// Get single machine
export function useMachine(id: number) {
  return useQuery({
    queryKey: machineKeys.detail(id.toString()),
    queryFn: () => MachineService.getMachine(id),
    select: (data) => data.data,
    enabled: !!id,
  });
}

// Search machines
export function useSearchMachines(query: string, page = 1, limit = 20) {
  return useQuery({
    queryKey: [...machineKeys.all, 'search', { query, page, limit }],
    queryFn: () => MachineService.searchMachines(query, page, limit),
    select: (data) => data.data,
    enabled: !!query.trim(),
  });
}

// Get machine statistics
export function useMachineStats() {
  return useQuery({
    queryKey: machineKeys.stats(),
    queryFn: () => MachineService.getMachineStats(),
    select: (data) => data.data,
  });
}

// Get machine types
export function useMachineTypes() {
  return useQuery({
    queryKey: machineKeys.types(),
    queryFn: () => MachineService.getMachineTypes(),
    select: (data) => data.data,
    staleTime: 30 * 60 * 1000, // 30 minutes
  });
}

// Get manufacturers
export function useManufacturers() {
  return useQuery({
    queryKey: machineKeys.manufacturers(),
    queryFn: () => MachineService.getManufacturers(),
    select: (data) => data.data,
    staleTime: 30 * 60 * 1000, // 30 minutes
  });
}

// Create machine mutation
export function useCreateMachine() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (data: CreateMachineData) => MachineService.createMachine(data),
    onSuccess: (response) => {
      // Invalidate and refetch machines list
      queryClient.invalidateQueries({ queryKey: machineKeys.lists() });
      queryClient.invalidateQueries({ queryKey: machineKeys.stats() });
      
      // Add the new machine to cache
      if (response.data) {
        queryClient.setQueryData(
          machineKeys.detail(response.data.id.toString()),
          response
        );
      }
    },
  });
}

// Create machine with files mutation
export function useCreateMachineWithFiles() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (data: { data: CreateMachineData; files: File[] }) =>
      MachineService.createMachineWithFiles(data),
    onSuccess: (response) => {
      // Invalidate and refetch machines list
      queryClient.invalidateQueries({ queryKey: machineKeys.lists() });
      queryClient.invalidateQueries({ queryKey: machineKeys.stats() });

      // Add the new machine to cache
      if (response.data?.machine) {
        queryClient.setQueryData(
          machineKeys.detail(response.data.machine.id.toString()),
          { ...response, data: response.data.machine }
        );
      }
    },
  });
}

// Update machine mutation
export function useUpdateMachine() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ id, data }: { id: string; data: UpdateMachineData }) =>
      MachineService.updateMachine(id, data),
    onSuccess: (response, { id }) => {
      // Update the machine in cache
      if (response.data) {
        queryClient.setQueryData(
          machineKeys.detail(id),
          response
        );
      }
      
      // Invalidate lists to refetch with updated data
      queryClient.invalidateQueries({ queryKey: machineKeys.lists() });
    },
  });
}

// Delete machine mutation
export function useDeleteMachine() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (id: string) => MachineService.deleteMachine(id),
    onSuccess: (_, id) => {
      // Remove from cache
      queryClient.removeQueries({ queryKey: machineKeys.detail(id) });
      
      // Invalidate lists and stats
      queryClient.invalidateQueries({ queryKey: machineKeys.lists() });
      queryClient.invalidateQueries({ queryKey: machineKeys.stats() });
    },
  });
}

// Update machine status mutation
export function useUpdateMachineStatus() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ id, status }: { id: string; status: MachineStatus }) =>
      MachineService.updateMachineStatus(id, status),
    onSuccess: (response, { id }) => {
      // Update the machine in cache
      if (response.data) {
        queryClient.setQueryData(
          machineKeys.detail(id),
          response
        );
      }
      
      // Invalidate lists and stats
      queryClient.invalidateQueries({ queryKey: machineKeys.lists() });
      queryClient.invalidateQueries({ queryKey: machineKeys.stats() });
    },
  });
}

// Archive machine mutation
export function useArchiveMachine() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (id: number) => MachineService.archiveMachine(id),
    onSuccess: (_, id) => {
      // Invalidate lists and stats
      queryClient.invalidateQueries({ queryKey: machineKeys.lists() });
      queryClient.invalidateQueries({ queryKey: machineKeys.stats() });
      queryClient.invalidateQueries({ queryKey: machineKeys.detail(id.toString()) });
    },
  });
}

// Restore machine mutation
export function useRestoreMachine() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (id: number) => MachineService.restoreMachine(id),
    onSuccess: (_, id) => {
      // Invalidate lists and stats
      queryClient.invalidateQueries({ queryKey: machineKeys.lists() });
      queryClient.invalidateQueries({ queryKey: machineKeys.stats() });
      queryClient.invalidateQueries({ queryKey: machineKeys.detail(id.toString()) });
    },
  });
}

// Approve machine mutation
export function useApproveMachine() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (id: number) => MachineService.approveMachine(id),
    onSuccess: (_, id) => {
      queryClient.invalidateQueries({ queryKey: machineKeys.lists() });
      queryClient.invalidateQueries({ queryKey: machineKeys.stats() });
      queryClient.invalidateQueries({ queryKey: machineKeys.detail(id.toString()) });
    },
  });
}

// Upload machine images mutation
export function useUploadMachineImages() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ id, files }: { id: string; files: File[] }) =>
      MachineService.uploadMachineImages(id, files),
    onSuccess: (_, { id }) => {
      // Invalidate machine detail to refetch with new images
      queryClient.invalidateQueries({ queryKey: machineKeys.detail(id) });
    },
  });
}

// Delete machine image mutation
export function useDeleteMachineImage() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ id, imageUrl }: { id: string; imageUrl: string }) =>
      MachineService.deleteMachineImage(id, imageUrl),
    onSuccess: (_, { id }) => {
      // Invalidate machine detail to refetch without deleted image
      queryClient.invalidateQueries({ queryKey: machineKeys.detail(id) });
    },
  });
}
