import { Metadata } from 'next';
import { Suspense } from 'react';
import RegisterForm from '@/components/forms/RegisterForm';
import { ScaleTransition } from '@/components/ui';

export const metadata: Metadata = {
  title: 'Регистрация',
  description: 'Создайте аккаунт Baimir',
};

export default function RegisterPage() {
  return (
    <ScaleTransition>
      <div className="flex flex-col items-center justify-center min-h-screen p-4 bg-background-dark">
        <Suspense fallback={null}>
          <RegisterForm />
        </Suspense>
      </div>
    </ScaleTransition>
  );
}
