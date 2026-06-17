'use client';

import React, { useState, useEffect } from 'react';
import { useRouter, useSearchParams } from 'next/navigation';
import Link from 'next/link';
import { useAuth } from '@/contexts/AuthContext';
import { useLanguage } from '@/contexts/LanguageContext';
import { RegisterData, UserRole } from '@/types';
import { isValidEmail } from '@/lib/utils';

export default function RegisterForm() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const { isLoading } = useAuth();
  const { t } = useLanguage();

  const roleFromUrl = searchParams.get('role') as UserRole || 'customer';

  const [formData, setFormData] = useState<RegisterData>({
    email: '',
    password: '',
    firstName: '',
    lastName: '',
    role: roleFromUrl,
    phone: '',
    company: '',
  });

  const [errors, setErrors] = useState<Partial<RegisterData>>({});
  const [submitError, setSubmitError] = useState('');
  const [captcha, setCaptcha] = useState({ question: '', correctAnswer: '', userAnswer: '', type: 'math' });
  const [captchaError, setCaptchaError] = useState('');
  const [passwordFocus, setPasswordFocus] = useState(false);

  const generateCaptcha = () => {
    const num1 = Math.floor(Math.random() * 10) + 1;
    const num2 = Math.floor(Math.random() * 10) + 1;
    const operations = [
      { symbol: '+', calc: (a: number, b: number) => a + b },
      { symbol: '-', calc: (a: number, b: number) => a - b },
      { symbol: '×', calc: (a: number, b: number) => a * b },
    ];

    const operation = operations[Math.floor(Math.random() * operations.length)];
    let firstNum = num1;
    let secondNum = num2;

    if (operation.symbol === '-' && num1 < num2) { firstNum = num2; secondNum = num1; }
    if (operation.symbol === '×') { firstNum = Math.floor(Math.random() * 5) + 1; secondNum = Math.floor(Math.random() * 5) + 1; }

    const result = operation.calc(firstNum, secondNum);
    setCaptcha({ question: `${firstNum} ${operation.symbol} ${secondNum} = ?`, correctAnswer: result.toString(), userAnswer: '', type: 'math' });
  };

  useEffect(() => { generateCaptcha(); }, []);
  useEffect(() => { setFormData(prev => ({ ...prev, role: roleFromUrl })); }, [roleFromUrl]);

  const getPasswordValidation = (password: string) => [
    { test: password.length >= 8, message: t.passwordReqs.minLength },
    { test: /[A-Z]/.test(password), message: t.passwordReqs.uppercase },
    { test: /[a-z]/.test(password), message: t.passwordReqs.lowercase },
    { test: /\d/.test(password), message: t.passwordReqs.number },
    { test: /[!@#$%^&*(),.?":{}|<>]/.test(password), message: t.passwordReqs.special },
  ];

  const handleChange = (e: React.ChangeEvent<HTMLInputElement | HTMLSelectElement>) => {
    const { name, value } = e.target;
    if (name === 'captchaAnswer') {
      setCaptcha(prev => ({ ...prev, userAnswer: value }));
      setCaptchaError('');
    } else {
      setFormData(prev => ({ ...prev, [name]: value }));
    }
    if (errors[name as keyof typeof errors]) setErrors(prev => ({ ...prev, [name]: '' }));
    if (submitError) setSubmitError('');
  };

  const validateForm = (): boolean => {
    const newErrors: Partial<RegisterData> = {};
    if (!formData.firstName) newErrors.firstName = t.validation.firstNameRequired;
    if (!formData.lastName) newErrors.lastName = t.validation.lastNameRequired;
    if (!formData.email) newErrors.email = t.validation.emailRequired;
    else if (!isValidEmail(formData.email)) newErrors.email = t.validation.emailInvalid;
    if (!formData.password) {
      newErrors.password = t.validation.passwordRequired;
    } else {
      const failed = getPasswordValidation(formData.password).filter(v => !v.test);
      if (failed.length > 0) newErrors.password = failed.map(v => v.message).join(', ');
    }
    if (!formData.phone) newErrors.phone = t.validation.phoneRequired;
    else if (!/^\+?[\d\s\-\(\)]+$/.test(formData.phone)) newErrors.phone = t.validation.phoneInvalid;

    if (!captcha.userAnswer) {
      setCaptchaError(t.validation.captchaRequired);
      setErrors(newErrors);
      return false;
    } else if (parseInt(captcha.userAnswer) !== parseInt(captcha.correctAnswer)) {
      setCaptchaError(t.validation.captchaWrong);
      generateCaptcha();
      setErrors(newErrors);
      return false;
    }

    setErrors(newErrors);
    setCaptchaError('');
    return Object.keys(newErrors).length === 0;
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!validateForm()) return;

    try {
      const apiData = {
        name: formData.firstName,
        surname: formData.lastName,
        email: formData.email,
        phone: formData.phone,
        password: formData.password,
        role: formData.role,
        ...(formData.company && { company_name: formData.company }),
      };
      localStorage.setItem('pendingRegistration', JSON.stringify(apiData));
      router.push(`/auth/otp?email=${encodeURIComponent(formData.email)}`);
    } catch (error: any) {
      setSubmitError(error.message || 'Ошибка регистрации. Попробуйте снова.');
    }
  };

  return (
    <div className="w-full max-w-md">
      {/* Header */}
      <header className="text-center mb-8">
        <div className="inline-flex items-center gap-3">
          <img src="/baimir-logo.png" alt="Baimir" className="h-14 w-14 object-contain" />
          <h1 className="text-3xl font-bold text-white tracking-tighter">Baimir</h1>
        </div>
      </header>

      {/* Form */}
      <main className="bg-surface-dark p-8 rounded-xl shadow-lg border border-white/10">
        <div className="text-center mb-8">
          <h2 className="text-2xl font-bold text-white">{t.auth.createAccount}</h2>
          <p className="text-white/40 mt-1">{t.auth.joinUs}</p>
        </div>

        {submitError && (
          <div className="bg-error/10 border border-error/20 text-error px-4 py-3 rounded-lg text-sm mb-6">
            {submitError}
          </div>
        )}

        <form className="space-y-5" onSubmit={handleSubmit}>
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <div>
              <input
                className="w-full px-4 py-3 bg-white/5 border border-white/10 focus:border-primary focus:ring-1 focus:ring-primary rounded-lg text-white placeholder-white/40 outline-none transition-colors"
                id="firstName"
                name="firstName"
                placeholder={t.auth.firstName}
                type="text"
                value={formData.firstName}
                onChange={handleChange}
                required
                autoComplete="given-name"
              />
              {errors.firstName && <p className="mt-1 text-sm text-error">{errors.firstName}</p>}
            </div>
            <div>
              <input
                className="w-full px-4 py-3 bg-white/5 border border-white/10 focus:border-primary focus:ring-1 focus:ring-primary rounded-lg text-white placeholder-white/40 outline-none transition-colors"
                id="lastName"
                name="lastName"
                placeholder={t.auth.lastName}
                type="text"
                value={formData.lastName}
                onChange={handleChange}
                required
                autoComplete="family-name"
              />
              {errors.lastName && <p className="mt-1 text-sm text-error">{errors.lastName}</p>}
            </div>
          </div>

          <div>
            <input
              className="w-full px-4 py-3 bg-white/5 border border-white/10 focus:border-primary focus:ring-1 focus:ring-primary rounded-lg text-white placeholder-white/40 outline-none transition-colors"
              id="email"
              name="email"
              placeholder={t.auth.email}
              type="email"
              value={formData.email}
              onChange={handleChange}
              required
              autoComplete="email"
            />
            {errors.email && <p className="mt-1 text-sm text-error">{errors.email}</p>}
          </div>

          <div>
            <input
              className="w-full px-4 py-3 bg-white/5 border border-white/10 focus:border-primary focus:ring-1 focus:ring-primary rounded-lg text-white placeholder-white/40 outline-none transition-colors"
              id="phone"
              name="phone"
              placeholder={t.auth.phone}
              type="tel"
              value={formData.phone}
              onChange={handleChange}
              autoComplete="tel"
              required
            />
            {errors.phone && <p className="mt-1 text-sm text-error">{errors.phone}</p>}
          </div>

          <div>
            <input
              className="w-full px-4 py-3 bg-white/5 border border-white/10 focus:border-primary focus:ring-1 focus:ring-primary rounded-lg text-white placeholder-white/40 outline-none transition-colors"
              id="password"
              name="password"
              placeholder={t.auth.password}
              type="password"
              value={formData.password}
              onChange={handleChange}
              onFocus={() => setPasswordFocus(true)}
              onBlur={() => setPasswordFocus(false)}
              required
              autoComplete="new-password"
            />
            {errors.password && <p className="mt-1 text-sm text-error">{errors.password}</p>}

            {(passwordFocus || formData.password) && (
              <div className="mt-2 p-3 bg-white/5 rounded-lg">
                <p className="text-xs font-medium text-white/60 mb-2">{t.passwordReqs.title}</p>
                <div className="space-y-1">
                  {getPasswordValidation(formData.password).map((v, i) => (
                    <div key={i} className="flex items-center gap-2 text-xs">
                      <span className={`w-3 h-3 rounded-full flex items-center justify-center ${v.test ? 'bg-primary' : 'bg-white/20'}`}>
                        {v.test && <span className="text-[8px] text-white">✓</span>}
                      </span>
                      <span className={v.test ? 'text-primary' : 'text-white/40'}>{v.message}</span>
                    </div>
                  ))}
                </div>
              </div>
            )}
          </div>

          {/* Captcha */}
          <div>
            <div className="relative">
              <div className="absolute left-4 top-1/2 -translate-y-1/2 pointer-events-none">
                <span className="text-sm">🤖</span>
              </div>
              <input
                className="w-full pl-12 pr-12 py-3 bg-white/5 border border-white/10 focus:border-primary focus:ring-1 focus:ring-primary rounded-lg text-white placeholder-white/40 outline-none transition-colors"
                name="captchaAnswer"
                placeholder={captcha.question}
                type="number"
                value={captcha.userAnswer}
                onChange={handleChange}
                required
                autoComplete="off"
              />
              <button
                type="button"
                onClick={generateCaptcha}
                className="absolute right-3 top-1/2 -translate-y-1/2 p-1 text-white/30 hover:text-primary transition-colors"
                title="Новый вопрос"
              >
                <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15" />
                </svg>
              </button>
            </div>
            {captchaError && <p className="mt-1 text-sm text-error">{captchaError}</p>}
          </div>

          <button
            className="w-full bg-primary text-white font-bold py-3 px-4 rounded-lg hover:bg-primary-dark transition-colors duration-200 shadow-md uppercase tracking-wider disabled:opacity-50 disabled:cursor-not-allowed"
            type="submit"
            disabled={isLoading}
          >
            {isLoading ? t.auth.creating : t.auth.register}
          </button>
        </form>

        <p className="text-center mt-6 text-sm">
          <Link className="font-medium text-primary hover:underline" href="/auth/login">
            {t.auth.alreadyHaveAccount}
          </Link>
        </p>
      </main>
    </div>
  );
}
