'use client';

import { useEffect } from 'react';
import { AuthService } from '@/services/auth';
import { applyAppSettingsToDocument, readStoredAppSettings } from '@/lib/app-settings';

export default function AppSettingsHydrator() {
  useEffect(() => {
    const user = AuthService.getUser();
    const settings = readStoredAppSettings(user?.role, 'ru');
    applyAppSettingsToDocument(settings);
  }, []);

  return null;
}
