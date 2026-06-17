'use client';

import React, { useState } from 'react';
import { useSearchParams } from 'next/navigation';
import Link from 'next/link';
import { useAuth } from '@/contexts/AuthContext';
import { useLanguage } from '@/contexts/LanguageContext';
import { LoginCredentials } from '@/types';
import { isValidEmail } from '@/lib/utils';
import { AuthService } from '@/services/auth';
import { getStoredStartPage } from '@/lib/app-settings';

export default function LoginForm() {
  const searchParams = useSearchParams();
  const { login, isLoading } = useAuth();
  const { t } = useLanguage();

  const [formData, setFormData] = useState<LoginCredentials>({
    email: '',
    password: '',
  });

  const [errors, setErrors] = useState<Partial<LoginCredentials>>({});
  const [submitError, setSubmitError] = useState('');

  const handleChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const { name, value } = e.target;
    setFormData(prev => ({ ...prev, [name]: value }));
    if (errors[name as keyof LoginCredentials]) {
      setErrors(prev => ({ ...prev, [name]: '' }));
    }
    if (submitError) setSubmitError('');
  };

  const validateForm = (): boolean => {
    const newErrors: Partial<LoginCredentials> = {};

    if (!formData.email) {
      newErrors.email = t.validation.emailRequired;
    } else if (!isValidEmail(formData.email)) {
      newErrors.email = t.validation.emailInvalid;
    }

    if (!formData.password) {
      newErrors.password = t.validation.passwordRequired;
    } else if (formData.password.length < 6) {
      newErrors.password = t.validation.passwordMinLength;
    }

    setErrors(newErrors);
    return Object.keys(newErrors).length === 0;
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!validateForm()) return;

    try {
      await login(formData);
      await new Promise(resolve => setTimeout(resolve, 100));
      const currentUser = AuthService.getUser();
      const redirectTo =
        searchParams.get('redirect') || getStoredStartPage(currentUser?.role, 'ru');
      window.location.href = redirectTo;
    } catch (error: unknown) {
      setSubmitError(
        error instanceof Error ? error.message : 'Не удалось выполнить вход. Попробуйте ещё раз.'
      );
    }
  };

  return (
    <div className="w-full max-w-md">
      <header className="mb-8 flex flex-col items-center">
        <div className="mb-2 flex items-center gap-3">
          <img src="/baimir-logo.png" alt="Baimir" className="h-14 w-14 object-contain" />
          <h1 className="text-3xl font-bold text-white">Baimir</h1>
        </div>
        <h2 className="text-2xl font-bold text-white/80">{t.auth.welcomeBack}</h2>
      </header>

      <main className="bg-surface-dark w-full space-y-6 rounded-xl border border-white/10 p-8 shadow-lg">
        {submitError && (
          <div className="bg-error/10 border-error/20 text-error rounded-lg border px-4 py-3 text-sm">
            {submitError}
          </div>
        )}

        <form className="space-y-6" onSubmit={handleSubmit}>
          <div>
            <input
              className="focus:border-primary focus:ring-primary w-full rounded-lg border border-white/10 bg-white/5 px-4 py-3 text-base text-white placeholder-white/40 transition-colors outline-none focus:ring-1"
              id="email"
              name="email"
              placeholder={t.auth.email}
              type="email"
              value={formData.email}
              onChange={handleChange}
              required
              autoComplete="email"
            />
            {errors.email && <p className="text-error mt-1 text-sm">{errors.email}</p>}
          </div>

          <div>
            <input
              className="focus:border-primary focus:ring-primary w-full rounded-lg border border-white/10 bg-white/5 px-4 py-3 text-base text-white placeholder-white/40 transition-colors outline-none focus:ring-1"
              id="password"
              name="password"
              placeholder={t.auth.password}
              type="password"
              value={formData.password}
              onChange={handleChange}
              required
              autoComplete="current-password"
            />
            {errors.password && <p className="text-error mt-1 text-sm">{errors.password}</p>}
          </div>

          <button
            className="bg-primary hover:bg-primary-dark focus:ring-primary focus:ring-offset-surface-dark w-full rounded-lg px-4 py-3 font-bold tracking-wider text-white uppercase shadow-md transition-colors duration-200 focus:ring-2 focus:ring-offset-2 focus:outline-none disabled:cursor-not-allowed disabled:opacity-50"
            type="submit"
            disabled={isLoading}
          >
            {isLoading ? t.auth.loggingIn : t.auth.login}
          </button>
        </form>
      </main>

      <footer className="mt-6 text-center">
        <p className="text-sm text-white/50">
          {t.auth.noAccount}{' '}
          <Link className="text-primary font-medium hover:underline" href="/auth/register">
            {t.auth.register}
          </Link>
        </p>
      </footer>
    </div>
  );
}
