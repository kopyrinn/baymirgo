'use client';

import Link from 'next/link';
import { useLanguage } from '@/contexts/LanguageContext';
import LanguageSwitcher from '@/components/ui/LanguageSwitcher';

export default function WelcomePage() {
  const { t } = useLanguage();

  return (
    <div className="relative min-h-screen flex flex-col" style={{ background: '#0d0d0d' }}>
      {/* Header */}
      <header className="relative z-10 w-full px-6 py-4 sm:px-10 border-b border-white/10">
        <nav className="flex items-center justify-between">
          {/* Logo */}
          <div className="flex items-center gap-3">
            <img src="/baimir-logo.png" alt="Baimir" className="h-12 w-12 object-contain" />
            <span className="text-xl font-bold text-white tracking-wide">Baimir</span>
          </div>

          {/* Nav links */}
          <div className="hidden md:flex items-center gap-8">
            {[
              t.welcome.catalog,
              t.welcome.production,
              t.welcome.warehouse,
              t.welcome.service,
              t.welcome.blog,
            ].map((label) => (
              <span
                key={label}
                className="text-sm font-semibold text-white/80 hover:text-primary transition-colors cursor-pointer tracking-wider uppercase"
              >
                {label}
              </span>
            ))}
          </div>

          {/* Right controls */}
          <div className="flex items-center gap-3">
            <LanguageSwitcher />
            <Link
              href="/auth/login"
              className="px-4 py-2 rounded text-sm font-semibold text-white/80 hover:text-white transition-colors"
            >
              {t.welcome.login}
            </Link>
            <Link
              href="/choose-role"
              className="px-4 py-2 rounded bg-primary text-sm font-bold text-white hover:bg-primary-dark transition-colors"
            >
              {t.welcome.join}
            </Link>
          </div>
        </nav>
      </header>

      {/* Hero Section */}
      <main className="relative z-10 flex flex-1 items-end pb-16 px-6 sm:px-10 min-h-[calc(100vh-72px)]"
        style={{
          backgroundImage: 'linear-gradient(to right, rgba(0,0,0,0.85) 40%, rgba(0,0,0,0.3) 100%), url(/hero-machine.jpg)',
          backgroundSize: 'cover',
          backgroundPosition: 'center',
        }}
      >
        {/* Fallback dark overlay for when no image */}
        <div className="absolute inset-0 bg-gradient-to-br from-black/60 via-black/20 to-transparent pointer-events-none" />

        <div className="relative max-w-3xl">
          <h1 className="text-5xl md:text-7xl font-black text-white leading-tight mb-4 uppercase tracking-tight">
            {t.welcome.title}
          </h1>

          {/* Category tags */}
          <div className="flex flex-wrap gap-4 mb-8">
            {['Лазерные станки', 'Листогибочные станки', 'Станки для вентиляции'].map((tag) => (
              <span
                key={tag}
                className="text-xs font-bold text-white/70 tracking-widest uppercase"
              >
                {tag}
              </span>
            ))}
            <span className="text-xs font-bold text-white/30 tracking-widest">/</span>
          </div>

          <Link
            href="/choose-role"
            className="inline-block px-8 py-4 bg-primary text-base font-bold text-white uppercase tracking-widest hover:bg-primary-dark transition-colors"
          >
            {t.welcome.joinNow}
          </Link>
        </div>
      </main>
    </div>
  );
}
