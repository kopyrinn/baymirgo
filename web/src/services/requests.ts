import { apiClient } from '@/lib/api';
import {
  RepairRequest,
  RequestStatus,
  Priority,
  ApiResponse,
  PaginatedResponse,
  CreateRequestData,
  UpdateRequestData,
  RequestFilters,
  AvailabilityRequestResponseData,
  CompleteWorkData,
} from '@/types';
import { API_CONFIG, AUTH_CONFIG } from '@/constants';

interface RequestPayload {
  request: RepairRequest;
  message?: string;
}

function getRequestErrorMessage(error: unknown, fallback: string): string {
  if (
    error &&
    typeof error === 'object' &&
    'response' in error &&
    error.response &&
    typeof error.response === 'object' &&
    'data' in error.response &&
    error.response.data &&
    typeof error.response.data === 'object'
  ) {
    const data = error.response.data as { message?: unknown; error?: unknown };
    if (typeof data.message === 'string' && data.message.trim()) return data.message;
    if (typeof data.error === 'string' && data.error.trim()) return data.error;
  }

  if (error instanceof Error && error.message.trim()) {
    return error.message;
  }

  return fallback;
}

function appendRequestFilters(params: URLSearchParams, filters?: RequestFilters): void {
  if (!filters) return;

  if (filters.search) params.append('search', filters.search);
  if (filters.status) params.append('status', filters.status);
  if (filters.priority) params.append('priority', filters.priority);
  if (filters.customerId ?? filters.customer_id) {
    params.append('customer_id', String(filters.customerId ?? filters.customer_id));
  }
  if (filters.machineId ?? filters.machine_id) {
    params.append('machine_id', String(filters.machineId ?? filters.machine_id));
  }
  if (filters.targetEngineerId ?? filters.target_engineer_id) {
    params.append(
      'target_engineer_id',
      String(filters.targetEngineerId ?? filters.target_engineer_id)
    );
  }
  if (filters.sourceAvailabilitySlotId ?? filters.source_availability_slot_id) {
    params.append(
      'source_availability_slot_id',
      String(filters.sourceAvailabilitySlotId ?? filters.source_availability_slot_id)
    );
  }
  if (filters.requestSource ?? filters.request_source) {
    params.append('request_source', String(filters.requestSource ?? filters.request_source));
  }
  if (filters.dateFrom) params.append('date_from', filters.dateFrom);
  if (filters.dateTo) params.append('date_to', filters.dateTo);
}

export class RequestService {
  // Get all requests with pagination and filters
  static async getRequests(
    page = 1,
    limit = 20,
    filters?: RequestFilters
  ): Promise<ApiResponse<PaginatedResponse<RepairRequest>>> {
    try {
      const params = new URLSearchParams();

      // Add pagination parameters (API uses page_size instead of limit)
      params.append('page', page.toString());
      params.append('page_size', limit.toString());

      appendRequestFilters(params, filters);

      const url = `/requests?${params.toString()}`;

      const response = await apiClient.get<{
        items: RepairRequest[];
        total: number;
        page: number;
        pageSize: number;
        totalPages: number;
      }>(url);

      // Transform API response to match our expected format
      const transformedResponse: ApiResponse<PaginatedResponse<RepairRequest>> = {
        success: response.success,
        data: {
          data: response.data?.items || [],
          pagination: {
            page: response.data?.page || 1,
            limit: response.data?.pageSize || limit,
            total: response.data?.total || 0,
            totalPages: response.data?.totalPages || 1,
          },
        },
        message: response.message,
      };

      return transformedResponse;
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Failed to fetch requests');
    }
  }

  // Get request by ID
  static async getRequest(id: string): Promise<ApiResponse<RepairRequest>> {
    try {
      const response = await apiClient.get<{ request: RepairRequest }>(`/requests/${id}`);

      // Transform API response to match our expected format
      const transformedResponse: ApiResponse<RepairRequest> = {
        success: response.success,
        data: response.data?.request,
        message: response.message,
      };

      return transformedResponse;
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Failed to fetch request');
    }
  }

