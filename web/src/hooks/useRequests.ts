import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { RequestService } from '@/services/requests';
import {
  RequestStatus,
  Priority,
  RequestFilters,
  CreateRequestData,
  UpdateRequestData,
  AvailabilityRequestResponseData,
  CompleteWorkData,
} from '@/types';
import { repairHistoryKeys } from './useRepairHistories';

// Query keys
export const requestKeys = {
  all: ['requests'] as const,
  lists: () => [...requestKeys.all, 'list'] as const,
  list: (page: number, limit: number, filters?: RequestFilters) =>
    [...requestKeys.lists(), { page, limit, filters }] as const,
  myLists: () => [...requestKeys.all, 'my', 'list'] as const,
  myList: (
    customerId: string | number | null | undefined,
    page: number,
    limit: number,
    filters?: Omit<RequestFilters, 'customerId' | 'customer_id'>
  ) => [...requestKeys.myLists(), { customerId, page, limit, filters }] as const,
  details: () => [...requestKeys.all, 'detail'] as const,
  detail: (id: string) => [...requestKeys.details(), id] as const,
  statsRoot: () => [...requestKeys.all, 'stats'] as const,
  stats: (filters?: RequestFilters) => [...requestKeys.statsRoot(), { filters }] as const,
};

// Get requests with pagination and filters
export function useRequests(
  page = 1,
  limit = 20,
  filters?: RequestFilters,
  options?: { enabled?: boolean }
) {
  return useQuery({
    queryKey: requestKeys.list(page, limit, filters),
    queryFn: () => RequestService.getRequests(page, limit, filters),
    select: data => data.data,
    placeholderData: previousData => previousData,
    enabled: options?.enabled ?? true,
  });
}

// Get my requests (for customers)
export function useMyRequests(
  customerId?: string | number | null,
  page = 1,
  limit = 20,
  filters?: Omit<RequestFilters, 'customerId' | 'customer_id'>,
  options?: { enabled?: boolean }
) {
  return useQuery({
    queryKey: requestKeys.myList(customerId, page, limit, filters),
    queryFn: () => RequestService.getMyRequests(customerId, page, limit, filters),
    select: data => data.data,
    placeholderData: previousData => previousData,
    enabled: options?.enabled ?? true,
  });
}

// Get single request
export function useRequest(id: string) {
  return useQuery({
    queryKey: requestKeys.detail(id),
    queryFn: () => RequestService.getRequest(id),
    select: data => data.data,
    enabled: !!id,
    retry: false, // Disable retries
    staleTime: Infinity, // Never consider data stale
    gcTime: Infinity, // Keep in cache forever
    refetchOnWindowFocus: false,
    refetchOnMount: false,
    refetchOnReconnect: false,
    refetchInterval: false,
  });
}

// Get request statistics
export function useRequestStats(
  filters?: RequestFilters,
  options?: { enabled?: boolean }
) {
  return useQuery({
    queryKey: requestKeys.stats(filters),
    queryFn: () => RequestService.getRequestStats(filters),
    select: data => data.data,
    enabled: options?.enabled ?? true,
  });
}

// Create request mutation
export function useCreateRequest() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (data: CreateRequestData) => RequestService.createRequest(data),
    onSuccess: response => {
      // Invalidate and refetch requests lists
      queryClient.invalidateQueries({ queryKey: requestKeys.lists() });
      queryClient.invalidateQueries({ queryKey: requestKeys.myLists() });
      queryClient.invalidateQueries({ queryKey: requestKeys.statsRoot() });

      // Add the new request to cache
      if (response.data) {
        queryClient.setQueryData(requestKeys.detail(response.data.id.toString()), response);
      }
    },
  });
}

// Create request with files mutation
export function useCreateRequestWithFiles() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ data, files }: { data: CreateRequestData; files?: File[] }) =>
      RequestService.createRequestWithFiles(data, files),
    onSuccess: response => {
      // Invalidate and refetch requests lists
      queryClient.invalidateQueries({ queryKey: requestKeys.lists() });
      queryClient.invalidateQueries({ queryKey: requestKeys.myLists() });
      queryClient.invalidateQueries({ queryKey: requestKeys.statsRoot() });

      // Add the new request to cache
      if (response.data?.request) {
        queryClient.setQueryData(requestKeys.detail(response.data.request.id.toString()), {
          success: true,
          data: { request: response.data.request },
          message: 'Success',
        });
      }
    },
  });
}

// Update request mutation
export function useUpdateRequest() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ id, data }: { id: string; data: UpdateRequestData }) =>
      RequestService.updateRequest(id, data),
    onSuccess: (response, { id }) => {
      // Update the request in cache
      if (response.data) {
        queryClient.setQueryData(requestKeys.detail(id), response);
      }

      // Invalidate lists to refetch with updated data
      queryClient.invalidateQueries({ queryKey: requestKeys.lists() });
      queryClient.invalidateQueries({ queryKey: requestKeys.myLists() });
    },
  });
}

