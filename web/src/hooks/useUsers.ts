import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { UserService, UserFilters, CreateUserData, UpdateUserData } from '@/services/users';
import { UserRole } from '@/types';

// Query keys
export const userKeys = {
  all: ['users'] as const,
  lists: () => [...userKeys.all, 'list'] as const,
  list: (filters?: UserFilters) => [...userKeys.lists(), { filters }] as const,
  details: () => [...userKeys.all, 'detail'] as const,
  detail: (id: string) => [...userKeys.details(), id] as const,
  stats: () => [...userKeys.all, 'stats'] as const,
  engineers: () => [...userKeys.all, 'engineers'] as const,
  engineerProfile: (id: string | number) =>
    [...userKeys.engineers(), 'profile', String(id)] as const,
  customers: () => [...userKeys.all, 'customers'] as const,
};

// Get users with pagination and filters (admin only)
export function useUsers(
  page = 1,
  limit = 20,
  filters?: UserFilters,
  options?: { enabled?: boolean }
) {
  return useQuery({
    queryKey: userKeys.list(filters),
    queryFn: () => UserService.getUsers(page, limit, filters),
    select: (data) => data.data,
    enabled: options?.enabled ?? true,
  });
}

// Get single user
export function useUser(id: string) {
  return useQuery({
    queryKey: userKeys.detail(id),
    queryFn: () => UserService.getUser(id),
    select: (data) => data.data,
    enabled: !!id,
  });
}

// Get user statistics (admin only)
export function useUserStats() {
  return useQuery({
    queryKey: userKeys.stats(),
    queryFn: () => UserService.getUserStats(),
    select: (data) => data.data,
  });
}

// Get engineers list
export function useEngineers() {
  return useQuery({
    queryKey: userKeys.engineers(),
    queryFn: () => UserService.getEngineers(),
    select: (data) => data.data,
    staleTime: 5 * 60 * 1000, // 5 minutes
  });
}

// Get public engineer profile
export function useEngineerPublicProfile(id?: string | number | null) {
  return useQuery({
    queryKey: userKeys.engineerProfile(String(id ?? '')),
    queryFn: () => UserService.getEngineerPublicProfile(String(id)),
    select: data => data.data,
    enabled: Boolean(id),
  });
}

// Get customers list (admin only)
export function useCustomers(
  page = 1,
  limit = 20,
  search?: string
) {
  return useQuery({
    queryKey: userKeys.customers(),
    queryFn: () => UserService.getCustomers(page, limit, search),
    select: (data) => data.data,
  });
}

// Create user mutation (admin only)
export function useCreateUser() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (data: CreateUserData) => UserService.createUser(data),
    onSuccess: (response) => {
      // Invalidate and refetch users list
      queryClient.invalidateQueries({ queryKey: userKeys.lists() });
      queryClient.invalidateQueries({ queryKey: userKeys.stats() });
      
      // Add the new user to cache
      if (response.data) {
        queryClient.setQueryData(
          userKeys.detail(String(response.data.id)),
          response
        );
      }
    },
  });
}

// Update user mutation
export function useUpdateUser() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ id, data }: { id: string; data: UpdateUserData }) =>
      UserService.updateUser(id, data),
    onSuccess: (response, { id }) => {
      // Update the user in cache
      if (response.data) {
        queryClient.setQueryData(
          userKeys.detail(id),
          response
        );
      }
      
      // Invalidate lists to refetch with updated data
      queryClient.invalidateQueries({ queryKey: userKeys.lists() });
      queryClient.invalidateQueries({ queryKey: userKeys.engineers() });
      queryClient.invalidateQueries({ queryKey: userKeys.customers() });
    },
  });
}

// Delete user mutation (admin only)
export function useDeleteUser() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (id: string) => UserService.deleteUser(id),
    onSuccess: (_, id) => {
      // Remove from cache
      queryClient.removeQueries({ queryKey: userKeys.detail(id) });
      
      // Invalidate lists and stats
      queryClient.invalidateQueries({ queryKey: userKeys.lists() });
      queryClient.invalidateQueries({ queryKey: userKeys.stats() });
      queryClient.invalidateQueries({ queryKey: userKeys.engineers() });
      queryClient.invalidateQueries({ queryKey: userKeys.customers() });
    },
  });
}

// Toggle user status mutation (admin only)
export function useToggleUserStatus() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ id, isActive }: { id: string; isActive: boolean }) =>
      UserService.toggleUserStatus(id, isActive),
    onSuccess: (response, { id }) => {
      // Update the user in cache
      if (response.data) {
        queryClient.setQueryData(
          userKeys.detail(id),
          response
        );
      }
      
      // Invalidate lists and stats
      queryClient.invalidateQueries({ queryKey: userKeys.lists() });
      queryClient.invalidateQueries({ queryKey: userKeys.stats() });
    },
  });
}

// Change user role mutation (admin only)
export function useChangeUserRole() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ id, role }: { id: string; role: UserRole }) =>
      UserService.changeUserRole(id, role),
    onSuccess: (response, { id }) => {
      // Update the user in cache
      if (response.data) {
        queryClient.setQueryData(
          userKeys.detail(id),
          response
        );
      }
      
      // Invalidate lists and role-specific lists
      queryClient.invalidateQueries({ queryKey: userKeys.lists() });
      queryClient.invalidateQueries({ queryKey: userKeys.engineers() });
      queryClient.invalidateQueries({ queryKey: userKeys.customers() });
      queryClient.invalidateQueries({ queryKey: userKeys.stats() });
    },
  });
}

// Upload avatar mutation
export function useUploadAvatar() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ id, file }: { id: string; file: File }) =>
      UserService.uploadAvatar(id, file),
    onSuccess: (_, { id }) => {
      // Invalidate user detail to refetch with new avatar
      queryClient.invalidateQueries({ queryKey: userKeys.detail(id) });
    },
  });
}

// Delete avatar mutation
export function useDeleteAvatar() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (id: string) => UserService.deleteAvatar(id),
    onSuccess: (_, id) => {
      // Invalidate user detail to refetch without avatar
      queryClient.invalidateQueries({ queryKey: userKeys.detail(id) });
    },
  });
}

// Reset user password mutation (admin only)
export function useResetUserPassword() {
  return useMutation({
    mutationFn: (id: string) => UserService.resetUserPassword(id),
  });
}

// Send password reset email mutation
export function useSendPasswordResetEmail() {
  return useMutation({
    mutationFn: (email: string) => UserService.sendPasswordResetEmail(email),
  });
}

// Verify email mutation
export function useVerifyEmail() {
  return useMutation({
    mutationFn: (token: string) => UserService.verifyEmail(token),
  });
}

// Resend verification email mutation
export function useResendVerificationEmail() {
  return useMutation({
    mutationFn: () => UserService.resendVerificationEmail(),
  });
}
