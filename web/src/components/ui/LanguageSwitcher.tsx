'use client';

import { useLanguage, Language } from '@/contexts/LanguageContext';

export default function LanguageSwitcher() {
  const { language, setLanguage } = useLanguage();

  const options: { value: Language; label: string }[] = [
    { value: 'ru', label: 'РУ' },
    { value: 'kz', label: 'ҚЗ' },
  ];

  return (
    <div className="flex items-center gap-1 bg-white/10 rounded p-0.5">
      {options.map((opt) => (
        <button
          key={opt.value}
          onClick={() => setLanguage(opt.value)}
          className={`px-2.5 py-1 rounded text-xs font-bold tracking-wider transition-colors ${
            language === opt.value
              ? 'bg-primary text-white'
              : 'text-white/70 hover:text-white'
          }`}
        >
          {opt.label}
        </button>
      ))}
    </div>
  );
}
