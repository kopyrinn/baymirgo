import { apiClient } from '@/lib/api';
import { AUTH_CONFIG } from '@/constants';
import { normalizeUser, normalizeUserResponse, toUserUpdatePayload } from '@/lib/user-utils';
import {
  User,
  AuthTokens,
  ApiAuthTokens,
  LoginCredentials,
  RegisterData,
  ApiResponse,
} from '@/types';

export class AuthService {
  // Login user
  static async login(
    credentials: LoginCredentials
  ): Promise<ApiResponse<{ user: User; tokens: AuthTokens }>> {
    try {
      const response = await apiClient.post<{ user: User; tokens: ApiAuthTokens }>(
        '/auth/login',
        credentials
      );
      const rawUser = (response.data as any)?.user ?? (response as any).user;
      const rawTokens = (response.data as any)?.tokens ?? (response as any).tokens;

      if (!rawUser || !rawTokens) {
        throw new Error(response.message || 'Login failed');
      }

      const normalizedUser = normalizeUser(rawUser);
      const normalizedTokens = {
        accessToken: rawTokens.access_token || rawTokens.accessToken,
        refreshToken: rawTokens.refresh_token || rawTokens.refreshToken,
      };

      this.setAuthData(normalizedUser, normalizedTokens);

      return {
        success: true,
        data: {
          user: normalizedUser,
          tokens: normalizedTokens,
        },
        message: response.message || 'Login successful',
      };
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Login failed');
    }
  }

  // Register user and save tokens
  static async register(
    data: any
  ): Promise<ApiResponse<{ user: User; tokens: AuthTokens; message: string }>> {
    try {
      const response = await apiClient.post<{ user: User; tokens: AuthTokens; message: string }>(
        '/auth/register',
        data
      );
      const rawUser = (response.data as any)?.user ?? (response as any).user;
      const rawTokens = (response.data as any)?.tokens ?? (response as any).tokens;

      if (!rawUser || !rawTokens) {
        throw new Error(response.message || 'Registration failed');
      }

      const normalizedUser = normalizeUser(rawUser);
      const normalizedTokens = {
        accessToken: rawTokens.access_token || rawTokens.accessToken,
        refreshToken: rawTokens.refresh_token || rawTokens.refreshToken,
      };

      this.setAuthData(normalizedUser, normalizedTokens);

      return {
        success: true,
        data: {
          user: normalizedUser,
          tokens: normalizedTokens,
          message: response.message || 'User registered successfully',
        },
        message: response.message || 'User registered successfully',
      };
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Registration failed');
    }
  }

