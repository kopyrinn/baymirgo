'use client';

import Link from 'next/link';
import { useParams } from 'next/navigation';
import { Layout } from '@/components/layout';
import { Badge, Card, CardContent } from '@/components/ui';
import EngineerPublicSummary from '@/components/offers/EngineerPublicSummary';
import { useEngineerPublicProfile } from '@/hooks/useUsers';
import { User } from '@/types';

function getEngineerId(param?: string | string[]) {
  return Array.isArray(param) ? param[0] : param;
}

function getEngineerName(engineer?: User | null) {
  if (!engineer) return 'Профиль инженера';

  return `${engineer.firstName ?? ''} ${engineer.lastName ?? ''}`.trim() || `Инженер #${engineer.id}`;
}

function getInitials(name: string) {
  return name
    .split(' ')
    .filter(Boolean)
    .map(part => part[0])
    .join('')
    .slice(0, 2)
    .toUpperCase();
}

export default function EngineerProfilePage() {
  const params = useParams<{ id?: string | string[] }>();
  const engineerId = getEngineerId(params.id);
  const { data: engineer, isLoading, error } = useEngineerPublicProfile(engineerId);
  const engineerName = getEngineerName(engineer);

  const breadcrumbs = [
    {
      label: 'Главная',
      href: '/dashboard',
      icon: <span className="material-symbols-outlined text-sm">home</span>,
    },
    {
      label: 'Инженеры',
      href: '/engineers',
    },
    {
      label: engineerName,
    },
  ];

  return (
    <Layout title="Профиль инженера" breadcrumbs={breadcrumbs} showSearch={false}>
      {isLoading ? (
        <Card>
          <CardContent className="flex min-h-[260px] flex-col items-center justify-center gap-3 text-center">
            <div className="border-primary h-8 w-8 animate-spin rounded-full border-4 border-t-transparent" />
            <p className="text-text-muted-light dark:text-text-muted-dark text-sm">
              Загружаем профиль инженера...
            </p>
          </CardContent>
        </Card>
      ) : error || !engineer ? (
        <Card>
          <CardContent className="flex min-h-[260px] flex-col items-center justify-center gap-3 text-center">
            <span className="material-symbols-outlined text-error text-4xl">error</span>
            <div>
              <h2 className="text-text-light dark:text-text-dark text-xl font-semibold">
                Не удалось открыть профиль
              </h2>
              <p className="text-text-muted-light dark:text-text-muted-dark mt-2 text-sm">
                Инженер не найден или профиль пока недоступен.
              </p>
            </div>
            <Link
              href="/engineers"
              className="bg-primary hover:bg-primary-dark inline-flex items-center gap-2 rounded-lg px-4 py-2 text-sm font-semibold text-white transition-colors"
            >
              <span className="material-symbols-outlined text-sm">arrow_back</span>
              К инженерам
            </Link>
          </CardContent>
        </Card>
      ) : (
        <div className="space-y-6">
          <section className="flex flex-col gap-4 md:flex-row md:items-end md:justify-between">
            <div className="flex min-w-0 items-center gap-4">
              <div className="bg-primary/15 text-primary flex h-16 w-16 flex-none items-center justify-center rounded-full text-xl font-bold">
                {getInitials(engineerName)}
              </div>
              <div className="min-w-0">
                <div className="flex flex-wrap items-center gap-2">
                  <h1 className="text-text-light dark:text-text-dark truncate text-3xl font-bold">
                    {engineerName}
                  </h1>
                  <Badge variant="success">
                    {Number(engineer.experienceYears ?? 0) > 0
                      ? `${engineer.experienceYears} лет опыта`
                      : 'Инженер'}
                  </Badge>
                </div>
                <p className="text-text-muted-light dark:text-text-muted-dark mt-1 text-base">
                  {engineer.company || 'Частный специалист'}
                </p>
              </div>
            </div>

            <Link
              href="/engineers"
              className="border-border-light dark:border-border-dark text-text-light hover:bg-background-light dark:text-text-dark dark:hover:bg-background-dark inline-flex items-center gap-2 rounded-lg border px-4 py-2 text-sm font-semibold transition-colors"
            >
              <span className="material-symbols-outlined text-sm">arrow_back</span>
              К списку инженеров
            </Link>
          </section>

          <EngineerPublicSummary
            engineer={engineer}
            showProfileLink={false}
            className="bg-surface-light dark:bg-surface-dark"
          />
        </div>
      )}
    </Layout>
  );
}
