import { apiClient } from '@/lib/api';
import { 
  Offer, 
  OfferStatus,
  ApiResponse, 
  PaginatedResponse,
  CreateOfferData,
  UpdateOfferData,
  OfferFilters 
} from '@/types';

interface OfferPayload {
  offer: Offer;
  message?: string;
}

interface CreateOfferWithFilesPayload {
  message: string;
  files_count: number;
  offer: Offer;
  uploaded_files: Array<{
    id: number;
    original_name: string;
    storage_name: string;
    storage_path: string;
    mime_type: string;
    file_type: string;
    size: number;
    status: string;
    uploader_id: number;
    entity_type: string;
    entity_id: number;
    description: string;
    tags: string[];
    created_at: string;
  }>;
}

interface OfferCollectionPayload {
  count?: number;
  data?: Offer[];
  engineer_id?: number;
  items?: Offer[];
  offers?: Offer[];
  total_count?: number;
  page?: number;
  pageSize?: number;
  pagination?: {
    limit?: number;
    page?: number;
    total?: number;
    totalPages?: number;
  };
  request_id?: number;
  total?: number;
  totalPages?: number;
}

type TopLevelPayload<T extends object> = ApiResponse<T> & Partial<T>;

function getOfferCollection(payload: OfferCollectionPayload | undefined): {
  offers: Offer[];
  total: number;
} {
  const offers = payload?.offers ?? payload?.items ?? payload?.data ?? [];
  const total =
    payload?.count ??
    payload?.total_count ??
    payload?.total ??
    payload?.pagination?.total ??
    offers.length;

  return { offers, total };
}

const getApiErrorMessage = (error: unknown, fallback: string) => {
  const maybeError = error as {
    response?: { data?: { error?: unknown; message?: unknown } };
    message?: unknown;
  };
  const apiMessage = maybeError.response?.data?.error ?? maybeError.response?.data?.message;

  if (typeof apiMessage === 'string' && apiMessage.trim()) return apiMessage;
  if (typeof maybeError.message === 'string' && maybeError.message.trim()) return maybeError.message;
  return fallback;
};

export class OfferService {
  // Get all offers with pagination and filters
  static async getOffers(
    page = 1,
    limit = 20,
    filters?: OfferFilters
  ): Promise<ApiResponse<PaginatedResponse<Offer>>> {
    try {
      const params = new URLSearchParams({
        page: page.toString(),
        limit: limit.toString(),
      });

      if (filters) {
        if (filters.search) params.append('search', filters.search);
        if (filters.status) params.append('status', filters.status);
        if (filters.requestId ?? filters.request_id) {
          params.append('request_id', String(filters.requestId ?? filters.request_id));
        }
        if (filters.engineerId ?? filters.engineer_id) {
          params.append('engineer_id', String(filters.engineerId ?? filters.engineer_id));
        }
        if (filters.priceFrom) params.append('price_min', filters.priceFrom.toString());
        if (filters.priceTo) params.append('price_max', filters.priceTo.toString());
        if (filters.dateFrom) params.append('dateFrom', filters.dateFrom);
        if (filters.dateTo) params.append('dateTo', filters.dateTo);
      }

      return await apiClient.get<PaginatedResponse<Offer>>(`/offers?${params}`);
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Failed to fetch offers');
    }
  }

  // Get offer by ID
  static async getOffer(id: string): Promise<ApiResponse<Offer>> {
    try {
      const response = await apiClient.get<OfferPayload>(`/offers/${id}`);
      if (response.success && response.data?.offer) {
        return {
          ...response,
          data: response.data.offer,
        };
      }
      return response as unknown as ApiResponse<Offer>;
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Failed to fetch offer');
    }
  }

  // Create new offer
  static async createOffer(data: CreateOfferData): Promise<ApiResponse<Offer>> {
    try {
      const response = await apiClient.post<OfferPayload>('/offers', data);
      const payload = (response.data ?? response) as TopLevelPayload<OfferPayload>;
      if (response.success && payload.offer) {
        return {
          ...response,
          data: payload.offer,
          message: response.message ?? payload.message,
        };
      }
      return response as unknown as ApiResponse<Offer>;
    } catch (error: unknown) {
      throw new Error(getApiErrorMessage(error, 'Failed to create offer'));
    }
  }

