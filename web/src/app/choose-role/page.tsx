'use client';

import { useRouter } from 'next/navigation';
import Link from 'next/link';
import { SlideTransition } from '@/components/ui';
import { useLanguage } from '@/contexts/LanguageContext';
import LanguageSwitcher from '@/components/ui/LanguageSwitcher';

export default function ChooseRolePage() {
  const router = useRouter();
  const { t } = useLanguage();

  const handleRoleSelect = (role: 'engineer' | 'customer') => {
    localStorage.setItem('selectedRole', role);
    router.push(`/auth/register?role=${role}`);
  };

  return (
    <SlideTransition>
      <div className="flex flex-col min-h-screen bg-background-dark">
        {/* Header */}
        <header className="absolute top-0 left-0 w-full p-6 sm:p-8 flex items-center justify-between">
          <div className="flex items-center gap-3">
            <img src="/baimir-logo.png" alt="Baimir" className="h-12 w-12 object-contain" />
            <h1 className="text-xl font-bold text-white">Baimir</h1>
          </div>
          <LanguageSwitcher />
        </header>

        {/* Main Content */}
        <main className="flex-grow flex items-center justify-center">
          <div className="w-full max-w-lg mx-auto p-4 text-center">
            <h2 className="text-3xl sm:text-4xl font-bold text-white mb-8 sm:mb-12">
              {t.chooseRole.title}
            </h2>

            <div className="grid grid-cols-1 sm:grid-cols-2 gap-4 sm:gap-6">
              {/* Engineer */}
              <button
                onClick={() => handleRoleSelect('engineer')}
                className="group flex flex-col items-center justify-start p-6 sm:p-8 bg-surface-dark border border-white/10 rounded-lg hover:border-primary/50 hover:bg-primary/5 transition-all duration-300 text-center h-full"
              >
                <div className="flex items-center justify-center w-16 h-16 bg-primary/10 rounded-full mb-4 transition-colors duration-300 group-hover:bg-primary/20">
                  <span className="material-symbols-outlined text-primary text-4xl">
                    terminal
                  </span>
                </div>
                <span className="text-lg font-semibold text-white mb-2">
                  {t.chooseRole.engineer}
                </span>
                <p className="text-sm text-white/50">
                  {t.chooseRole.engineerDesc}
                </p>
              </button>

              {/* Customer */}
              <button
                onClick={() => handleRoleSelect('customer')}
                className="group flex flex-col items-center justify-start p-6 sm:p-8 bg-surface-dark border border-white/10 rounded-lg hover:border-primary/50 hover:bg-primary/5 transition-all duration-300 text-center h-full"
              >
                <div className="flex items-center justify-center w-16 h-16 bg-primary/10 rounded-full mb-4 transition-colors duration-300 group-hover:bg-primary/20">
                  <span className="material-symbols-outlined text-primary text-4xl">
                    business_center
                  </span>
                </div>
                <span className="text-lg font-semibold text-white mb-2">
                  {t.chooseRole.customer}
                </span>
                <p className="text-sm text-white/50">
                  {t.chooseRole.customerDesc}
                </p>
              </button>
            </div>

            <div className="mt-8">
              <p className="text-sm text-white/40">
                {t.chooseRole.alreadyHaveAccount}{' '}
                <Link href="/auth/login" className="font-medium text-primary hover:underline">
                  {t.chooseRole.loginHere}
                </Link>
              </p>
            </div>
          </div>
        </main>
      </div>
    </SlideTransition>
  );
}