// Delete request mutation
export function useDeleteRequest() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (id: string) => RequestService.deleteRequest(id),
    onSuccess: (_, id) => {
      // Remove from cache
      queryClient.removeQueries({ queryKey: requestKeys.detail(id) });

      // Invalidate lists and stats
      queryClient.invalidateQueries({ queryKey: requestKeys.lists() });
      queryClient.invalidateQueries({ queryKey: requestKeys.myLists() });
      queryClient.invalidateQueries({ queryKey: requestKeys.statsRoot() });
    },
  });
}

// Update request status mutation
export function useUpdateRequestStatus() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ id, status }: { id: string; status: RequestStatus }) =>
      RequestService.updateRequestStatus(id, status),
    onSuccess: (response, { id }) => {
      // Update the request in cache
      if (response.data) {
        queryClient.setQueryData(requestKeys.detail(id), response);
      }

      // Invalidate lists and stats
      queryClient.invalidateQueries({ queryKey: requestKeys.lists() });
      queryClient.invalidateQueries({ queryKey: requestKeys.myLists() });
      queryClient.invalidateQueries({ queryKey: requestKeys.statsRoot() });
    },
  });
}

export function useRespondToAvailabilityRequest() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ id, data }: { id: string; data: AvailabilityRequestResponseData }) =>
      RequestService.respondToAvailabilityRequest(id, data),
    onSuccess: (response, { id }) => {
      if (response.data) {
        queryClient.setQueryData(requestKeys.detail(id), response);
      }

      queryClient.invalidateQueries({ queryKey: requestKeys.lists() });
      queryClient.invalidateQueries({ queryKey: requestKeys.myLists() });
      queryClient.invalidateQueries({ queryKey: requestKeys.statsRoot() });
    },
  });
}

export function useCompleteWork() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ id, data }: { id: string; data: CompleteWorkData }) =>
      RequestService.completeWork(id, data),
    onSuccess: (_, { id }) => {
      queryClient.invalidateQueries({ queryKey: requestKeys.detail(id) });
      queryClient.invalidateQueries({ queryKey: requestKeys.lists() });
      queryClient.invalidateQueries({ queryKey: requestKeys.myLists() });
      queryClient.invalidateQueries({ queryKey: requestKeys.statsRoot() });
      queryClient.invalidateQueries({ queryKey: repairHistoryKeys.all });
    },
  });
}

// Update request priority mutation
export function useUpdateRequestPriority() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ id, priority }: { id: string; priority: Priority }) =>
      RequestService.updateRequestPriority(id, priority),
    onSuccess: (response, { id }) => {
      // Update the request in cache
      if (response.data) {
        queryClient.setQueryData(requestKeys.detail(id), response);
      }

      // Invalidate lists
      queryClient.invalidateQueries({ queryKey: requestKeys.lists() });
      queryClient.invalidateQueries({ queryKey: requestKeys.myLists() });
    },
  });
}

// Upload request attachments mutation
export function useUploadRequestAttachments() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ id, files }: { id: string; files: File[] }) =>
      RequestService.uploadRequestAttachments(id, files),
    onSuccess: (_, { id }) => {
      // Invalidate request detail to refetch with new attachments
      queryClient.invalidateQueries({ queryKey: requestKeys.detail(id) });
    },
  });
}

// Delete request attachment mutation
export function useDeleteRequestAttachment() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ id, attachmentUrl }: { id: string; attachmentUrl: string }) =>
      RequestService.deleteRequestAttachment(id, attachmentUrl),
    onSuccess: (_, { id }) => {
      // Invalidate request detail to refetch without deleted attachment
      queryClient.invalidateQueries({ queryKey: requestKeys.detail(id) });
    },
  });
}

// Assign engineer mutation
export function useAssignEngineer() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ requestId, engineerId }: { requestId: string; engineerId: string }) =>
      RequestService.assignEngineer(requestId, engineerId),
    onSuccess: (response, { requestId }) => {
      // Update the request in cache
      if (response.data) {
        queryClient.setQueryData(requestKeys.detail(requestId), response);
      }

      // Invalidate lists
      queryClient.invalidateQueries({ queryKey: requestKeys.lists() });
      queryClient.invalidateQueries({ queryKey: requestKeys.myLists() });
    },
  });
}

// Unassign engineer mutation
export function useUnassignEngineer() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (requestId: string) => RequestService.unassignEngineer(requestId),
    onSuccess: (response, requestId) => {
      // Update the request in cache
      if (response.data) {
        queryClient.setQueryData(requestKeys.detail(requestId), response);
      }

      // Invalidate lists
      queryClient.invalidateQueries({ queryKey: requestKeys.lists() });
      queryClient.invalidateQueries({ queryKey: requestKeys.myLists() });
    },
  });
}
