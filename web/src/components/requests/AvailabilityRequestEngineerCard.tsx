'use client';

import Link from 'next/link';
import { RepairRequest, User } from '@/types';
import { cn } from '@/lib/utils';

interface AvailabilityRequestEngineerCardProps {
  request: RepairRequest;
  engineer?: User | null;
  className?: string;
}

const statusStyles: Record<string, string> = {
  pending: 'border-yellow-400/20 bg-yellow-400/10 text-yellow-300',
  active: 'border-green-400/20 bg-green-400/10 text-green-300',
  in_progress: 'border-green-400/20 bg-green-400/10 text-green-300',
  completed: 'border-white/15 bg-white/10 text-white/70',
  cancelled: 'border-red-400/20 bg-red-400/10 text-red-300',
  rejected: 'border-red-400/20 bg-red-400/10 text-red-300',
};

const statusLabels: Record<string, string> = {
  pending: 'Ожидает ответа',
  active: 'Инженер принял',
  in_progress: 'В работе',
  completed: 'Завершена',
  cancelled: 'Отменена',
  rejected: 'Отклонена',
};

function formatBudget(value?: number) {
  if (typeof value !== 'number') {
    return 'Не указана';
  }

  return `₸${value.toLocaleString('ru-RU')}`;
}

function formatDate(value?: string, withTime = false) {
  if (!value) {
    return 'Не указана';
  }

  return new Date(value).toLocaleDateString('ru-RU', {
    year: 'numeric',
    month: 'long',
    day: 'numeric',
    ...(withTime
      ? {
          hour: '2-digit',
          minute: '2-digit',
        }
      : {}),
  });
}

function getEngineerName(engineer?: User | null, engineerId?: string) {
  const fullName = `${engineer?.firstName ?? ''} ${engineer?.lastName ?? ''}`.trim();
  return fullName || (engineerId ? `Инженер #${engineerId}` : 'Инженер');
}

export default function AvailabilityRequestEngineerCard({
  request,
  engineer,
  className,
}: AvailabilityRequestEngineerCardProps) {
  const engineerId = request.target_engineer_id ? String(request.target_engineer_id) : '';
  const engineerName = getEngineerName(engineer, engineerId);
  const profileHref = engineerId ? `/engineers/${engineerId}` : '';
  const company = engineer?.company?.trim();

  return (
    <div className={cn('rounded-lg border border-white/10 bg-white/[0.02] p-4', className)}>
      <div className="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
        <div className="min-w-0">
          <p className="text-text-muted-dark mb-1 text-xs font-semibold tracking-wider uppercase">
            Назначенный инженер
          </p>
          {profileHref ? (
            <Link
              href={profileHref}
              className="text-text-dark hover:text-primary inline-flex items-center gap-1.5 text-base font-semibold transition-colors"
            >
              {engineerName}
              <span className="material-symbols-outlined text-sm">open_in_new</span>
            </Link>
          ) : (
            <h4 className="text-text-dark text-base font-semibold">{engineerName}</h4>
          )}
          <p className="text-primary mt-1 text-sm">
            {company || 'Профиль инженера пока не загружен'}
          </p>
        </div>

        <span
          className={cn(
            'w-fit rounded-full border px-3 py-1 text-xs font-semibold',
            statusStyles[request.status] ?? 'border-white/15 bg-white/10 text-white/70'
          )}
        >
          {statusLabels[request.status] ?? request.status}
        </span>
      </div>

      <div className="mt-4 rounded-lg border border-white/10 bg-black/20 p-3">
        <p className="text-text-muted-dark mb-1 text-xs font-semibold tracking-wider uppercase">
          Ответ инженера
        </p>
        <p className="text-text-dark text-sm leading-6 whitespace-pre-line">
          {request.engineer_response_message ||
            (request.status === 'pending'
              ? 'Инженер еще не ответил на заявку по выбранному окну.'
              : 'Комментарий инженера не указан.')}
        </p>
      </div>

      <div className="mt-4 grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
        <div>
          <p className="text-text-muted-dark mb-1 text-xs tracking-wider uppercase">Цена</p>
          <p className="text-text-dark font-semibold">
            {formatBudget(request.engineer_proposed_price)}
          </p>
        </div>
        <div>
          <p className="text-text-muted-dark mb-1 text-xs tracking-wider uppercase">
            Длительность
          </p>
          <p className="text-text-dark font-semibold">
            {request.engineer_estimated_duration_hours
              ? `${request.engineer_estimated_duration_hours}ч`
              : 'Не указана'}
          </p>
        </div>
        <div>
          <p className="text-text-muted-dark mb-1 text-xs tracking-wider uppercase">Начало</p>
          <p className="text-text-dark font-semibold">
            {formatDate(request.engineer_proposed_start_date)}
          </p>
        </div>
        <div>
          <p className="text-text-muted-dark mb-1 text-xs tracking-wider uppercase">Ответил</p>
          <p className="text-text-dark font-semibold">
            {formatDate(request.engineer_response_at, true)}
          </p>
        </div>
      </div>
    </div>
  );
}
