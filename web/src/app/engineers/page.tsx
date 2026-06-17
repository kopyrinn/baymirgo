'use client';

import { useMemo, useState } from 'react';
import Link from 'next/link';
import { useRouter } from 'next/navigation';
import { useAuth } from '@/contexts/AuthContext';
import { Layout } from '@/components/layout';
import { Badge, Button, Card, CardContent, CardHeader } from '@/components/ui';
import CreateRequestModal from '@/components/requests/CreateRequestModal';
import { useEngineers } from '@/hooks/useUsers';
import { usePublicEngineerAvailability } from '@/hooks/useEngineerAvailability';
import { useMyRequests } from '@/hooks/useRequests';
import { EngineerAvailabilitySlot, Machine, RepairRequest, User } from '@/types';
import {
  formatEngineerAvailabilityRange,
  getEngineerAvailabilityServiceLabel,
  isEngineerAvailabilityPast,
} from '@/lib/engineer-availability';
import { parseEngineerEquipment } from '@/lib/engineer-equipment';

function getEngineerName(engineer: User) {
  const fullName = `${engineer.firstName ?? ''} ${engineer.lastName ?? ''}`.trim();
  return fullName || `Инженер #${engineer.id}`;
}

function formatSlotMachine(machine: Machine) {
  return `${machine.manufacturer} ${machine.model} (${machine.year})`;
}

function getSlotRequestStatusLabel(status: string) {
  switch (status) {
    case 'pending':
      return 'Заявка отправлена';
    case 'active':
    case 'in_progress':
      return 'Инженер принял';
    case 'completed':
      return 'Завершена';
    case 'cancelled':
      return 'Отменена';
    case 'rejected':
      return 'Отклонена';
    default:
      return 'Заявка отправлена';
  }
}

function getSlotRequestStatusWeight(status: string) {
  switch (status) {
    case 'active':
    case 'in_progress':
      return 3;
    case 'pending':
      return 2;
    default:
      return 0;
  }
}

function getSlotRequestStatusClass(status: string) {
  switch (status) {
    case 'active':
    case 'in_progress':
      return 'border-emerald-400/30 bg-emerald-400/10 text-emerald-300';
    case 'pending':
      return 'border-amber-400/30 bg-amber-400/10 text-amber-300';
    case 'cancelled':
    case 'rejected':
      return 'border-red-400/30 bg-red-400/10 text-red-300';
    case 'completed':
      return 'border-blue-400/30 bg-blue-400/10 text-blue-300';
    default:
      return 'border-white/10 bg-white/5 text-text-muted-dark';
  }
}

function formatMoney(value?: number | null) {
  if (value === undefined || value === null || Number.isNaN(value)) return '';
  return `₸${value.toLocaleString('ru-RU')}`;
}

function formatRequestHistoryDate(request: RepairRequest) {
  const value = request.engineer_response_at ?? request.updated_at ?? request.created_at;
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return '';

  return date.toLocaleDateString('ru-RU', {
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  });
}

