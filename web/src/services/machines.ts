import { apiClient } from '@/lib/api';
import { 
  Machine, 
  MachineStatus, 
  ApiResponse, 
  PaginatedResponse,
  CreateMachineData,
  UpdateMachineData,
  MachineFilters 
} from '@/types';

interface MachinePayload {
  machine: Machine;
  message?: string;
}

interface MachineWithFilesPayload {
  message: string;
  files_count: number;
  machine: Machine;
  uploaded_files: unknown[];
}

export class MachineService {
  // Get all machines with pagination and filters
  static async getMachines(
    page = 1,
    limit = 20,
    filters?: MachineFilters
  ): Promise<ApiResponse<PaginatedResponse<Machine>>> {
    try {
      const params = new URLSearchParams({
        page: page.toString(),
        page_size: limit.toString(),
      });

      if (filters) {
        if (filters.search) params.append('search', filters.search);
        if (filters.manufacturer) params.append('manufacturer', filters.manufacturer);
        if (filters.country) params.append('country', filters.country);
        if (filters.model) params.append('model', filters.model);
        if (filters.year) params.append('year', filters.year.toString());
        if (filters.year_from) params.append('year_from', filters.year_from.toString());
        if (filters.year_to) params.append('year_to', filters.year_to.toString());
        if (filters.archived !== undefined) params.append('archived', filters.archived.toString());
        if (filters.approval_status) params.append('approval_status', filters.approval_status);
      }

      return await apiClient.get<PaginatedResponse<Machine>>(`/machines?${params}`);
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Failed to fetch machines');
    }
  }

  // Get machine by ID
  static async getMachine(id: string | number): Promise<ApiResponse<Machine>> {
    try {
      const response = await apiClient.get<MachinePayload>(`/machines/${id}`);
      if (response.success && response.data?.machine) {
        return {
          ...response,
          data: response.data.machine,
        };
      }
      return response as unknown as ApiResponse<Machine>;
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Failed to fetch machine');
    }
  }

  // Search machines
  static async searchMachines(
    query: string,
    page = 1,
    limit = 20
  ): Promise<ApiResponse<PaginatedResponse<Machine>>> {
    try {
      const params = new URLSearchParams({
        q: query,
        page: page.toString(),
        page_size: limit.toString(),
      });

      return await apiClient.get<PaginatedResponse<Machine>>(`/machines/search?${params}`);
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Failed to search machines');
    }
  }

  // Create new machine
  static async createMachine(data: CreateMachineData): Promise<ApiResponse<Machine>> {
    try {
      const response = await apiClient.post<MachinePayload>('/machines', data);
      if (response.success && response.data?.machine) {
        return {
          ...response,
          data: response.data.machine,
        };
      }
      return response as unknown as ApiResponse<Machine>;
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Failed to create machine');
    }
  }

  // Create a new machine with files
  static async createMachineWithFiles(data: {
    data: CreateMachineData;
    files: File[];
  }): Promise<ApiResponse<{
    message: string;
    files_count: number;
    machine: Machine;
    uploaded_files: unknown[];
  }>> {
    try {
      const formData = new FormData();

      // Add machine data
      formData.append('manufacturer', data.data.manufacturer);
      formData.append('country', data.data.country);
      formData.append('model', data.data.model);
      formData.append('year', data.data.year.toString());
      formData.append('serial_number', data.data.serial_number);
      if (data.data.description) {
        formData.append('description', data.data.description);
      }

      // Add files
      data.files.forEach((file) => {
        formData.append('files', file);
      });

      return await apiClient.post<MachineWithFilesPayload>('/machines/with-files', formData, {
        headers: {
          'Content-Type': 'multipart/form-data',
        },
      });
    } catch (error: any) {
      throw new Error(error.response?.data?.error || error.message || 'Failed to create machine with files');
    }
  }

  // Update machine
  static async updateMachine(id: string | number, data: UpdateMachineData): Promise<ApiResponse<Machine>> {
    try {
      const response = await apiClient.put<MachinePayload>(`/machines/${id}`, data);
      if (response.success && response.data?.machine) {
        return {
          ...response,
          data: response.data.machine,
        };
      }
      return response as unknown as ApiResponse<Machine>;
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Failed to update machine');
    }
  }

