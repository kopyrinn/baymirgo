import { User } from '@/types';

type RawUser = Partial<User> & {
  id?: string | number;
  name?: string;
  surname?: string;
  created_at?: string;
  updated_at?: string;
  company_name?: string;
  is_active?: boolean;
  experience_years?: number;
  primary_equipment?: string;
  work_types?: string;
  known_machines?: string;
  avatar_url?: string;
  user?: RawUser;
};

export function normalizeUser(rawUser: RawUser | null | undefined): User {
  const source = rawUser?.user ?? rawUser ?? {};

  return {
    id: String(source.id ?? ''),
    email: source.email ?? '',
    firstName: source.firstName ?? source.name ?? '',
    lastName: source.lastName ?? source.surname ?? '',
    role: (source.role as User['role']) ?? 'customer',
    avatar: source.avatar ?? source.avatar_url,
    phone: source.phone ?? '',
    company: source.company ?? source.company_name ?? '',
    isActive: source.isActive ?? source.is_active ?? true,
    experienceYears: Number(source.experienceYears ?? source.experience_years ?? 0) || 0,
    specialization: source.specialization ?? '',
    primaryEquipment: source.primaryEquipment ?? source.primary_equipment ?? '',
    workTypes: source.workTypes ?? source.work_types ?? '',
    knownMachines: source.knownMachines ?? source.known_machines ?? '',
    createdAt: source.createdAt ?? source.created_at ?? '',
    updatedAt: source.updatedAt ?? source.updated_at ?? source.createdAt ?? source.created_at ?? '',
  };
}

export function normalizeUserResponse(payload: unknown): User | null {
  if (!payload || typeof payload !== 'object') {
    return null;
  }

  return normalizeUser(payload as RawUser);
}

export function toUserUpdatePayload(data: Partial<User>): Record<string, unknown> {
  const payload: Record<string, unknown> = {};

  if ('firstName' in data) payload.name = data.firstName ?? '';
  if ('lastName' in data) payload.surname = data.lastName ?? '';
  if ('email' in data) payload.email = data.email ?? '';
  if ('phone' in data) payload.phone = data.phone ?? '';
  if ('company' in data) payload.company_name = data.company ?? '';
  if ('experienceYears' in data) payload.experience_years = Number(data.experienceYears ?? 0) || 0;
  if ('specialization' in data) payload.specialization = data.specialization ?? '';
  if ('primaryEquipment' in data) payload.primary_equipment = data.primaryEquipment ?? '';
  if ('workTypes' in data) payload.work_types = data.workTypes ?? '';
  if ('knownMachines' in data) payload.known_machines = data.knownMachines ?? '';

  return payload;
}