function EngineerCard({
  engineer,
  slotRequestsById,
  slotRequestHistoryById,
}: {
  engineer: User;
  slotRequestsById: Map<string, RepairRequest>;
  slotRequestHistoryById: Map<string, RepairRequest[]>;
}) {
  const router = useRouter();
  const { data: slots = [], isLoading } = usePublicEngineerAvailability(engineer.id);
  const [selectedSlot, setSelectedSlot] = useState<EngineerAvailabilitySlot | null>(null);
  const upcomingSlots = useMemo(
    () => slots.filter(slot => !isEngineerAvailabilityPast(slot)),
    [slots]
  );
  const knownMachineItems = parseEngineerEquipment(engineer.knownMachines);

  return (
    <Card>
      <CardContent className="p-5">
        <div className="flex flex-col gap-5 lg:flex-row lg:items-start lg:justify-between">
          <div className="min-w-0 flex-1">
            <div className="mb-3 flex flex-wrap items-center gap-3">
              <div className="flex h-11 w-11 items-center justify-center rounded-full bg-primary/15 text-sm font-bold text-primary">
                {getEngineerName(engineer)
                  .split(' ')
                  .map(part => part[0])
                  .join('')
                  .slice(0, 2)
                  .toUpperCase()}
              </div>
              <div className="min-w-0">
                <Link
                  href={`/engineers/${engineer.id}`}
                  className="truncate text-lg font-semibold text-text-light transition-colors hover:text-primary dark:text-text-dark"
                >
                  {getEngineerName(engineer)}
                </Link>
                <p className="text-sm text-text-muted-light dark:text-text-muted-dark">
                  {engineer.company || 'Частный инженер'}
                </p>
              </div>
            </div>

            <div className="grid gap-3 text-sm md:grid-cols-3">
              <div>
                <p className="text-text-muted-light dark:text-text-muted-dark">Опыт</p>
                <p className="font-medium text-text-light dark:text-text-dark">
                  {engineer.experienceYears ? `${engineer.experienceYears} лет` : 'Не указан'}
                </p>
              </div>
              <div>
                <p className="text-text-muted-light dark:text-text-muted-dark">Специализация</p>
                <p className="font-medium text-text-light dark:text-text-dark">
                  {engineer.specialization || 'Не указана'}
                </p>
              </div>
              <div>
                <p className="text-text-muted-light dark:text-text-muted-dark">Оборудование</p>
                {knownMachineItems.length > 0 ? (
                  <div className="mt-1 flex flex-wrap gap-1.5">
                    {knownMachineItems.slice(0, 3).map(machine => (
                      <span
                        key={machine}
                        className="rounded-full border border-primary/30 bg-primary/10 px-2 py-0.5 text-xs font-medium text-primary"
                      >
                        {machine}
                      </span>
                    ))}
                    {knownMachineItems.length > 3 && (
                      <span className="text-xs font-medium text-text-muted-light dark:text-text-muted-dark">
                        +{knownMachineItems.length - 3}
                      </span>
                    )}
                  </div>
                ) : (
                  <p className="font-medium text-text-light dark:text-text-dark">
                    {engineer.primaryEquipment || 'Не указано'}
                  </p>
                )}
              </div>
            </div>
          </div>

          <Badge variant={upcomingSlots.length > 0 ? 'success' : 'default'}>
            {upcomingSlots.length > 0
              ? `${upcomingSlots.length} открытых окон`
              : 'Нет открытых окон'}
          </Badge>
        </div>

        <div className="mt-5 border-t border-border-light pt-5 dark:border-border-dark">
          {isLoading ? (
            <p className="text-sm text-text-muted-light dark:text-text-muted-dark">
              Загружаем свободные окна...
            </p>
          ) : upcomingSlots.length === 0 ? (
            <p className="text-sm text-text-muted-light dark:text-text-muted-dark">
              Инженер пока не опубликовал свободные даты.
            </p>
          ) : (
            <div className="space-y-3">
              {upcomingSlots.map(slot => {
                const existingRequest = slotRequestsById.get(String(slot.id));
                const slotHistory = slotRequestHistoryById.get(String(slot.id)) ?? [];

                return (
                  <div
                    key={slot.id}
                    className="rounded-lg border border-border-light bg-background-light p-4 dark:border-border-dark dark:bg-background-dark"
                  >
                    <div className="flex flex-col gap-3 md:flex-row md:items-center md:justify-between">
                      <div>
                        <div className="flex flex-wrap items-center gap-2">
                          <p className="font-semibold text-text-light dark:text-text-dark">
                            {formatEngineerAvailabilityRange(slot.startDate, slot.endDate)}
                          </p>
                          {existingRequest && (
                            <Badge variant={existingRequest.status === 'active' ? 'success' : 'info'}>
                              {getSlotRequestStatusLabel(existingRequest.status)}
                            </Badge>
                          )}
                        </div>
                        <div className="mt-2 flex flex-wrap gap-2">
                          {slot.serviceTypes.map(serviceType => (
                            <Badge key={`${slot.id}-${serviceType}`} variant="outline">
                              {getEngineerAvailabilityServiceLabel(serviceType)}
                            </Badge>
                          ))}
                        </div>
                        {slot.machines.length > 0 && (
                          <div className="mt-2 flex flex-wrap gap-2">
                            {slot.machines.map(machine => (
                              <Badge key={`${slot.id}-machine-${machine.id}`} variant="default">
                                {formatSlotMachine(machine)}
                              </Badge>
                            ))}
                          </div>
                        )}
                        {slot.note && (
                          <p className="mt-2 text-sm text-text-muted-light dark:text-text-muted-dark">
                            {slot.note}
                          </p>
                        )}
                        {slotHistory.length > 0 && (
                          <div className="mt-3 rounded-lg border border-white/10 bg-white/[0.03] p-3">
                            <p className="text-[11px] font-semibold uppercase tracking-[0.16em] text-text-muted-light dark:text-text-muted-dark">
                              История по этому окну
                            </p>
                            <div className="mt-2 space-y-2">
                              {slotHistory.slice(0, 3).map(request => {
                                const responseMessage =
                                  request.engineer_response_message?.trim() || '';
                                const proposedPrice = formatMoney(request.engineer_proposed_price);

                                return (
                                  <div
                                    key={request.id}
                                    className="rounded-lg border border-white/10 bg-black/10 px-3 py-2 text-sm"
                                  >
                                    <div className="flex flex-wrap items-center gap-2">
                                      <span
                                        className={`rounded-full border px-2 py-0.5 text-xs font-semibold ${getSlotRequestStatusClass(
                                          request.status
                                        )}`}
                                      >
                                        {getSlotRequestStatusLabel(request.status)}
                                      </span>
                                      {formatRequestHistoryDate(request) && (
                                        <span className="text-xs text-text-muted-light dark:text-text-muted-dark">
                                          {formatRequestHistoryDate(request)}
                                        </span>
                                      )}
                                      {request.budget != null && (
                                        <span className="text-xs text-text-muted-light dark:text-text-muted-dark">
                                          Бюджет: {formatMoney(request.budget)}
                                        </span>
                                      )}
                                      {proposedPrice && (
                                        <span className="text-xs text-emerald-300">
                                          Инженер: {proposedPrice}
                                        </span>
                                      )}
                                    </div>
                                    {responseMessage ? (
                                      <p className="mt-2 text-text-light dark:text-text-dark">
                                        Комментарий инженера: {responseMessage}
                                      </p>
                                    ) : (
                                      (request.status === 'cancelled' ||
                                        request.status === 'rejected') && (
                                        <p className="mt-2 text-text-muted-light dark:text-text-muted-dark">
                                          Причина инженером не указана.
                                        </p>
                                      )
                                    )}
                                  </div>
                                );
                              })}
                            </div>
                          </div>
                        )}
                      </div>
                      {existingRequest ? (
                        <Button
                          size="sm"
                          variant="outline"
                          onClick={() => router.push(`/requests/${existingRequest.id}`)}
                          leftIcon={
                            <span className="material-symbols-outlined text-sm">check_circle</span>
                          }
                        >
                          Открыть заявку
                        </Button>
                      ) : (
                        <Button
                          size="sm"
                          onClick={() => setSelectedSlot(slot)}
                          leftIcon={<span className="material-symbols-outlined text-sm">send</span>}
                        >
                          Заявка на это окно
                        </Button>
                      )}
                    </div>
                  </div>
                );
              })}
            </div>
          )}
        </div>
      </CardContent>
      <CreateRequestModal
        isOpen={selectedSlot !== null}
        onClose={() => setSelectedSlot(null)}
        engineerId={engineer.id}
        availabilitySlot={selectedSlot}
      />
    </Card>
  );
}

