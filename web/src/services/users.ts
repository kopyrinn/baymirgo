import { apiClient } from '@/lib/api';
import { normalizeUserResponse, toUserUpdatePayload } from '@/lib/user-utils';
import { User, UserRole, ApiResponse, PaginatedResponse } from '@/types';

export interface UserFilters {
  search?: string;
  role?: UserRole;
  isActive?: boolean;
  dateFrom?: string;
  dateTo?: string;
}

export interface CreateUserData {
  email: string;
  firstName: string;
  lastName: string;
  role: UserRole;
  phone?: string;
  company?: string;
  password: string;
}

export interface UpdateUserData {
  firstName?: string;
  lastName?: string;
  phone?: string;
  company?: string;
  isActive?: boolean;
}

export class UserService {
  // Get all users with pagination and filters (admin only)
  static async getUsers(
    page = 1,
    limit = 20,
    filters?: UserFilters
  ): Promise<ApiResponse<PaginatedResponse<User>>> {
    try {
      const params = new URLSearchParams({
        page: page.toString(),
        limit: limit.toString(),
      });

      if (filters) {
        if (filters.search) params.append('search', filters.search);
        if (filters.role) params.append('role', filters.role);
        if (filters.isActive !== undefined) params.append('isActive', filters.isActive.toString());
        if (filters.dateFrom) params.append('dateFrom', filters.dateFrom);
        if (filters.dateTo) params.append('dateTo', filters.dateTo);
      }

      return await apiClient.get<PaginatedResponse<User>>(`/users?${params}`);
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Failed to fetch users');
    }
  }

  // Get user by ID
  static async getUser(id: string): Promise<ApiResponse<User>> {
    try {
      const response = await apiClient.get(`/users/${id}`);
      const normalizedUser = normalizeUserResponse((response.data as any)?.user ?? response.data);

      if (!normalizedUser) {
        throw new Error('Failed to normalize user');
      }

      return {
        success: true,
        data: normalizedUser,
        message: response.message || 'Success',
      };
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Failed to fetch user');
    }
  }

  // Get public engineer profile for customer-facing offer screens
  static async getEngineerPublicProfile(id: string): Promise<ApiResponse<User>> {
    try {
      const response = await apiClient.get(`/engineers/${id}/profile`);
      const normalizedUser = normalizeUserResponse(
        (response.data as any)?.engineer ?? response.data
      );

      if (!normalizedUser) {
        throw new Error('Failed to normalize engineer profile');
      }

      return {
        success: true,
        data: normalizedUser,
        message: response.message || 'Success',
      };
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Failed to fetch engineer profile');
    }
  }

  // Create new user (admin only)
  static async createUser(data: CreateUserData): Promise<ApiResponse<User>> {
    try {
      const response = await apiClient.post('/users', {
        name: data.firstName,
        surname: data.lastName,
        email: data.email,
        phone: data.phone,
        company_name: data.company,
        role: data.role,
        password: data.password,
      });
      const normalizedUser = normalizeUserResponse((response.data as any)?.user ?? response.data);

      if (!normalizedUser) {
        throw new Error('Failed to normalize created user');
      }

      return {
        success: true,
        data: normalizedUser,
        message: response.message || 'User created successfully',
      };
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Failed to create user');
    }
  }

  // Update user (admin or self)
  static async updateUser(id: string, data: UpdateUserData): Promise<ApiResponse<User>> {
    try {
      const response = await apiClient.put(
        `/users/${id}`,
        toUserUpdatePayload({
          firstName: data.firstName,
          lastName: data.lastName,
          phone: data.phone,
          company: data.company,
        })
      );
      const normalizedUser = normalizeUserResponse((response as any).user ?? response);

      if (!normalizedUser) {
        throw new Error('Failed to normalize updated user');
      }

      return {
        success: true,
        data: normalizedUser,
        message: (response as any).message || 'User updated successfully',
      };
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Failed to update user');
    }
  }

  // Delete user (admin only)
  static async deleteUser(id: string): Promise<ApiResponse<void>> {
    try {
      return await apiClient.delete<void>(`/users/${id}`);
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Failed to delete user');
    }
  }

  // Activate/deactivate user (admin only)
  static async toggleUserStatus(id: string, isActive: boolean): Promise<ApiResponse<User>> {
    try {
      return await apiClient.patch<User>(`/users/${id}/status`, { isActive });
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Failed to update user status');
    }
  }

  // Change user role (admin only)
  static async changeUserRole(id: string, role: UserRole): Promise<ApiResponse<User>> {
    try {
      return await apiClient.patch<User>(`/users/${id}/role`, { role });
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Failed to change user role');
    }
  }

  // Get user statistics (admin only)
  static async getUserStats(): Promise<
    ApiResponse<{
      total: number;
      active: number;
      inactive: number;
      byRole: Record<UserRole, number>;
      recentRegistrations: number;
    }>
  > {
    try {
      return await apiClient.get('/users/stats');
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Failed to fetch user statistics');
    }
  }

  // Get engineers list (for assignment)
  static async getEngineers(): Promise<ApiResponse<User[]>> {
    try {
      const response = await apiClient.get('/engineers');
      const rawEngineers =
        response.data && typeof response.data === 'object' && 'engineers' in response.data
          ? (response.data as { engineers?: unknown }).engineers
          : response.data;

      return {
        success: true,
        data: Array.isArray(rawEngineers)
          ? rawEngineers
              .map(engineer => normalizeUserResponse(engineer))
              .filter((engineer): engineer is User => Boolean(engineer))
          : [],
        message: response.message || 'Success',
      };
    } catch (error: any) {
      throw new Error(error.response?.data?.message || error.response?.data?.error || 'Failed to fetch engineers');
    }
  }

  // Get customers list (admin only)
  static async getCustomers(
    page = 1,
    limit = 20,
    search?: string
  ): Promise<ApiResponse<PaginatedResponse<User>>> {
    try {
      const params = new URLSearchParams({
        page: page.toString(),
        limit: limit.toString(),
      });

      if (search) params.append('search', search);

      return await apiClient.get<PaginatedResponse<User>>(`/users/customers?${params}`);
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Failed to fetch customers');
    }
  }

  // Upload user avatar
  static async uploadAvatar(id: string, file: File): Promise<ApiResponse<string>> {
    try {
      const formData = new FormData();
      formData.append('avatar', file);

      return await apiClient.upload<string>(`/users/${id}/avatar`, formData);
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Failed to upload avatar');
    }
  }

  // Delete user avatar
  static async deleteAvatar(id: string): Promise<ApiResponse<void>> {
    try {
      return await apiClient.delete<void>(`/users/${id}/avatar`);
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Failed to delete avatar');
    }
  }

  // Reset user password (admin only)
  static async resetUserPassword(id: string): Promise<ApiResponse<{ temporaryPassword: string }>> {
    try {
      return await apiClient.post<{ temporaryPassword: string }>(`/users/${id}/reset-password`);
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Failed to reset password');
    }
  }

  // Send password reset email
  static async sendPasswordResetEmail(email: string): Promise<ApiResponse<void>> {
    try {
      return await apiClient.post<void>('/users/forgot-password', { email });
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Failed to send password reset email');
    }
  }

  // Verify email
  static async verifyEmail(token: string): Promise<ApiResponse<void>> {
    try {
      return await apiClient.post<void>('/users/verify-email', { token });
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Failed to verify email');
    }
  }

  // Resend verification email
  static async resendVerificationEmail(): Promise<ApiResponse<void>> {
    try {
      return await apiClient.post<void>('/users/resend-verification');
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Failed to resend verification email');
    }
  }
}
