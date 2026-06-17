import axios, { AxiosInstance, AxiosRequestConfig, AxiosResponse } from 'axios';
import { API_CONFIG, AUTH_CONFIG } from '@/constants';
import { ApiResponse } from '@/types';
import { AuthService } from '@/services/auth';

type ApiEnvelope = Record<string, unknown> & {
  success?: boolean;
  data?: unknown;
  message?: string;
  error?: string;
};

class ApiClient {
  private client: AxiosInstance;

  constructor() {
    this.client = axios.create({
      baseURL: API_CONFIG.baseURL,
      timeout: API_CONFIG.timeout,
      headers: {
        'Content-Type': 'application/json',
      },
    });

    this.setupInterceptors();
  }

  private getResponseErrorMessage(error: unknown): string | null {
    const maybeError = error as {
      message?: unknown;
      response?: { data?: unknown };
    };
    const data = maybeError?.response?.data;

    if (data && typeof data === 'object') {
      const payload = data as { message?: unknown; error?: unknown; details?: unknown };
      const message = payload.message ?? payload.error ?? payload.details;
      if (typeof message === 'string' && message.trim()) return message;
    }

    if (typeof maybeError?.message === 'string' && maybeError.message.trim()) {
      return maybeError.message;
    }

    return null;
  }

  private normalizeErrorResponse(error: unknown): unknown {
    const message = this.getResponseErrorMessage(error);

    if (!message || !error || typeof error !== 'object') {
      return error;
    }

    const maybeError = error as {
      message?: string;
      response?: { data?: unknown };
    };
    maybeError.message = message;

    if (maybeError.response) {
      const currentData = maybeError.response.data;
      maybeError.response.data =
        currentData && typeof currentData === 'object'
          ? { ...(currentData as Record<string, unknown>), message }
          : { message };
    }

    return maybeError;
  }

  private setupInterceptors() {
    // Request interceptor to add auth token
    this.client.interceptors.request.use(
      config => {
        const token = this.getToken();
        if (token) {
          config.headers.Authorization = `Bearer ${token}`;
        }
        return config;
      },
      error => {
        return Promise.reject(error);
      }
    );

    // Response interceptor to handle token refresh
    this.client.interceptors.response.use(
      response => response,
      async error => {
        const originalRequest = error.config;

        if (error.response?.status === 401 && !originalRequest._retry) {
          originalRequest._retry = true;

          try {
            const refreshToken = this.getRefreshToken();
            if (refreshToken) {
              const response = await this.refreshToken(refreshToken);
              const rawTokens = response.data?.tokens ?? response.data;
              const accessToken = rawTokens?.access_token ?? rawTokens?.accessToken;

              if (!accessToken) {
                throw new Error('Token refresh response did not include an access token');
              }

              this.setToken(accessToken);
              originalRequest.headers.Authorization = `Bearer ${accessToken}`;

              return this.client(originalRequest);
            }
          } catch (refreshError) {
            this.clearTokens();
            window.location.href = '/auth/login';
            return Promise.reject(this.normalizeErrorResponse(refreshError));
          }
        }

        return Promise.reject(this.normalizeErrorResponse(error));
      }
    );
  }

  private getToken(): string | null {
    return AuthService.getToken();
  }

  private getRefreshToken(): string | null {
    // We'll need to add this method to AuthService
    return typeof window !== 'undefined' ? localStorage.getItem(AUTH_CONFIG.refreshTokenKey) : null;
  }

  private setToken(token: string): void {
    if (typeof window === 'undefined') return;
    localStorage.setItem(AUTH_CONFIG.tokenKey, token);
    // Also set cookie for middleware
    this.setCookie(AUTH_CONFIG.tokenKey, token, 7);
  }

  private clearTokens(): void {
    if (typeof window === 'undefined') return;
    localStorage.removeItem(AUTH_CONFIG.tokenKey);
    localStorage.removeItem(AUTH_CONFIG.refreshTokenKey);
    localStorage.removeItem(AUTH_CONFIG.userKey);
    // Also clear cookies
    this.deleteCookie(AUTH_CONFIG.tokenKey);
    this.deleteCookie(AUTH_CONFIG.refreshTokenKey);
  }

