'use client';

import { useEffect, useState } from 'react';
import { User } from '@/types';
import { API_CONFIG, AUTH_CONFIG } from '@/constants';
import { normalizeUserResponse } from '@/lib/user-utils';

export function useEngineerProfiles(engineerIds: Array<string | number | null | undefined>) {
  const idsKey = Array.from(new Set(engineerIds.map(id => String(id ?? '').trim()).filter(Boolean)))
    .sort()
    .join(',');

  const [profiles, setProfiles] = useState<Record<string, User>>({});
  const [isLoading, setIsLoading] = useState(false);

  useEffect(() => {
    let isCancelled = false;
    const uniqueEngineerIds = idsKey ? idsKey.split(',') : [];

    if (!uniqueEngineerIds.length) {
      setProfiles({});
      setIsLoading(false);
      return () => {
        isCancelled = true;
      };
    }

    const loadProfiles = async () => {
      setIsLoading(true);

      const results = await Promise.all(
        uniqueEngineerIds.map(async id => {
          try {
            const token =
              typeof window !== 'undefined' ? localStorage.getItem(AUTH_CONFIG.tokenKey) : null;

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
            const normalizedProfile = normalizeUserResponse(payload?.engineer ?? payload);

            return [id, normalizedProfile] as const;
          } catch {
            return [id, null] as const;
          }
        })
      );

      if (isCancelled) {
        return;
      }

      const nextProfiles: Record<string, User> = {};
      for (const [id, profile] of results) {
        if (profile) {
          nextProfiles[id] = profile;
        }
      }

      setProfiles(nextProfiles);
      setIsLoading(false);
    };

    loadProfiles();

    return () => {
      isCancelled = true;
    };
  }, [idsKey]);

  return {
    profiles,
    isLoading,
  };
}