export default function EngineersPage() {
  const { user } = useAuth();
  const { data: engineers = [], isLoading, error } = useEngineers();
  const isCustomer = user?.role === 'customer';
  const { data: customerAvailabilityRequests } = useMyRequests(
    user?.id,
    1,
    100,
    { request_source: 'availability_slot' },
    { enabled: Boolean(isCustomer && user?.id) }
  );
  const slotRequestsById = useMemo(() => {
    const rawRequests = customerAvailabilityRequests as
      | { items?: RepairRequest[]; data?: RepairRequest[] }
      | undefined;
    const requests = rawRequests?.items ?? rawRequests?.data ?? [];
    const nextMap = new Map<string, RepairRequest>();

    requests.forEach(request => {
      const slotId = request.source_availability_slot_id;
      const requestWeight = getSlotRequestStatusWeight(request.status);

      if (!slotId || requestWeight === 0) {
        return;
      }

      const key = String(slotId);
      const currentRequest = nextMap.get(key);

      if (
        !currentRequest ||
        requestWeight > getSlotRequestStatusWeight(currentRequest.status)
      ) {
        nextMap.set(key, request);
      }
    });

    return nextMap;
  }, [customerAvailabilityRequests]);
  const slotRequestHistoryById = useMemo(() => {
    const rawRequests = customerAvailabilityRequests as
      | { items?: RepairRequest[]; data?: RepairRequest[] }
      | undefined;
    const requests = rawRequests?.items ?? rawRequests?.data ?? [];
    const nextMap = new Map<string, RepairRequest[]>();

    requests.forEach(request => {
      const slotId = request.source_availability_slot_id;
      if (!slotId) return;

      const key = String(slotId);
      const current = nextMap.get(key) ?? [];
      nextMap.set(key, [...current, request]);
    });

    nextMap.forEach((items, key) => {
      nextMap.set(
        key,
        [...items].sort((left, right) => {
          const leftTime = new Date(
            left.engineer_response_at ?? left.updated_at ?? left.created_at
          ).getTime();
          const rightTime = new Date(
            right.engineer_response_at ?? right.updated_at ?? right.created_at
          ).getTime();

          return (Number.isNaN(rightTime) ? 0 : rightTime) - (Number.isNaN(leftTime) ? 0 : leftTime);
        })
      );
    });

    return nextMap;
  }, [customerAvailabilityRequests]);

  const breadcrumbs = [
    {
      label: 'Главная',
      href: '/dashboard',
      icon: <span className="material-symbols-outlined text-sm">home</span>,
    },
    { label: 'Инженеры' },
  ];

  return (
    <Layout title="Инженеры" breadcrumbs={breadcrumbs} showSearch={false}>
      <div className="space-y-6">
        <Card>
          <CardHeader>
            <div className="flex flex-col gap-2 md:flex-row md:items-center md:justify-between">
              <div>
                <h2 className="text-xl font-semibold text-text-light dark:text-text-dark">
                  Инженеры и свободные окна
                </h2>
                <p className="mt-1 text-sm text-text-muted-light dark:text-text-muted-dark">
                  Выберите специалиста и отправьте заявку прямо на опубликованную свободную дату.
                </p>
              </div>
              <Badge variant="default">{engineers.length} инженеров</Badge>
            </div>
          </CardHeader>
        </Card>

        {isLoading ? (
          <Card>
            <CardContent className="p-8 text-center text-text-muted-light dark:text-text-muted-dark">
              Загружаем инженеров...
            </CardContent>
          </Card>
        ) : error ? (
          <Card>
            <CardContent className="p-8 text-center text-error">
              Не удалось загрузить инженеров.
            </CardContent>
          </Card>
        ) : engineers.length === 0 ? (
          <Card>
            <CardContent className="p-8 text-center text-text-muted-light dark:text-text-muted-dark">
              Инженеры пока не найдены.
            </CardContent>
          </Card>
        ) : (
          <div className="space-y-4">
            {engineers.map(engineer => (
              <EngineerCard
                key={engineer.id}
                engineer={engineer}
                slotRequestsById={slotRequestsById}
                slotRequestHistoryById={slotRequestHistoryById}
              />
            ))}
          </div>
        )}
      </div>
    </Layout>
  );
}