  // Delete machine (admin only)
  static async deleteMachine(id: string | number): Promise<ApiResponse<void>> {
    try {
      return await apiClient.delete<void>(`/machines/${id}`);
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Failed to delete machine');
    }
  }

  // Archive machine
  static async archiveMachine(id: string | number): Promise<ApiResponse<void>> {
    try {
      return await apiClient.post<void>(`/machines/${id}/archive`);
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Failed to archive machine');
    }
  }

  // Restore machine
  static async restoreMachine(id: string | number): Promise<ApiResponse<void>> {
    try {
      return await apiClient.post<void>(`/machines/${id}/restore`);
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Failed to restore machine');
    }
  }

  // Approve machine (admin only)
  static async approveMachine(id: string | number): Promise<ApiResponse<void>> {
    try {
      return await apiClient.post<void>(`/machines/${id}/approve`);
    } catch (error: any) {
      throw new Error(error.response?.data?.message || error.response?.data?.error || 'Failed to approve machine');
    }
  }

  // Update machine status
  static async updateMachineStatus(id: string, status: MachineStatus): Promise<ApiResponse<Machine>> {
    try {
      return await apiClient.patch<Machine>(`/machines/${id}/status`, { status });
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Failed to update machine status');
    }
  }

  // Upload machine images
  static async uploadMachineImages(id: string, files: File[]): Promise<ApiResponse<string[]>> {
    try {
      const formData = new FormData();
      files.forEach((file, index) => {
        formData.append(`images`, file);
      });

      return await apiClient.upload<string[]>(`/machines/${id}/images`, formData);
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Failed to upload images');
    }
  }

  // Delete machine image
  static async deleteMachineImage(id: string, imageUrl: string): Promise<ApiResponse<void>> {
    try {
      return await apiClient.delete<void>(`/machines/${id}/images`, {
        data: { imageUrl }
      });
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Failed to delete image');
    }
  }

  // Get machine statistics (calculated from machines list)
  static async getMachineStats(): Promise<ApiResponse<{
    total: number;
    active: number;
    maintenance: number;
    outOfService: number;
    byType: Record<string, number>;
    byManufacturer: Record<string, number>;
  }>> {
    try {
      // Get all machines to calculate statistics
      const response = await apiClient.get<PaginatedResponse<Machine>>('/machines?page_size=1000');

      if (!response.success || !response.data) {
        throw new Error('Failed to fetch machines for statistics');
      }

      const machines = response.data.items ?? response.data.data ?? [];

      // Calculate statistics
      const byType: Record<string, number> = {};
      const byManufacturer: Record<string, number> = {};

      machines.forEach(machine => {
        // Count by type
        if (machine.type) {
          byType[machine.type] = (byType[machine.type] || 0) + 1;
        }

        // Count by manufacturer
        if (machine.manufacturer) {
          byManufacturer[machine.manufacturer] = (byManufacturer[machine.manufacturer] || 0) + 1;
        }
      });

      const stats = {
        total: machines.length,
        active: machines.filter(m => m.status === 'active').length,
        maintenance: machines.filter(m => m.status === 'maintenance').length,
        outOfService: machines.filter(m => m.status === 'out_of_service').length,
        byType,
        byManufacturer,
      };

      return {
        success: true,
        data: stats,
        message: 'Statistics calculated successfully',
      };
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Failed to fetch machine statistics');
    }
  }

  // Get machine types from the real machines endpoint.
  static async getMachineTypes(): Promise<ApiResponse<string[]>> {
    try {
      const machinesResponse = await this.getMachines(1, 1000);
      const machines = machinesResponse.data?.items ?? machinesResponse.data?.data ?? [];
      const types = Array.from(new Set(machines.map(machine => machine.type).filter(Boolean)));

      return {
        success: true,
        data: types as string[],
        message: 'Machine types calculated successfully',
      };
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Failed to fetch machine types');
    }
  }

  // Get manufacturers from the real machines endpoint.
  static async getManufacturers(): Promise<ApiResponse<string[]>> {
    try {
      const machinesResponse = await this.getMachines(1, 1000);
      const machines = machinesResponse.data?.items ?? machinesResponse.data?.data ?? [];
      const manufacturers = Array.from(
        new Set(machines.map(machine => machine.manufacturer).filter(Boolean))
      );

      return {
        success: true,
        data: manufacturers,
        message: 'Manufacturers calculated successfully',
      };
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Failed to fetch manufacturers');
    }
  }
}
