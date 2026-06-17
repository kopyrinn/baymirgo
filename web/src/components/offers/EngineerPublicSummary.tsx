import { useState } from 'react';
import { EngineerAvailabilitySlot, Machine, User } from '@/types';
import { cn } from '@/lib/utils';
import Link from 'next/link';
import { useAuth } from '@/contexts/AuthContext';
import EngineerPortfolioGallery from '@/components/profile/EngineerPortfolioGallery';
import CreateRequestModal from '@/components/requests/CreateRequestModal';
import Button from '@/components/ui/Button';
import {
  formatEngineerAvailabilityRange,
  getEngineerAvailabilityServiceLabel,
} from '@/lib/engineer-availability';
import { parseEngineerEquipment } from '@/lib/engineer-equipment';
import { usePublicEngineerAvailability } from '@/hooks/useEngineerAvailability';
import { useEngineerPortfolioFiles } from '@/hooks/useEngineerPortfolioFiles';

interface EngineerPublicSummaryProps {
  engineer?: User | null;
  isLoading?: boolean;
  className?: string;
  showProfileLink?: boolean;
}

function renderValue(value?: string, fallback = 'Не указано') {
  const normalized = value?.trim();
  return normalized ? normalized : fallback;
}

function formatSlotMachine(machine: Machine) {
  return `${machine.manufacturer} ${machine.model} (${machine.year})`;
}

