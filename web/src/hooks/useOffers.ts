import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { OfferService } from '@/services/offers';
import { useAuth } from '@/contexts/AuthContext';
import { OfferFilters, CreateOfferData, UpdateOfferData } from '@/types';

// Query keys
export const offerKeys = {
  all: ['offers'] as const,
  lists: () => [...offerKeys.all, 'list'] as const,
  list: (filters?: OfferFilters) => [...offerKeys.lists(), { filters }] as const,
  myLists: () => [...offerKeys.all, 'my', 'list'] as const,
  engineerLists: () => [...offerKeys.all, 'engineer', 'list'] as const,
  engineerList: (engineerId: string | number, filters?: Omit<OfferFilters, 'engineerId'>) => [...offerKeys.engineerLists(), engineerId, { filters }] as const,
  byRequest: (requestId: string) => [...offerKeys.all, 'byRequest', requestId] as const,
  details: () => [...offerKeys.all, 'detail'] as const,
  detail: (id: string) => [...offerKeys.details(), id] as const,
  stats: () => [...offerKeys.all, 'stats'] as const,
};

// Get offers with pagination and filters
export function useOffers(
  page = 1,
  limit = 20,
  filters?: OfferFilters
) {
  return useQuery({
    queryKey: offerKeys.list(filters),
    queryFn: () => OfferService.getOffers(page, limit, filters),
    select: (data) => data.data,
  });
}

// Get engineer's offers (for engineers or admin)
export function useEngineerOffers(
  engineerId: string | number,
  page = 1,
  limit = 20,
  filters?: Omit<OfferFilters, 'engineerId'>
) {
  return useQuery({
    queryKey: offerKeys.engineerList(engineerId, filters),
    queryFn: () => OfferService.getEngineerOffers(engineerId, page, limit, filters),
    select: (data) => data.data,
    enabled: !!engineerId,
  });
}

// Convenience hook for current engineer's offers
export function useMyOffers(
  page = 1,
  limit = 20,
  filters?: Omit<OfferFilters, 'engineerId'>
) {
  const { user } = useAuth();
  return useQuery({
    queryKey: [...offerKeys.myLists(), { page, limit, filters }],
    queryFn: () => OfferService.getMyOffers(user?.id ?? 0, page, limit, filters),
    select: (data) => data.data,
    enabled: !!user?.id,
  });
}

// Get offers for a specific request
export function useOffersByRequest(
  requestId: string,
  page = 1,
  limit = 20
) {
  return useQuery({
    queryKey: offerKeys.byRequest(requestId),
    queryFn: () => OfferService.getOffersByRequest(requestId, page, limit),
    select: (data) => {
      return data?.data || { data: [], pagination: { page: 1, limit: 20, total: 0, totalPages: 0 } };
    },
    enabled: !!requestId,
    retry: false,
    staleTime: 0,
    refetchOnMount: 'always',
    refetchOnWindowFocus: true,
    refetchOnReconnect: true,
  });
}

// Get single offer
export function useOffer(id: string) {
  return useQuery({
    queryKey: offerKeys.detail(id),
    queryFn: () => OfferService.getOffer(id),
    select: (data) => data.data,
    enabled: !!id,
  });
}

// Get offer statistics
export function useOfferStats() {
  return useQuery({
    queryKey: offerKeys.stats(),
    queryFn: () => OfferService.getOfferStats(),
    select: (data) => data.data,
  });
}

// Create offer mutation
export function useCreateOffer() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (data: CreateOfferData) => OfferService.createOffer(data),
    onSuccess: (response) => {
      // Invalidate and refetch offers lists
      queryClient.invalidateQueries({ queryKey: offerKeys.lists() });
      queryClient.invalidateQueries({ queryKey: offerKeys.myLists() });
      queryClient.invalidateQueries({ queryKey: offerKeys.engineerLists() });
      queryClient.invalidateQueries({ queryKey: offerKeys.stats() });

      // Invalidate offers for the specific request
      if (response.data) {
        queryClient.invalidateQueries({
          queryKey: offerKeys.byRequest(String(response.data.requestId ?? response.data.request_id))
        });

        // Add the new offer to cache
        queryClient.setQueryData(
          offerKeys.detail(String(response.data.id)),
          response
        );
      }
    },
  });
}

// Create offer with files mutation
export function useCreateOfferWithFiles() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ data, files }: { data: CreateOfferData; files?: File[] }) =>
      OfferService.createOfferWithFiles(data, files),
    onSuccess: (response) => {
      // Invalidate and refetch offers lists
      queryClient.invalidateQueries({ queryKey: offerKeys.lists() });
      queryClient.invalidateQueries({ queryKey: offerKeys.myLists() });
      queryClient.invalidateQueries({ queryKey: offerKeys.engineerLists() });
      queryClient.invalidateQueries({ queryKey: offerKeys.stats() });

      // Invalidate offers for the specific request
      if (response.data?.offer) {
        queryClient.invalidateQueries({
          queryKey: offerKeys.byRequest(response.data.offer.request_id.toString())
        });

        // Add the new offer to cache
        queryClient.setQueryData(
          offerKeys.detail(String(response.data.offer.id)),
          {
            success: true,
            data: response.data.offer,
            message: 'Success'
          }
        );
      }
    },
  });
}