  // Create new offer with files
  static async createOfferWithFiles(
    data: CreateOfferData,
    files?: File[]
  ): Promise<ApiResponse<CreateOfferWithFilesPayload>> {
    try {
      const formData = new FormData();

      // Add form fields
      formData.append('request_id', data.request_id.toString());
      formData.append('price', data.price.toString());
      formData.append('description', data.description);
      formData.append('estimated_duration', data.estimated_duration.toString());

      if (data.start_date) {
        formData.append('start_date', data.start_date);
      }

      // Add files
      if (files && files.length > 0) {
        files.forEach(file => {
          formData.append('files', file);
        });
      }

      const response = await apiClient.upload<CreateOfferWithFilesPayload>('/offers/with-files', formData);
      const payload = (response.data ?? response) as TopLevelPayload<CreateOfferWithFilesPayload>;

      if (response.success && payload.offer) {
        return {
          ...response,
          data: payload as CreateOfferWithFilesPayload,
          message: response.message ?? payload.message,
        };
      }

      return response;
    } catch (error: unknown) {
      throw new Error(getApiErrorMessage(error, 'Failed to create offer with files'));
    }
  }

  // Update offer
  static async updateOffer(id: string, data: UpdateOfferData): Promise<ApiResponse<Offer>> {
    try {
      const response = await apiClient.put<OfferPayload>(`/offers/${id}`, data);
      if (response.success && response.data?.offer) {
        return {
          ...response,
          data: response.data.offer,
        };
      }
      return response as unknown as ApiResponse<Offer>;
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Failed to update offer');
    }
  }

  // Delete offer
  static async deleteOffer(id: string): Promise<ApiResponse<void>> {
    try {
      return await apiClient.delete<void>(`/offers/${id}`);
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Failed to delete offer');
    }
  }

  // Accept offer
  static async acceptOffer(id: string): Promise<ApiResponse<void>> {
    try {
      const response = await apiClient.post<{ message?: string }>(`/offers/${id}/accept`);
      return {
        success: response.success,
        message: response.message ?? response.data?.message,
      };
    } catch (error: unknown) {
      throw new Error(getApiErrorMessage(error, 'Failed to accept offer'));
    }
  }

  // Reject offer
  static async rejectOffer(id: string, reason?: string): Promise<ApiResponse<void>> {
    try {
      const response = await apiClient.post<{ message?: string }>(`/offers/${id}/reject`, { reason });
      return {
        success: response.success,
        message: response.message ?? response.data?.message,
      };
    } catch (error: unknown) {
      throw new Error(getApiErrorMessage(error, 'Failed to reject offer'));
    }
  }

  // Withdraw offer (by engineer)
  static async withdrawOffer(id: string): Promise<ApiResponse<void>> {
    try {
      const response = await apiClient.post<{ message?: string }>(`/offers/${id}/withdraw`);
      return {
        success: response.success,
        message: response.message ?? response.data?.message,
      };
    } catch (error: unknown) {
      throw new Error(getApiErrorMessage(error, 'Failed to withdraw offer'));
    }
  }

  // Get offers for a specific request
  static async getOffersByRequest(
    requestId: string,
    page = 1,
    limit = 20
  ): Promise<ApiResponse<PaginatedResponse<Offer>>> {
    try {
      const params = new URLSearchParams({
        page: page.toString(),
        limit: limit.toString(),
      });

      const response = await apiClient.get<OfferCollectionPayload>(
        `/requests/${requestId}/offers?${params}`
      );
      const payload = response.data;
      const { offers, total } = getOfferCollection(payload);

      // Transform API response to match our expected format
      const transformedResponse: ApiResponse<PaginatedResponse<Offer>> = {
        success: response.success,
        data: {
          data: offers,
          pagination: {
            page: payload?.page ?? payload?.pagination?.page ?? page,
            limit: payload?.pagination?.limit ?? limit,
            total,
            totalPages:
              payload?.totalPages ??
              payload?.pagination?.totalPages ??
              Math.ceil(total / limit),
          }
        },
        message: response.message
      };

      return transformedResponse;
    } catch (error: unknown) {
      throw new Error(getApiErrorMessage(error, 'Failed to fetch offers for request'));
    }
  }