export default function EngineerPublicSummary({
  engineer,
  isLoading = false,
  className,
  showProfileLink = true,
}: EngineerPublicSummaryProps) {
  const { user } = useAuth();
  const { data: portfolioPhotos = [], isLoading: isPortfolioLoading } = useEngineerPortfolioFiles(
    engineer?.id
  );
  const { data: publicAvailability = [], isLoading: isAvailabilityLoading } =
    usePublicEngineerAvailability(engineer?.id);
  const [selectedSlot, setSelectedSlot] = useState<EngineerAvailabilitySlot | null>(null);
  const [createdRequestIdsBySlot, setCreatedRequestIdsBySlot] = useState<Record<string, number>>(
    {}
  );

  if (isLoading && !engineer) {
    return (
      <div
        className={cn(
          'rounded-xl border border-gray-200 bg-gray-50 p-4 dark:border-white/10 dark:bg-white/[0.03]',
          className
        )}
      >
        <p className="text-text-muted-light dark:text-text-muted-dark text-sm">
          Загружаем профиль инженера...
        </p>
      </div>
    );
  }

  if (!engineer) {
    return (
      <div
        className={cn(
          'rounded-xl border border-gray-200 bg-gray-50 p-4 dark:border-white/10 dark:bg-white/[0.03]',
          className
        )}
      >
        <p className="text-text-muted-light dark:text-text-muted-dark text-sm">
          Публичный профиль инженера пока недоступен.
        </p>
      </div>
    );
  }

  const fullName =
    `${engineer.firstName ?? ''} ${engineer.lastName ?? ''}`.trim() || `Инженер #${engineer.id}`;
  const company = renderValue(engineer.company, 'Частный специалист');
  const experienceLabel =
    Number(engineer.experienceYears ?? 0) > 0
      ? `${engineer.experienceYears} лет опыта`
      : 'Опыт не указан';
  const profileHref = `/engineers/${engineer.id}`;
  const knownMachineItems = parseEngineerEquipment(engineer.knownMachines);

  return (
    <div
      className={cn(
        'rounded-xl border border-gray-200 bg-gray-50 p-4 dark:border-white/10 dark:bg-white/[0.03]',
        className
      )}
    >
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div>
          <p className="text-text-muted-light dark:text-text-muted-dark text-[11px] font-semibold tracking-[0.18em] uppercase">
            Инженер
          </p>
          {showProfileLink ? (
            <Link
              href={profileHref}
              className="text-text-light hover:text-primary dark:text-text-dark mt-1 inline-flex items-center gap-1.5 text-base font-semibold transition-colors"
            >
              {fullName}
              <span className="material-symbols-outlined text-sm">open_in_new</span>
            </Link>
          ) : (
            <h4 className="text-text-light dark:text-text-dark mt-1 text-base font-semibold">
              {fullName}
            </h4>
          )}
          <p className="text-primary mt-1 text-sm">{company}</p>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          <span className="bg-primary/10 text-primary rounded-full px-3 py-1 text-xs font-semibold">
            {experienceLabel}
          </span>
          {showProfileLink && (
            <Link
              href={profileHref}
              className="border-primary/40 text-primary hover:bg-primary hover:text-white inline-flex items-center gap-1.5 rounded-lg border px-3 py-1.5 text-xs font-semibold transition-colors"
            >
              <span className="material-symbols-outlined text-sm">person</span>
              Профиль
            </Link>
          )}
        </div>
      </div>

      <div className="mt-4 grid grid-cols-1 gap-3 md:grid-cols-2">
        <div>
          <p className="text-text-muted-light dark:text-text-muted-dark text-[11px] font-semibold tracking-[0.18em] uppercase">
            Основная техника
          </p>
          <p className="text-text-light dark:text-text-dark mt-1 text-sm leading-6 whitespace-pre-line">
            {renderValue(engineer.primaryEquipment)}
          </p>
        </div>
        <div>
          <p className="text-text-muted-light dark:text-text-muted-dark text-[11px] font-semibold tracking-[0.18em] uppercase">
            Специализация
          </p>
          <p className="text-text-light dark:text-text-dark mt-1 text-sm leading-6 whitespace-pre-line">
            {renderValue(engineer.specialization)}
          </p>
        </div>
        <div>
          <p className="text-text-muted-light dark:text-text-muted-dark text-[11px] font-semibold tracking-[0.18em] uppercase">
            Какие работы выполняет
          </p>
          <p className="text-text-light dark:text-text-dark mt-1 text-sm leading-6 whitespace-pre-line">
            {renderValue(engineer.workTypes)}
          </p>
        </div>
        <div>
          <p className="text-text-muted-light dark:text-text-muted-dark text-[11px] font-semibold tracking-[0.18em] uppercase">
            Оборудование, с которым работал
          </p>
          {knownMachineItems.length > 0 ? (
            <div className="mt-2 flex flex-wrap gap-2">
              {knownMachineItems.map(machine => (
                <span
                  key={machine}
                  className="border-primary/30 bg-primary/10 text-primary rounded-full border px-2.5 py-1 text-xs font-semibold"
                >
                  {machine}
                </span>
              ))}
            </div>
          ) : (
            <p className="text-text-light dark:text-text-dark mt-1 text-sm leading-6">
              Не указано
            </p>
          )}
        </div>
      </div>

      <div className="mt-4 border-t border-gray-200 pt-4 dark:border-white/10">
        <p className="text-text-muted-light dark:text-text-muted-dark text-[11px] font-semibold tracking-[0.18em] uppercase">
          Фото машин из портфолио
        </p>
        <EngineerPortfolioGallery
          photos={portfolioPhotos}
          isLoading={isPortfolioLoading}
          emptyMessage="Инженер пока не добавил фотографии машин из своего опыта."
          className="mt-3"
        />
      </div>

      <div className="mt-4 border-t border-gray-200 pt-4 dark:border-white/10">
        <p className="text-text-muted-light dark:text-text-muted-dark text-[11px] font-semibold tracking-[0.18em] uppercase">
          Ближайшие свободные даты
        </p>

        {isAvailabilityLoading ? (
          <p className="text-text-muted-light dark:text-text-muted-dark mt-3 text-sm">
            Загружаем свободные даты инженера...
          </p>
        ) : publicAvailability.length === 0 ? (
          <p className="text-text-muted-light dark:text-text-muted-dark mt-3 text-sm">
            Инженер пока не опубликовал свободные даты.
          </p>
        ) : (
          <div className="mt-3 space-y-3">
            {publicAvailability.slice(0, 3).map(slot => (
              <div
                key={slot.id}
                className="rounded-xl border border-gray-200 bg-white/70 p-3 dark:border-white/10 dark:bg-white/[0.04]"
              >
                <div className="flex flex-wrap items-center gap-2">
                  <span className="text-text-light dark:text-text-dark text-sm font-semibold">
                    {formatEngineerAvailabilityRange(slot.startDate, slot.endDate)}
                  </span>
                  {slot.serviceTypes.map(serviceType => (
                    <span
                      key={`${slot.id}-${serviceType}`}
                      className="bg-primary/10 text-primary rounded-full px-2.5 py-1 text-[11px] font-semibold"
                    >
                      {getEngineerAvailabilityServiceLabel(serviceType)}
                    </span>
                  ))}
                </div>
                {slot.machines.length > 0 && (
                  <div className="mt-2 flex flex-wrap gap-2">
                    {slot.machines.map(machine => (
                      <span
                        key={`${slot.id}-machine-${machine.id}`}
                        className="rounded-full border border-gray-200 bg-white/60 px-2.5 py-1 text-[11px] font-semibold text-text-light dark:border-white/10 dark:bg-white/[0.05] dark:text-text-dark"
                      >
                        {formatSlotMachine(machine)}
                      </span>
                    ))}
                  </div>
                )}
                {slot.note?.trim() && (
                  <p className="text-text-muted-light dark:text-text-muted-dark mt-2 text-sm leading-6">
                    {slot.note}
                  </p>
                )}
                {user?.role === 'customer' && engineer?.id && (
                  <div className="mt-3">
                    {createdRequestIdsBySlot[String(slot.id)] ? (
                      <Link href={`/requests/${createdRequestIdsBySlot[String(slot.id)]}`}>
                        <Button size="sm" variant="outline">
                          Открыть заявку
                        </Button>
                      </Link>
                    ) : (
                      <Button size="sm" onClick={() => setSelectedSlot(slot)}>
                        Отправить заявку на эти даты
                      </Button>
                    )}
                  </div>
                )}
                {false && user?.role === 'customer' && engineer?.id && (
                  <div className="mt-3">
                    <Link
                      href={`/requests/create?engineerId=${engineer?.id ?? ''}&availabilitySlotId=${slot.id}`}
                    >
                      <Button size="sm">Отправить заявку на эти даты</Button>
                    </Link>
                  </div>
                )}
              </div>
            ))}
          </div>
        )}
      </div>

      <CreateRequestModal
        isOpen={selectedSlot !== null}
        onClose={() => setSelectedSlot(null)}
        engineerId={engineer.id}
        availabilitySlot={selectedSlot}
        onSuccess={requestId => {
          if (!selectedSlot || !requestId) return;
          setCreatedRequestIdsBySlot(current => ({
            ...current,
            [String(selectedSlot.id)]: requestId,
          }));
        }}
      />
    </div>
  );
}
