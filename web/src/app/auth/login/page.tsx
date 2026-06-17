import { Metadata } from 'next';
import { Suspense } from 'react';
import LoginForm from '@/components/forms/LoginForm';
import { ScaleTransition } from '@/components/ui';

export const metadata: Metadata = {
  title: 'Вход',
  description: 'Войдите в свой аккаунт Baimir',
};

export default function LoginPage() {
  return (
    <ScaleTransition>
      <div className="flex flex-col items-center justify-center min-h-screen p-4 bg-background-dark">
        <Suspense fallback={null}>
          <LoginForm />
        </Suspense>
      </div>
    </ScaleTransition>
  );
}