// Update offer mutation
export function useUpdateOffer() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ id, data }: { id: string; data: UpdateOfferData }) =>
      OfferService.updateOffer(id, data),
    onSuccess: (response, { id }) => {
      // Update the offer in cache
      if (response.data) {
        queryClient.setQueryData(
          offerKeys.detail(id),
          response
        );
        
        // Invalidate offers for the specific request
        queryClient.invalidateQueries({ 
          queryKey: offerKeys.byRequest(String(response.data.requestId ?? response.data.request_id)) 
        });
      }
      
      // Invalidate lists to refetch with updated data
      queryClient.invalidateQueries({ queryKey: offerKeys.lists() });
      queryClient.invalidateQueries({ queryKey: offerKeys.myLists() });
      queryClient.invalidateQueries({ queryKey: offerKeys.engineerLists() });
    },
  });
}

// Delete offer mutation
export function useDeleteOffer() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (id: string) => OfferService.deleteOffer(id),
    onSuccess: (_, id) => {
      // Remove from cache
      queryClient.removeQueries({ queryKey: offerKeys.detail(id) });
      
      // Invalidate lists and stats
      queryClient.invalidateQueries({ queryKey: offerKeys.lists() });
      queryClient.invalidateQueries({ queryKey: offerKeys.myLists() });
      queryClient.invalidateQueries({ queryKey: offerKeys.engineerLists() });
      queryClient.invalidateQueries({ queryKey: offerKeys.stats() });
      
      // Note: We can't invalidate byRequest here because we don't have requestId
      // The UI should handle this by calling invalidateQueries for the specific request
    },
  });
}

// Accept offer mutation
export function useAcceptOffer() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (id: string) => OfferService.acceptOffer(id),
    onSuccess: (_, id) => {
      queryClient.invalidateQueries({ queryKey: offerKeys.detail(id) });

      // Invalidate lists and stats
      queryClient.invalidateQueries({ queryKey: offerKeys.lists() });
      queryClient.invalidateQueries({ queryKey: offerKeys.myLists() });
      queryClient.invalidateQueries({ queryKey: offerKeys.engineerLists() });
      queryClient.invalidateQueries({ queryKey: offerKeys.stats() });
    },
  });
}

// Reject offer mutation
export function useRejectOffer() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ id, reason }: { id: string; reason?: string }) =>
      OfferService.rejectOffer(id, reason),
    onSuccess: (_, { id }) => {
      queryClient.invalidateQueries({ queryKey: offerKeys.detail(id) });

      // Invalidate lists and stats
      queryClient.invalidateQueries({ queryKey: offerKeys.lists() });
      queryClient.invalidateQueries({ queryKey: offerKeys.myLists() });
      queryClient.invalidateQueries({ queryKey: offerKeys.engineerLists() });
      queryClient.invalidateQueries({ queryKey: offerKeys.stats() });
    },
  });
}

// Withdraw offer mutation (by engineer)
export function useWithdrawOffer() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (id: string) => OfferService.withdrawOffer(id),
    onSuccess: (_, id) => {
      queryClient.invalidateQueries({ queryKey: offerKeys.detail(id) });

      // Invalidate lists and stats
      queryClient.invalidateQueries({ queryKey: offerKeys.lists() });
      queryClient.invalidateQueries({ queryKey: offerKeys.myLists() });
      queryClient.invalidateQueries({ queryKey: offerKeys.engineerLists() });
      queryClient.invalidateQueries({ queryKey: offerKeys.stats() });
    },
  });
}

// Upload offer attachments mutation
export function useUploadOfferAttachments() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ id, files }: { id: string; files: File[] }) =>
      OfferService.uploadOfferAttachments(id, files),
    onSuccess: (_, { id }) => {
      // Invalidate offer detail to refetch with new attachments
      queryClient.invalidateQueries({ queryKey: offerKeys.detail(id) });
    },
  });
}

// Delete offer attachment mutation
export function useDeleteOfferAttachment() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ id, attachmentUrl }: { id: string; attachmentUrl: string }) =>
      OfferService.deleteOfferAttachment(id, attachmentUrl),
    onSuccess: (_, { id }) => {
      // Invalidate offer detail to refetch without deleted attachment
      queryClient.invalidateQueries({ queryKey: offerKeys.detail(id) });
    },
  });
}