  // Get engineer's offers (for engineers or admin)
  static async getEngineerOffers(
    engineerId: string | number,
    page = 1,
    limit = 20,
    filters?: Omit<OfferFilters, 'engineerId'>
  ): Promise<ApiResponse<{count: number; engineer_id: number; offers: Offer[]}>> {
    try {
      const params = new URLSearchParams({
        page: page.toString(),
        limit: limit.toString(),
      });

      if (filters) {
        if (filters.search) params.append('search', filters.search);
        if (filters.status) params.append('status', filters.status);
        if (filters.requestId ?? filters.request_id) {
          params.append('request_id', String(filters.requestId ?? filters.request_id));
        }
        if (filters.priceFrom) params.append('price_min', filters.priceFrom.toString());
        if (filters.priceTo) params.append('price_max', filters.priceTo.toString());
        if (filters.dateFrom) params.append('dateFrom', filters.dateFrom);
        if (filters.dateTo) params.append('dateTo', filters.dateTo);
      }

      const response = await apiClient.get<OfferCollectionPayload>(
        `/engineers/${engineerId}/offers?${params}`
      );
      const payload = response.data;
      const { offers, total } = getOfferCollection(payload);

      return {
        success: true,
        data: {
          count: total,
          engineer_id: payload?.engineer_id ?? Number(engineerId),
          offers,
        },
        message: response.message ?? 'Success'
      };
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Failed to fetch engineer offers');
    }
  }

  // Get current engineer's offers with request and machine details
  static async getMyOffers(
    engineerId: string | number,
    page = 1,
    limit = 100,
    filters?: Omit<OfferFilters, 'engineerId'>
  ): Promise<ApiResponse<{ count: number; engineer_id: number; offers: Offer[] }>> {
    try {
      const params = new URLSearchParams({
        page: page.toString(),
        limit: limit.toString(),
      });

      if (filters) {
        if (filters.search) params.append('search', filters.search);
        if (filters.status) params.append('status', filters.status);
        if (filters.requestId ?? filters.request_id) {
          params.append('request_id', String(filters.requestId ?? filters.request_id));
        }
        if (filters.priceFrom) params.append('price_min', filters.priceFrom.toString());
        if (filters.priceTo) params.append('price_max', filters.priceTo.toString());
        if (filters.dateFrom) params.append('dateFrom', filters.dateFrom);
        if (filters.dateTo) params.append('dateTo', filters.dateTo);
      }

      const response = await apiClient.get<OfferCollectionPayload>(`/offers/my?${params}`);
      const payload = response.data;
      const { offers, total } = getOfferCollection(payload);

      return {
        success: true,
        data: {
          count: total,
          engineer_id: payload?.engineer_id ?? Number(engineerId),
          offers,
        },
        message: response.message ?? 'Success',
      };
    } catch (error: unknown) {
      throw new Error(getApiErrorMessage(error, 'Failed to fetch my offers'));
    }
  }

  // Get offer statistics
  static async getOfferStats(): Promise<ApiResponse<{
    total: number;
    pending: number;
    accepted: number;
    rejected: number;
    withdrawn: number;
    averagePrice: number;
    byStatus: Record<OfferStatus, number>;
  }>> {
    try {
      return await apiClient.get('/offers/stats');
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Failed to fetch offer statistics');
    }
  }

  // Upload offer attachments
  static async uploadOfferAttachments(id: string, files: File[]): Promise<ApiResponse<string[]>> {
    try {
      const formData = new FormData();
      files.forEach((file) => {
        formData.append('attachments', file);
      });

      return await apiClient.upload<string[]>(`/offers/${id}/attachments`, formData);
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Failed to upload attachments');
    }
  }

  // Delete offer attachment
  static async deleteOfferAttachment(id: string, attachmentUrl: string): Promise<ApiResponse<void>> {
    try {
      return await apiClient.delete<void>(`/offers/${id}/attachments`, {
        data: { attachmentUrl }
      });
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Failed to delete attachment');
    }
  }
}
