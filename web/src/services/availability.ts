import { apiClient } from '@/lib/api';
import { ApiResponse, CreateEngineerAvailabilityData, EngineerAvailabilitySlot, Machine } from '@/types';

type RawEngineerAvailabilitySlot = Partial<EngineerAvailabilitySlot> & {
  id?: string | number;
  engineer_id?: string | number;
  engineerId?: string | number;
  start_date?: string;
  end_date?: string;
  service_types?: string[];
  machine_ids?: Array<string | number>;
  machineIds?: Array<string | number>;
  machines?: Machine[];
  created_at?: string;
  updated_at?: string;
};

interface AvailabilityListPayload {
  slots?: RawEngineerAvailabilitySlot[];
}

interface AvailabilityCreatePayload {
  slot?: RawEngineerAvailabilitySlot;
}

function getAvailabilityErrorMessage(error: unknown, fallback: string): string {
  if (
    error &&
    typeof error === 'object' &&
    'response' in error &&
    error.response &&
    typeof error.response === 'object' &&
    'data' in error.response &&
    error.response.data &&
    typeof error.response.data === 'object' &&
    'message' in error.response.data &&
    typeof error.response.data.message === 'string'
  ) {
    return error.response.data.message;
  }

  return fallback;
}

function normalizeEngineerAvailabilitySlot(
  rawSlot: RawEngineerAvailabilitySlot | null | undefined
): EngineerAvailabilitySlot | null {
  if (!rawSlot || typeof rawSlot !== 'object') {
    return null;
  }

  return {
    id: String(rawSlot.id ?? ''),
    engineerId: String(rawSlot.engineerId ?? rawSlot.engineer_id ?? ''),
    startDate: rawSlot.startDate ?? rawSlot.start_date ?? '',
    endDate: rawSlot.endDate ?? rawSlot.end_date ?? '',
    serviceTypes: Array.isArray(rawSlot.serviceTypes)
      ? rawSlot.serviceTypes
      : Array.isArray(rawSlot.service_types)
        ? rawSlot.service_types
        : [],
    machineIds: Array.isArray(rawSlot.machineIds)
      ? rawSlot.machineIds.map(String)
      : Array.isArray(rawSlot.machine_ids)
        ? rawSlot.machine_ids.map(String)
        : [],
    machines: Array.isArray(rawSlot.machines) ? rawSlot.machines : [],
    note: rawSlot.note ?? '',
    createdAt: rawSlot.createdAt ?? rawSlot.created_at ?? '',
    updatedAt: rawSlot.updatedAt ?? rawSlot.updated_at ?? '',
  };
}

function normalizeEngineerAvailabilitySlots(payload: unknown): EngineerAvailabilitySlot[] {
  if (!Array.isArray(payload)) {
    return [];
  }

  return payload
    .map(slot => normalizeEngineerAvailabilitySlot(slot as RawEngineerAvailabilitySlot))
    .filter((slot): slot is EngineerAvailabilitySlot => Boolean(slot));
}

export class EngineerAvailabilityService {
  static async getMyAvailability(): Promise<ApiResponse<EngineerAvailabilitySlot[]>> {
    try {
      const response = await apiClient.get<AvailabilityListPayload>('/engineers/me/availability');

      return {
        success: true,
        data: normalizeEngineerAvailabilitySlots(response.data?.slots ?? []),
        message: response.message || 'Success',
      };
    } catch (error: unknown) {
      throw new Error(
        getAvailabilityErrorMessage(error, 'Не удалось загрузить свободные даты')
      );
    }
  }

  static async getEngineerAvailability(
    engineerId: string
  ): Promise<ApiResponse<EngineerAvailabilitySlot[]>> {
    try {
      const response = await apiClient.get<AvailabilityListPayload>(
        `/engineers/${engineerId}/availability`
      );

      return {
        success: true,
        data: normalizeEngineerAvailabilitySlots(response.data?.slots ?? []),
        message: response.message || 'Success',
      };
    } catch (error: unknown) {
      throw new Error(
        getAvailabilityErrorMessage(error, 'Не удалось загрузить свободные даты инженера')
      );
    }
  }

  static async createMyAvailability(
    data: CreateEngineerAvailabilityData
  ): Promise<ApiResponse<EngineerAvailabilitySlot>> {
    try {
      const response = await apiClient.post<AvailabilityCreatePayload>(
        '/engineers/me/availability',
        {
          start_date: data.startDate,
          end_date: data.endDate,
          service_types: data.serviceTypes,
          machine_ids: data.machineIds.map(Number),
          note: data.note ?? '',
        }
      );

      const normalizedSlot = normalizeEngineerAvailabilitySlot(response.data?.slot);
      if (!normalizedSlot) {
        throw new Error('Не удалось обработать созданный слот');
      }

      return {
        success: true,
        data: normalizedSlot,
        message: response.message || 'Свободные даты сохранены',
      };
    } catch (error: unknown) {
      throw new Error(
        getAvailabilityErrorMessage(error, 'Не удалось сохранить свободные даты')
      );
    }
  }

  static async updateMyAvailability(
    slotId: string,
    data: CreateEngineerAvailabilityData
  ): Promise<ApiResponse<EngineerAvailabilitySlot>> {
    try {
      const response = await apiClient.put<AvailabilityCreatePayload>(
        `/engineers/me/availability/${slotId}`,
        {
          start_date: data.startDate,
          end_date: data.endDate,
          service_types: data.serviceTypes,
          machine_ids: data.machineIds.map(Number),
          note: data.note ?? '',
        }
      );

      const normalizedSlot = normalizeEngineerAvailabilitySlot(response.data?.slot);
      if (!normalizedSlot) {
        throw new Error('Не удалось обработать обновлённый слот');
      }

      return {
        success: true,
        data: normalizedSlot,
        message: response.message || 'Свободные даты обновлены',
      };
    } catch (error: unknown) {
      throw new Error(
        getAvailabilityErrorMessage(error, 'Не удалось обновить свободный слот')
      );
    }
  }

  static async deleteMyAvailability(slotId: string): Promise<ApiResponse<void>> {
    try {
      return await apiClient.delete<void>(`/engineers/me/availability/${slotId}`);
    } catch (error: unknown) {
      throw new Error(getAvailabilityErrorMessage(error, 'Не удалось удалить слот'));
    }
  }
}