  // Verify OTP
  static async verifyOtp(
    email: string,
    otp: string
  ): Promise<ApiResponse<{ user: User; tokens: AuthTokens }>> {
    try {
      const response = await apiClient.post<{ user: User; tokens: AuthTokens }>(
        '/auth/verify-otp',
        {
          email,
          otp,
        }
      );

      if (response.success && response.data) {
        const { user, tokens } = response.data;
        this.setAuthData(user, tokens);
      }

      return response;
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'OTP verification failed');
    }
  }

  // Resend OTP
  static async resendOtp(email: string): Promise<ApiResponse<{ message: string }>> {
    try {
      const response = await apiClient.post<{ message: string }>('/auth/resend-otp', { email });
      return response;
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Failed to resend OTP');
    }
  }

  // Logout user
  static async logout(): Promise<void> {
    try {
      const refreshToken = this.getRefreshToken();
      if (refreshToken) {
        await apiClient.post('/auth/logout', { refresh_token: refreshToken });
      }
    } catch (error) {
      console.error('Logout error:', error);
    } finally {
      this.clearAuthData();
    }
  }

  // Refresh access token
  static async refreshToken(): Promise<ApiResponse<AuthTokens>> {
    try {
      const refreshToken = this.getRefreshToken();
      if (!refreshToken) {
        throw new Error('No refresh token available');
      }

      const response = await apiClient.post<{ tokens: ApiAuthTokens | AuthTokens }>(
        '/auth/refresh',
        { refresh_token: refreshToken }
      );
      const rawTokens = response.data?.tokens ?? (response as any).tokens;

      if (!rawTokens) {
        throw new Error(response.message || 'Token refresh failed');
      }

      const normalizedTokens = {
        accessToken: (rawTokens as ApiAuthTokens).access_token || (rawTokens as AuthTokens).accessToken,
        refreshToken:
          (rawTokens as ApiAuthTokens).refresh_token || (rawTokens as AuthTokens).refreshToken,
      };

      if (!normalizedTokens.accessToken || !normalizedTokens.refreshToken) {
        throw new Error(response.message || 'Token refresh failed');
      }

      this.setTokens(normalizedTokens);

      return {
        success: true,
        data: normalizedTokens,
        message: response.message || 'Token refreshed successfully',
      };
    } catch (error: any) {
      this.clearAuthData();
      throw new Error(error.response?.data?.message || 'Token refresh failed');
    }
  }

  // Get current user profile
  static async getCurrentUser(): Promise<ApiResponse<User>> {
    try {
      const response = await apiClient.get('/users/me');
      const normalizedUser = normalizeUserResponse((response.data as any)?.user ?? response.data);

      if (!normalizedUser) {
        throw new Error('Failed to normalize user profile');
      }

      this.setStoredUser(normalizedUser);

      return {
        success: true,
        data: normalizedUser,
        message: response.message || 'Success',
      };
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Failed to get user profile');
    }
  }

  // Update user profile
  static async updateProfile(data: Partial<User>): Promise<ApiResponse<User>> {
    try {
      const response = await apiClient.put('/users/me', toUserUpdatePayload(data));
      const normalizedUser = normalizeUserResponse((response as any).user ?? response);

      if (!normalizedUser) {
        throw new Error('Failed to normalize updated profile');
      }

      this.setStoredUser(normalizedUser);

      return {
        success: true,
        data: normalizedUser,
        message: (response as any).message || 'Profile updated successfully',
      };
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Failed to update profile');
    }
  }

  // Change password
  static async changePassword(
    currentPassword: string,
    newPassword: string
  ): Promise<ApiResponse<void>> {
    try {
      return await apiClient.post<void>('/users/me/change-password', {
        current_password: currentPassword,
        new_password: newPassword,
      });
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Failed to change password');
    }
  }

  // Forgot password
  static async forgotPassword(email: string): Promise<ApiResponse<void>> {
    try {
      return await apiClient.post<void>('/auth/forgot-password', { email });
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Failed to send reset email');
    }
  }

  // Reset password
  static async resetPassword(token: string, newPassword: string): Promise<ApiResponse<void>> {
    try {
      return await apiClient.post<void>('/auth/reset-password', {
        token,
        newPassword,
      });
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Failed to reset password');
    }
  }

  // Verify email
  static async verifyEmail(token: string): Promise<ApiResponse<void>> {
    try {
      return await apiClient.post<void>('/auth/verify-email', { token });
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Email verification failed');
    }
  }

  // Resend verification email
  static async resendVerificationEmail(): Promise<ApiResponse<void>> {
    try {
      return await apiClient.post<void>('/auth/resend-verification');
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Failed to resend verification email');
    }
  }

  // Local storage and cookie helpers
  private static setAuthData(user: User, tokens: AuthTokens): void {
    if (typeof window === 'undefined') return;

    localStorage.setItem(AUTH_CONFIG.tokenKey, tokens.accessToken);
    localStorage.setItem(AUTH_CONFIG.refreshTokenKey, tokens.refreshToken);
    localStorage.setItem(AUTH_CONFIG.userKey, JSON.stringify(user));

    // Also set cookies for middleware
    console.log(
      'Setting cookies:',
      AUTH_CONFIG.tokenKey,
      tokens.accessToken.substring(0, 20) + '...'
    );
    this.setCookie(AUTH_CONFIG.tokenKey, tokens.accessToken, 7); // 7 days
    this.setCookie(AUTH_CONFIG.refreshTokenKey, tokens.refreshToken, 30); // 30 days
  }

  private static setStoredUser(user: User): void {
    if (typeof window === 'undefined') return;
    localStorage.setItem(AUTH_CONFIG.userKey, JSON.stringify(user));
  }

  private static setTokens(tokens: AuthTokens): void {
    if (typeof window === 'undefined') return;

    localStorage.setItem(AUTH_CONFIG.tokenKey, tokens.accessToken);
    localStorage.setItem(AUTH_CONFIG.refreshTokenKey, tokens.refreshToken);

    // Also update cookies
    this.setCookie(AUTH_CONFIG.tokenKey, tokens.accessToken, 7); // 7 days
    this.setCookie(AUTH_CONFIG.refreshTokenKey, tokens.refreshToken, 30); // 30 days
  }

  private static clearAuthData(): void {
    if (typeof window === 'undefined') return;

    localStorage.removeItem(AUTH_CONFIG.tokenKey);
    localStorage.removeItem(AUTH_CONFIG.refreshTokenKey);
    localStorage.removeItem(AUTH_CONFIG.userKey);

    // Also clear cookies
    this.deleteCookie(AUTH_CONFIG.tokenKey);
    this.deleteCookie(AUTH_CONFIG.refreshTokenKey);
  }

  static getToken(): string | null {
    if (typeof window === 'undefined') return null;
    return localStorage.getItem(AUTH_CONFIG.tokenKey);
  }

  private static getRefreshToken(): string | null {
    if (typeof window === 'undefined') return null;
    return localStorage.getItem(AUTH_CONFIG.refreshTokenKey);
  }

  static getUser(): User | null {
    if (typeof window === 'undefined') return null;

    const userStr = localStorage.getItem(AUTH_CONFIG.userKey);
    if (!userStr) return null;

    try {
      return normalizeUser(JSON.parse(userStr));
    } catch {
      return null;
    }
  }

  static isAuthenticated(): boolean {
    return !!this.getToken();
  }

  static hasRole(role: string): boolean {
    const user = this.getUser();
    return user?.role === role;
  }

  static hasAnyRole(roles: string[]): boolean {
    const user = this.getUser();
    return user ? roles.includes(user.role) : false;
  }

  // Cookie helpers
  private static setCookie(name: string, value: string, days: number): void {
    if (typeof window === 'undefined') return;

    const expires = new Date();
    expires.setTime(expires.getTime() + days * 24 * 60 * 60 * 1000);
    const secureAttribute = location.protocol === 'https:' ? ';Secure' : '';

    document.cookie = `${name}=${encodeURIComponent(value)};expires=${expires.toUTCString()};path=/;SameSite=Lax${secureAttribute}`;
  }

  private static deleteCookie(name: string): void {
    if (typeof window === 'undefined') return;

    document.cookie = `${name}=;expires=Thu, 01 Jan 1970 00:00:00 UTC;path=/;`;
  }
}