  private setCookie(name: string, value: string, days: number): void {
    if (typeof window === 'undefined') return;

    const expires = new Date();
    expires.setTime(expires.getTime() + days * 24 * 60 * 60 * 1000);
    const secureAttribute = location.protocol === 'https:' ? ';Secure' : '';

    document.cookie = `${name}=${encodeURIComponent(value)};expires=${expires.toUTCString()};path=/;SameSite=Lax${secureAttribute}`;
  }

  private deleteCookie(name: string): void {
    if (typeof window === 'undefined') return;

    document.cookie = `${name}=;expires=Thu, 01 Jan 1970 00:00:00 UTC;path=/;`;
  }

  private async refreshToken(refreshToken: string): Promise<AxiosResponse> {
    return this.client.post('/auth/refresh', { refresh_token: refreshToken });
  }

  private normalizeResponse<T>(responseData: unknown): ApiResponse<T> {
    const payload = responseData as ApiEnvelope | null;

    // Backend returns collection payloads as {requests|machines|users, total, page, page_size}.
    if (
      payload &&
      typeof payload === 'object' &&
      ('requests' in payload || 'machines' in payload || 'users' in payload || 'offers' in payload)
    ) {
      const items = payload.requests ?? payload.machines ?? payload.users ?? payload.offers ?? [];
      const normalizedData = {
        items,
        data: items,
        total: Number(payload.total ?? payload.count ?? 0),
        page: Number(payload.page ?? 1),
        pageSize: Number(payload.page_size ?? payload.limit ?? 20),
        totalPages: Number(payload.total_pages ?? 0),
        pagination: {
          page: Number(payload.page ?? 1),
          limit: Number(payload.page_size ?? payload.limit ?? 20),
          total: Number(payload.total ?? payload.count ?? 0),
          totalPages: Number(payload.total_pages ?? 0),
        },
      };

      return {
        success: payload.success ?? true,
        data: normalizedData as T,
        message: payload.message || payload.error || 'Success',
      };
    }

    if (payload && typeof payload === 'object' && 'success' in payload) {
      if ('data' in payload) {
        return payload as ApiResponse<T>;
      }

      const { success, message, error, ...topLevelData } = payload;

      return {
        success: Boolean(success),
        data: topLevelData as T,
        message: message || error || 'Success',
      };
    }

    return {
      success: true,
      data: responseData as T,
      message: payload?.message || 'Success',
    };
  }

  // Generic request methods
  async get<T = unknown>(url: string, config?: AxiosRequestConfig): Promise<ApiResponse<T>> {
    const response = await this.client.get(url, config);
    return this.normalizeResponse<T>(response.data);
  }

  async post<T = unknown>(
    url: string,
    data?: unknown,
    config?: AxiosRequestConfig
  ): Promise<ApiResponse<T>> {
    const response = await this.client.post(url, data, config);
    return this.normalizeResponse<T>(response.data);
  }

  async put<T = unknown>(
    url: string,
    data?: unknown,
    config?: AxiosRequestConfig
  ): Promise<ApiResponse<T>> {
    const response = await this.client.put(url, data, config);
    return this.normalizeResponse<T>(response.data);
  }

  async patch<T = unknown>(
    url: string,
    data?: unknown,
    config?: AxiosRequestConfig
  ): Promise<ApiResponse<T>> {
    const response = await this.client.patch(url, data, config);
    return this.normalizeResponse<T>(response.data);
  }

  async delete<T = unknown>(url: string, config?: AxiosRequestConfig): Promise<ApiResponse<T>> {
    const response = await this.client.delete(url, config);
    return this.normalizeResponse<T>(response.data);
  }

  // File upload method
  async upload<T = unknown>(
    url: string,
    formData: FormData,
    config?: AxiosRequestConfig
  ): Promise<ApiResponse<T>> {
    const response = await this.client.post(url, formData, {
      ...config,
      headers: {
        ...config?.headers,
        'Content-Type': 'multipart/form-data',
      },
    });
    return this.normalizeResponse<T>(response.data);
  }
}

// Create and export singleton instance
export const apiClient = new ApiClient();
export default apiClient;
