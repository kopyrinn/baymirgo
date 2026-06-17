'use client';

import { Suspense, useState, useRef, useEffect } from 'react';
import { useRouter, useSearchParams } from 'next/navigation';
import Link from 'next/link';
import { useAuth } from '@/contexts/AuthContext';
import { useLanguage } from '@/contexts/LanguageContext';
import { AuthService } from '@/services/auth';

function OTPPageContent() {
  const [otp, setOtp] = useState(['', '', '', '', '', '']);
  const [isLoading, setIsLoading] = useState(false);
  const [error, setError] = useState('');
  const [resendCooldown, setResendCooldown] = useState(0);

  const router = useRouter();
  const searchParams = useSearchParams();
  const { refreshUser } = useAuth();
  const { t } = useLanguage();
  const email = searchParams.get('email');

  const inputRefs = useRef<(HTMLInputElement | null)[]>([]);

  useEffect(() => {
    inputRefs.current[0]?.focus();
  }, []);

  useEffect(() => {
    if (resendCooldown > 0) {
      const timer = setTimeout(() => setResendCooldown(resendCooldown - 1), 1000);
      return () => clearTimeout(timer);
    }
  }, [resendCooldown]);

  const handleInput = (index: number, value: string) => {
    if (!/^\d*$/.test(value)) return;
    const newOtp = [...otp];
    newOtp[index] = value;
    setOtp(newOtp);
    if (value && index < 5) inputRefs.current[index + 1]?.focus();
    if (error) setError('');
  };

  const handleKeyDown = (index: number, e: React.KeyboardEvent) => {
    if (e.key === 'Backspace' && !otp[index] && index > 0) {
      inputRefs.current[index - 1]?.focus();
    }
  };

  const handlePaste = (e: React.ClipboardEvent) => {
    e.preventDefault();
    const paste = e.clipboardData.getData('text').slice(0, 6);
    if (/^\d{6}$/.test(paste)) {
      setOtp(paste.split(''));
      setTimeout(() => inputRefs.current[5]?.focus(), 0);
    }
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    const otpCode = otp.join('');
    if (otpCode.length !== 6) { setError('Введите все 6 цифр'); return; }

    setIsLoading(true);
    try {
      if (!email) throw new Error('Email не указан');

      const pendingRegistration = localStorage.getItem('pendingRegistration');
      if (!pendingRegistration) throw new Error('Данные регистрации не найдены. Начните регистрацию заново.');

      const registrationData = JSON.parse(pendingRegistration);
      const response = await AuthService.register(registrationData);

      if (response.success) {
        localStorage.removeItem('pendingRegistration');
        await new Promise(resolve => setTimeout(resolve, 200));
        await refreshUser();
        router.push('/dashboard');
      } else {
        throw new Error('Ошибка регистрации');
      }
    } catch (error: any) {
      setError(error.message || 'Неверный код. Попробуйте снова.');
    } finally {
      setIsLoading(false);
    }
  };

  const handleResend = async () => {
    if (resendCooldown > 0 || !email) return;
    try {
      await new Promise(resolve => setTimeout(resolve, 500));
      setResendCooldown(60);
      setError('');
    } catch (error: any) {
      setError(error.message || 'Не удалось отправить код. Попробуйте снова.');
    }
  };

  return (
    <div className="flex flex-col min-h-screen bg-background-dark">
      {/* Header */}
      <header className="w-full px-6 py-5 flex items-center">
        <div className="flex items-center gap-3">
          <img src="/baimir-logo.png" alt="Baimir" className="h-12 w-12 object-contain" />
          <h1 className="text-xl font-bold text-white tracking-wide">Baimir</h1>
        </div>
      </header>

      {/* Main */}
      <main className="flex-grow flex items-center justify-center">
        <div className="w-full max-w-md mx-auto p-8">
          <div className="text-center mb-10">
            <h2 className="text-3xl font-bold text-white">Подтверждение email</h2>
            <p className="mt-3 text-white/50">
              Мы отправили код подтверждения на{' '}
              {email ? <span className="font-medium text-white/80">{email}</span> : 'ваш email'}.
            </p>
          </div>

          <form onSubmit={handleSubmit}>
            {error && (
              <div className="mb-6 bg-error/10 border border-error/20 text-error px-4 py-3 rounded-lg text-sm text-center">
                {error}
              </div>
            )}

            <div className="flex justify-center gap-3" onPaste={handlePaste}>
              {otp.map((digit, index) => (
                <input
                  key={index}
                  ref={(el) => { if (el) inputRefs.current[index] = el; }}
                  className="w-12 h-14 sm:w-14 sm:h-16 text-center text-2xl font-semibold bg-white/5 border-2 border-white/10 rounded-lg text-white focus:border-primary focus:ring-2 focus:ring-primary outline-none transition-colors"
                  maxLength={1}
                  type="text"
                  inputMode="numeric"
                  value={digit}
                  onChange={(e) => handleInput(index, e.target.value)}
                  onKeyDown={(e) => handleKeyDown(index, e)}
                  disabled={isLoading}
                />
              ))}
            </div>

            <div className="mt-8">
              <button
                className="w-full py-3 px-4 rounded-lg bg-primary text-white font-bold uppercase tracking-wider hover:bg-primary-dark transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
                type="submit"
                disabled={isLoading || otp.join('').length !== 6}
              >
                {isLoading ? 'Проверка...' : 'Подтвердить'}
              </button>
            </div>
          </form>

          <div className="mt-6 text-center">
            <p className="text-sm text-white/40">
              Не получили код?{' '}
              {resendCooldown > 0 ? (
                <span className="text-white/30">Отправить повторно через {resendCooldown}с</span>
              ) : (
                <button onClick={handleResend} className="font-medium text-primary hover:underline">
                  Отправить повторно
                </button>
              )}
            </p>
          </div>

          <div className="mt-4 text-center">
            <Link href="/auth/login" className="text-sm text-white/30 hover:text-primary transition-colors">
              ← Назад к входу
            </Link>
          </div>
        </div>
      </main>
    </div>
  );
}

export default function OTPPage() {
  return (
    <Suspense fallback={null}>
      <OTPPageContent />
    </Suspense>
  );
}
