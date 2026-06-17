'use client';

import { useEffect } from 'react';
import { useRouter } from 'next/navigation';
import { AuthService } from '@/services/auth';
import { getStoredStartPage } from '@/lib/app-settings';

export default function Home() {
  const router = useRouter();

  useEffect(() => {
    const user = AuthService.getUser();
    router.replace(getStoredStartPage(user?.role, 'ru'));
  }, [router]);

  return (
    <div className="bg-background-dark flex min-h-screen items-center justify-center">
      <div className="text-center">
        <div className="border-primary mx-auto h-8 w-8 animate-spin rounded-full border-4 border-t-transparent" />
        <p className="text-text-muted-dark mt-3 text-sm">Переходим в приложение...</p>
      </div>
    </div>
  );
}