  // Create new request
  static async createRequest(data: CreateRequestData): Promise<ApiResponse<RepairRequest>> {
    try {
      // Transform data to match API structure from REQUEST_FLOW.MD
      const requestData: Record<string, unknown> = {
        machine_id: data.machine_id,
        title: data.title,
        description: data.description,
        priority: data.priority,
        location: data.location,
        attachments: data.attachments || [],
      };
      if (data.target_engineer_id) requestData.target_engineer_id = data.target_engineer_id;
      if (data.source_availability_slot_id) {
        requestData.source_availability_slot_id = data.source_availability_slot_id;
      }
      if (data.request_source) requestData.request_source = data.request_source;
      if (data.budget !== undefined && data.budget !== null && data.budget > 0) {
        requestData.budget = data.budget;
      }
      if (data.deadline) requestData.deadline = data.deadline;

      const response = await apiClient.post<{ request: RepairRequest }>('/requests', requestData);

      return {
        success: response.success,
        data: response.data?.request,
        message: response.message,
      };
    } catch (error: unknown) {
      throw new Error(getRequestErrorMessage(error, 'Не удалось создать заявку'));
    }
  }

  // Create new request with files
  static async createRequestWithFiles(
    data: CreateRequestData,
    files?: File[]
  ): Promise<
    ApiResponse<{
      files_count: number;
      message: string;
      request: RepairRequest;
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
    }>
  > {
    try {
      const formData = new FormData();

      // Add form fields
      formData.append('machine_id', data.machine_id.toString());
      if (data.target_engineer_id) {
        formData.append('target_engineer_id', data.target_engineer_id.toString());
      }
      if (data.source_availability_slot_id) {
        formData.append('source_availability_slot_id', data.source_availability_slot_id.toString());
      }
      if (data.request_source) {
        formData.append('request_source', data.request_source);
      }
      formData.append('title', data.title);
      formData.append('description', data.description);
      formData.append('priority', data.priority);
      formData.append('location', data.location);

      if (data.budget) {
        formData.append('budget', data.budget.toString());
      }

      if (data.deadline) {
        formData.append('deadline', data.deadline);
      }

      // Add files
      if (files && files.length > 0) {
        files.forEach(file => {
          formData.append('files', file);
        });
      }

      const response = await fetch(`${API_CONFIG.baseURL}/requests/with-files`, {
        method: 'POST',
        headers: {
          Authorization: `Bearer ${localStorage.getItem(AUTH_CONFIG.tokenKey)}`,
        },
        body: formData,
      });

      if (!response.ok) {
        const errorData = await response.json().catch(() => ({}));
        throw new Error(errorData.message || errorData.error || `HTTP error! status: ${response.status}`);
      }

      const result = await response.json();

      return {
        success: true,
        data: result,
        message: result.message || 'Request created successfully',
      };
    } catch (error: unknown) {
      throw new Error(getRequestErrorMessage(error, 'Не удалось создать заявку'));
    }
  }

  // Update request
  static async updateRequest(
    id: string,
    data: UpdateRequestData
  ): Promise<ApiResponse<RepairRequest>> {
    try {
      const response = await apiClient.put<RequestPayload>(`/requests/${id}`, data);

      return {
        success: response.success,
        data: response.data?.request,
        message: response.message ?? response.data?.message,
      };
    } catch (error: unknown) {
      throw new Error(getRequestErrorMessage(error, 'Failed to update request'));
    }
  }

  // Delete request
  static async deleteRequest(id: string): Promise<ApiResponse<void>> {
    try {
      return await apiClient.delete<void>(`/requests/${id}`);
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Failed to delete request');
    }
  }

  // Update request status
  static async updateRequestStatus(
    id: string,
    status: RequestStatus
  ): Promise<ApiResponse<void>> {
    try {
      return await apiClient.put<void>(`/requests/${id}/status`, { status });
    } catch (error: unknown) {
      throw new Error(getRequestErrorMessage(error, 'Failed to update request status'));
    }
  }

  static async respondToAvailabilityRequest(
    id: string,
    data: AvailabilityRequestResponseData
  ): Promise<ApiResponse<RepairRequest>> {
    try {
      const response = await apiClient.post<RequestPayload>(
        `/requests/${id}/availability-response`,
        data
      );

      return {
        success: response.success,
        data: response.data?.request,
        message: response.message ?? response.data?.message,
      };
    } catch (error: unknown) {
      throw new Error(getRequestErrorMessage(error, 'Failed to respond to availability request'));
    }
  }

