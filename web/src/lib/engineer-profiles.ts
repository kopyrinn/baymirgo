import { API_CONFIG, AUTH_CONFIG } from '@/constants';
import { User } from '@/types';
import { normalizeUserResponse } from '@/lib/user-utils';

export async function fetchEngineerProfilesMap(
  engineerIds: Array<string | number | null | undefined>
): Promise<Record<string, User>> {
  const uniqueEngineerIds = Array.from(
    new Set(engineerIds.map(id => String(id ?? '').trim()).filter(Boolean))
  ).sort();

  if (!uniqueEngineerIds.length) {
    return {};
  }

  const token = typeof window !== 'undefined' ? localStorage.getItem(AUTH_CONFIG.tokenKey) : null;

  const responses = await Promise.all(
    uniqueEngineerIds.map(async id => {
      try {
        const response = await fetch(`${API_CONFIG.baseURL}/engineers/${id}/profile`, {
          headers: token
            ? {
                Authorization: `Bearer ${token}`,
              }
            : undefined,
        });

        if (!response.ok) {
          throw new Error(`Failed to load engineer profile ${id}`);
        }

        const payload = await response.json();
        return [id, normalizeUserResponse(payload?.engineer ?? payload)] as const;
      } catch {
        return [id, null] as const;
      }
    })
  );

  return responses.reduce<Record<string, User>>((acc, [id, profile]) => {
    if (profile) {
      acc[id] = profile;
    }

    return acc;
  }, {});
}