  static async completeWork(
    id: string,
    data: CompleteWorkData
  ): Promise<ApiResponse<{ repair_history?: unknown }>> {
    try {
      return await apiClient.post<{ repair_history?: unknown }>(
        `/requests/${id}/complete-work`,
        data
      );
    } catch (error: unknown) {
      throw new Error(getRequestErrorMessage(error, 'Не удалось завершить работу'));
    }
  }

  // Update request priority
  static async updateRequestPriority(
    id: string,
    priority: Priority
  ): Promise<ApiResponse<RepairRequest>> {
    return this.updateRequest(id, { priority });
  }

  // Upload request attachments
  static async uploadRequestAttachments(id: string, files: File[]): Promise<ApiResponse<string[]>> {
    try {
      const formData = new FormData();
      files.forEach(file => {
        formData.append('attachments', file);
      });

      return await apiClient.upload<string[]>(`/requests/${id}/attachments`, formData);
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Failed to upload attachments');
    }
  }

  // Delete request attachment
  static async deleteRequestAttachment(
    id: string,
    attachmentUrl: string
  ): Promise<ApiResponse<void>> {
    try {
      return await apiClient.delete<void>(`/requests/${id}/attachments`, {
        data: { attachmentUrl },
      });
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Failed to delete attachment');
    }
  }

  // Get my requests (for customers)
  static async getMyRequests(
    customerId?: string | number | null,
    page = 1,
    limit = 20,
    filters?: Omit<RequestFilters, 'customerId' | 'customer_id'>
  ): Promise<ApiResponse<PaginatedResponse<RepairRequest>>> {
    try {
      const params = new URLSearchParams({
        page: page.toString(),
        page_size: limit.toString(),
      });

      if (customerId) {
        params.append('customer_id', String(customerId));
      }
      appendRequestFilters(params, filters);

      return await apiClient.get<PaginatedResponse<RepairRequest>>(`/requests?${params}`);
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Failed to fetch my requests');
    }
  }

  // Get request statistics (calculated from requests list)
  static async getRequestStats(filters?: RequestFilters): Promise<
    ApiResponse<{
      total: number;
      pending: number;
      inProgress: number;
      completed: number;
      cancelled: number;
      byPriority: Record<Priority, number>;
      byStatus: Record<RequestStatus, number>;
    }>
  > {
    try {
      const params = new URLSearchParams({ page_size: '1000' });
      appendRequestFilters(params, filters);

      const response = await apiClient.get<PaginatedResponse<RepairRequest>>(
        `/requests?${params}`
      );

      if (!response.success || !response.data) {
        throw new Error('Failed to fetch requests for statistics');
      }

      const requests = response.data.items ?? response.data.data ?? [];

      // Calculate statistics
      const stats = {
        total: requests.length,
        pending: requests.filter(r => r.status === 'pending').length,
        inProgress: requests.filter(r => r.status === 'active' || r.status === 'in_progress').length,
        completed: requests.filter(r => r.status === 'completed').length,
        cancelled: requests.filter(r => r.status === 'cancelled').length,
        byPriority: {
          low: requests.filter(r => r.priority === 'low').length,
          medium: requests.filter(r => r.priority === 'medium').length,
          high: requests.filter(r => r.priority === 'high').length,
          critical: requests.filter(r => r.priority === 'critical').length,
        } as Record<Priority, number>,
        byStatus: {
          pending: requests.filter(r => r.status === 'pending').length,
          active: requests.filter(r => r.status === 'active').length,
          in_progress: requests.filter(r => r.status === 'in_progress').length,
          completed: requests.filter(r => r.status === 'completed').length,
          cancelled: requests.filter(r => r.status === 'cancelled').length,
          rejected: requests.filter(r => r.status === 'rejected').length,
        } as Record<RequestStatus, number>,
      };

      return {
        success: true,
        data: stats,
        message: 'Statistics calculated successfully',
      };
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Failed to fetch request statistics');
    }
  }

  // Assign engineer to request
  static async assignEngineer(
    requestId: string,
    engineerId: string
  ): Promise<ApiResponse<RepairRequest>> {
    try {
      return await apiClient.patch<RepairRequest>(`/requests/${requestId}/assign`, { engineerId });
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Failed to assign engineer');
    }
  }

  // Unassign engineer from request
  static async unassignEngineer(requestId: string): Promise<ApiResponse<RepairRequest>> {
    try {
      return await apiClient.patch<RepairRequest>(`/requests/${requestId}/unassign`);
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Failed to unassign engineer');
    }
  }
}
