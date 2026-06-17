'use client';

import { useEffect, useMemo, useState } from 'react';
import Link from 'next/link';
import { useAuth } from '@/contexts/AuthContext';
import { useCompleteWork, useRequest, useUpdateRequestStatus } from '@/hooks/useRequests';
import { useAcceptOffer, useOffersByRequest, useRejectOffer } from '@/hooks/useOffers';
import { CompleteWorkData, Offer, User } from '@/types';
import { Button, Modal, ModalContent, RequestAttachments } from '@/components/ui';
import CreateOfferModal from '@/components/offers/CreateOfferModal';
import CompleteWorkModal from '@/components/requests/CompleteWorkModal';
import AvailabilityRequestEngineerCard from '@/components/requests/AvailabilityRequestEngineerCard';
import { fetchEngineerProfilesMap } from '@/lib/engineer-profiles';
import { getOfferEngineerId } from '@/lib/offer-utils';

interface RequestDetailsModalProps {
  isOpen: boolean;
  onClose: () => void;
  requestId: number | string | null;
}

type RequestOffer = Omit<Offer, 'attachments' | 'engineer'> & {
  attachments?: string[];
  created_at?: string;
  engineer?: User | null;
  engineer_id?: number | string;
  estimated_duration?: number;
  price?: number;
  start_date?: string;
};

const statusStyles: Record<string, string> = {
  pending: 'text-yellow-400 bg-yellow-400/10',
  active: 'text-green-400 bg-green-400/10',
  in_progress: 'text-green-400 bg-green-400/10',
  completed: 'text-white/50 bg-white/10',
  cancelled: 'text-red-400 bg-red-400/10',
  rejected: 'text-red-400 bg-red-400/10',
};

const priorityStyles: Record<string, string> = {
  critical: 'text-red-400 bg-red-400/10',
  urgent: 'text-red-400 bg-red-400/10',
  high: 'text-orange-400 bg-orange-400/10',
  medium: 'text-yellow-400 bg-yellow-400/10',
  low: 'text-green-400 bg-green-400/10',
};

const statusLabels: Record<string, string> = {
  pending: 'Ожидает',
  active: 'В работе',
  in_progress: 'В работе',
  completed: 'Завершена',
  cancelled: 'Отменена',
  rejected: 'Отклонена',
};

const priorityLabels: Record<string, string> = {
  critical: 'Критичный',
  urgent: 'Срочный',
  high: 'Высокий',
  medium: 'Средний',
  low: 'Низкий',
};

const offerStatusStyles: Record<string, string> = {
  pending: 'text-yellow-400 bg-yellow-400/10',
  accepted: 'text-green-400 bg-green-400/10',
  rejected: 'text-red-400 bg-red-400/10',
  withdrawn: 'text-white/50 bg-white/10',
};

const offerStatusLabels: Record<string, string> = {
  pending: 'Ожидает',
  accepted: 'Принято',
  rejected: 'Отклонено',
  withdrawn: 'Отозвано',
};

function formatDate(value?: string, withTime = false) {
  if (!value) {
    return 'Не указано';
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

function formatBudget(value?: number) {
  if (value == null) {
    return 'Не указан';
  }

  return `₸${value.toLocaleString('ru-RU')}`;
}

export default function RequestDetailsModal({
  isOpen,
  onClose,
  requestId,
}: RequestDetailsModalProps) {
  const { user } = useAuth();
  const normalizedRequestId = requestId == null ? '' : String(requestId);
  const {
    data: request,
    isLoading: isRequestLoading,
    error: requestError,
    refetch: refetchRequest,
  } = useRequest(normalizedRequestId);
  const {
    data: offersResponse,
    isLoading: isOffersLoading,
    refetch: refetchOffers,
  } = useOffersByRequest(normalizedRequestId);
  const acceptOfferMutation = useAcceptOffer();
  const rejectOfferMutation = useRejectOffer();
  const completeWorkMutation = useCompleteWork();
  const updateStatusMutation = useUpdateRequestStatus();
  const [showCreateOfferModal, setShowCreateOfferModal] = useState(false);
  const [showCompleteWorkModal, setShowCompleteWorkModal] = useState(false);
  const [selectedOfferId, setSelectedOfferId] = useState<string | null>(null);
  const [engineerProfiles, setEngineerProfiles] = useState<Record<string, User>>({});
  const [completeWorkError, setCompleteWorkError] = useState('');
  const [requestActionError, setRequestActionError] = useState('');

  const offerItems = useMemo(
    () => (offersResponse?.data ?? []) as RequestOffer[],
    [offersResponse?.data]
  );

  useEffect(() => {
    const engineerIds = [
      ...offerItems.map(offer =>
        getOfferEngineerId(offer as Offer & { engineer_id?: number | string })
      ),
      request?.target_engineer_id,
    ];

    if (!isOpen || engineerIds.every(id => !id)) {
      setEngineerProfiles({});
      return;
    }

    let cancelled = false;

    const loadProfiles = async () => {
      const nextProfiles = await fetchEngineerProfilesMap(engineerIds);

      if (!cancelled) {
        setEngineerProfiles(nextProfiles);
      }
    };

    loadProfiles();

    return () => {
      cancelled = true;
    };
  }, [isOpen, offerItems, request?.target_engineer_id]);

  const isAvailabilityRequest = request?.request_source === 'availability_slot';
  const targetEngineerId = request?.target_engineer_id ? String(request.target_engineer_id) : '';
  const targetEngineerProfile = targetEngineerId ? engineerProfiles[targetEngineerId] : undefined;
  const targetEngineerName =
    `${targetEngineerProfile?.firstName ?? ''} ${targetEngineerProfile?.lastName ?? ''}`.trim() ||
    (targetEngineerId ? `Инженер #${targetEngineerId}` : 'Не указан');

  const canCreateOffer = useMemo(() => {
    if (user?.role !== 'engineer' || !request) {
      return false;
    }

    if (request.request_source === 'availability_slot') {
      return false;
    }

    return request.status === 'pending' || !request.status;
  }, [request, user?.role]);

  const canManageOffers = useMemo(() => {
    if (!user || !request) {
      return false;
    }

    return (
      user.role === 'admin' ||
      (user.role === 'customer' && String(user.id) === String(request.customer_id))
    );
  }, [request, user]);

  const canCompleteWork = useMemo(() => {
    if (!user || user.role !== 'engineer' || !request) {
      return false;
    }

    const isActiveRequest = request.status === 'active' || request.status === 'in_progress';
    if (!isActiveRequest) {
      return false;
    }

    const isTargetAvailabilityEngineer =
      request.request_source === 'availability_slot' &&
      request.target_engineer_id != null &&
      String(request.target_engineer_id) === String(user.id);

    const hasAcceptedOffer = offerItems.some(offer => {
      const engineerId = getOfferEngineerId(offer as Offer & { engineer_id?: number | string });
      return offer.status === 'accepted' && String(engineerId) === String(user.id);
    });

    return isTargetAvailabilityEngineer || hasAcceptedOffer;
  }, [offerItems, request, user]);

  const isCustomerWaitingForCompletion =
    user?.role === 'customer' &&
    request &&
    (request.status === 'active' || request.status === 'in_progress');

  const canCancelRequest =
    user?.role === 'customer' &&
    request &&
    String(user.id) === String(request.customer_id) &&
    (request.status === 'pending' || request.status === 'active');

  const handleOfferCreated = async () => {
    setShowCreateOfferModal(false);
    await Promise.all([refetchRequest(), refetchOffers()]);
  };

  const handleAcceptOffer = async (offerId: string) => {
    try {
      setSelectedOfferId(offerId);
      await acceptOfferMutation.mutateAsync(offerId);
      await Promise.all([refetchRequest(), refetchOffers()]);
    } finally {
      setSelectedOfferId(null);
    }
  };

  const handleRejectOffer = async (offerId: string) => {
    try {
      setSelectedOfferId(offerId);
      await rejectOfferMutation.mutateAsync({ id: offerId });
      await Promise.all([refetchRequest(), refetchOffers()]);
    } finally {
      setSelectedOfferId(null);
    }
  };

  const handleCompleteWork = async (data: CompleteWorkData) => {
    try {
      setCompleteWorkError('');
      await completeWorkMutation.mutateAsync({ id: normalizedRequestId, data });
      setShowCompleteWorkModal(false);
      await Promise.all([refetchRequest(), refetchOffers()]);
    } catch (error) {
      setCompleteWorkError(
        error instanceof Error ? error.message : 'Не удалось завершить работу'
      );
    }
  };

  const handleCancelRequest = async () => {
    if (!request) {
      return;
    }

    const confirmed = window.confirm('Отменить эту заявку?');
    if (!confirmed) {
      return;
    }

    try {
      setRequestActionError('');
      await updateStatusMutation.mutateAsync({
        id: normalizedRequestId,
        status: 'cancelled',
      });
      await Promise.all([refetchRequest(), refetchOffers()]);
    } catch (error) {
      setRequestActionError(
        error instanceof Error ? error.message : 'Не удалось отменить заявку'
      );
    }
  };

  return (
    <>
      <Modal
        isOpen={isOpen}
        onClose={onClose}
        size="compact"
        title={request?.title || 'Подробности заявки'}
      >
        <ModalContent className="space-y-4 p-4 sm:p-5">
          {isRequestLoading ? (
            <div className="flex min-h-[220px] flex-col items-center justify-center gap-3 text-center">
              <div className="border-primary h-8 w-8 animate-spin rounded-full border-4 border-t-transparent" />
              <p className="text-text-muted-dark text-sm">Загружаю полные детали заявки...</p>
            </div>
          ) : requestError || !request ? (
            <div className="flex min-h-[220px] flex-col items-center justify-center gap-3 text-center">
              <span className="material-symbols-outlined text-4xl text-red-400">error</span>
              <div>
                <h3 className="text-text-dark text-lg font-semibold">Не удалось открыть заявку</h3>
                <p className="text-text-muted-dark mt-1 text-sm">
                  Попробуйте закрыть окно и открыть заявку ещё раз.
                </p>
              </div>
            </div>
          ) : (
            <>
              <div className="flex flex-wrap items-center gap-2">
                <span
                  className={`rounded-full px-3 py-1 text-xs font-semibold uppercase ${
                    priorityStyles[request.priority] ?? 'bg-white/10 text-white'
                  }`}
                >
                  {priorityLabels[request.priority] ?? request.priority}
                </span>
                <span
                  className={`rounded-full px-3 py-1 text-xs font-semibold uppercase ${
                    statusStyles[request.status] ?? 'bg-white/10 text-white'
                  }`}
                >
                  {statusLabels[request.status] ?? request.status}
                </span>
              </div>

              <div className="grid gap-4 lg:grid-cols-[minmax(0,1fr)_280px]">
                <div className="space-y-4">
                  <section className="bg-background-dark rounded-lg border border-white/10 p-4">
                    <h3 className="text-text-dark mb-2 text-base font-semibold">Описание</h3>
                    <p className="text-text-muted-dark text-sm leading-6 whitespace-pre-line">
                      {request.description || 'Описание не указано.'}
                    </p>
                  </section>

                  <section className="bg-background-dark rounded-lg border border-white/10 p-4">
                    <div className="mb-3 flex items-center gap-2">
                      <span className="material-symbols-outlined text-primary text-lg">
                        precision_manufacturing
                      </span>
                      <h3 className="text-text-dark text-base font-semibold">Оборудование</h3>
                    </div>

                    <div className="grid gap-3 sm:grid-cols-2">
                      <div>
                        <p className="text-text-muted-dark mb-1 text-xs tracking-wider uppercase">
                          ID оборудования
                        </p>
                        <p className="text-text-dark font-semibold">{request.machine_id}</p>
                      </div>
                      <div>
                        <p className="text-text-muted-dark mb-1 text-xs tracking-wider uppercase">
                          Производитель
                        </p>
                        <p className="text-text-dark font-semibold">
                          {request.machine?.manufacturer || 'Не указан'}
                        </p>
                      </div>
                      <div>
                        <p className="text-text-muted-dark mb-1 text-xs tracking-wider uppercase">
                          Модель
                        </p>
                        <p className="text-text-dark font-semibold">
                          {request.machine?.model || 'Не указана'}
                        </p>
                      </div>
                      <div>
                        <p className="text-text-muted-dark mb-1 text-xs tracking-wider uppercase">
                          Год
                        </p>
                        <p className="text-text-dark font-semibold">
                          {request.machine?.year || 'Не указан'}
                        </p>
                      </div>
                      <div>
                        <p className="text-text-muted-dark mb-1 text-xs tracking-wider uppercase">
                          Серийный номер
                        </p>
                        <p className="text-text-dark font-semibold">
                          {request.machine?.serial_number || 'Не указан'}
                        </p>
                      </div>
                      <div>
                        <p className="text-text-muted-dark mb-1 text-xs tracking-wider uppercase">
                          Страна производства
                        </p>
                        <p className="text-text-dark font-semibold">
                          {request.machine?.country || 'Не указана'}
                        </p>
                      </div>
                    </div>

                    {request.machine?.attachments && request.machine.attachments.length > 0 && (
                      <div className="mt-4 border-t border-white/10 pt-4">
                        <h4 className="text-text-dark mb-2 text-sm font-semibold">
                          Фото оборудования
                        </h4>
                        <RequestAttachments storagePaths={request.machine.attachments} />
                      </div>
                    )}
                  </section>

                  {request.attachments && request.attachments.length > 0 && (
                    <section className="bg-background-dark rounded-lg border border-white/10 p-4">
                      <div className="mb-3 flex items-center gap-2">
                        <span className="material-symbols-outlined text-primary text-lg">
                          attach_file
                        </span>
                        <h3 className="text-text-dark text-base font-semibold">
                          Вложения заявки ({request.attachments.length})
                        </h3>
                      </div>
                      <RequestAttachments storagePaths={request.attachments} />
                    </section>
                  )}

                  {isAvailabilityRequest ? (
                    <section className="bg-background-dark rounded-lg border border-white/10 p-4">
                      <h3 className="text-text-dark mb-3 text-base font-semibold">
                        Инженер по выбранному окну
                      </h3>
                      <AvailabilityRequestEngineerCard
                        request={request}
                        engineer={targetEngineerProfile}
                      />
                    </section>
                  ) : (
                    <section className="bg-background-dark rounded-lg border border-white/10 p-4">
                    <div className="mb-3 flex items-center justify-between gap-3">
                      <h3 className="text-text-dark text-base font-semibold">
                        Предложения ({offerItems.length})
                      </h3>
                      {isOffersLoading && (
                        <div className="flex items-center gap-2 text-sm text-white/50">
                          <div className="border-primary h-4 w-4 animate-spin rounded-full border-2 border-t-transparent" />
                          <span>Обновляем предложения...</span>
                        </div>
                      )}
                    </div>

                    {offerItems.length === 0 ? (
                      <div className="rounded-lg border border-white/10 bg-white/[0.02] py-8 text-center">
                        <div className="mb-2 text-3xl">0</div>
                        <h4 className="text-text-dark text-base font-semibold">
                          Пока нет предложений
                        </h4>
                        <p className="text-text-muted-dark mt-2 text-sm">
                          Когда инженеры откликнутся, их предложения появятся здесь.
                        </p>
                      </div>
                    ) : (
                      <div className="space-y-3">
                        {offerItems.map(offer => {
                          const engineerId = getOfferEngineerId(
                            offer as Offer & { engineer_id?: number | string }
                          );
                          const engineerProfile =
                            (engineerId ? engineerProfiles[engineerId] : undefined) ??
                            offer.engineer;
                          const engineerName =
                            engineerProfile &&
                            `${engineerProfile.firstName ?? ''} ${engineerProfile.lastName ?? ''}`.trim()
                              ? `${engineerProfile.firstName ?? ''} ${engineerProfile.lastName ?? ''}`.trim()
                              : engineerId
                                ? `Инженер #${engineerId}`
                                : 'Инженер';
                          const engineerCompany =
                            engineerProfile?.company?.trim() || 'Частный специалист';
                          const engineerSpecialization =
                            engineerProfile?.specialization?.trim() || 'Специализация не указана';
                          const engineerExperience =
                            Number(engineerProfile?.experienceYears ?? 0) > 0
                              ? `${engineerProfile?.experienceYears} лет опыта`
                              : 'Опыт не указан';
                          const engineerInitials = engineerName
                            .split(/\s+/)
                            .filter(Boolean)
                            .slice(0, 2)
                            .map(part => part[0]?.toUpperCase())
                            .join('');

                          return (
                            <div
                              key={offer.id}
                              className="rounded-lg border border-white/10 bg-white/[0.02] p-4"
                            >
                              <div className="flex flex-col gap-4 xl:flex-row xl:items-start xl:justify-between">
                                <div className="min-w-0 flex-1">
                                  <div className="mb-3 flex flex-wrap items-center gap-3">
                                    <span
                                      className={`rounded-full px-2.5 py-1 text-xs font-semibold uppercase ${
                                        offerStatusStyles[offer.status] ?? 'bg-white/10 text-white'
                                      }`}
                                    >
                                      {offerStatusLabels[offer.status] ?? offer.status}
                                    </span>
                                  </div>

                                  <div className="mb-3 rounded-lg border border-white/10 bg-background-dark/70 p-3">
                                    <div className="flex flex-wrap items-center justify-between gap-3">
                                      <div className="flex min-w-0 items-center gap-3">
                                        <div className="bg-primary/15 text-primary flex h-10 w-10 flex-shrink-0 items-center justify-center rounded-full text-sm font-bold">
                                          {engineerInitials || 'И'}
                                        </div>
                                        <div className="min-w-0">
                                          {engineerId ? (
                                            <Link
                                              href={`/engineers/${engineerId}`}
                                              className="text-text-dark hover:text-primary inline-flex items-center gap-1.5 font-semibold transition-colors"
                                            >
                                              {engineerName}
                                              <span className="material-symbols-outlined text-sm">
                                                open_in_new
                                              </span>
                                            </Link>
                                          ) : (
                                            <p className="text-text-dark font-semibold">
                                              {engineerName}
                                            </p>
                                          )}
                                          <p className="text-text-muted-dark mt-0.5 truncate text-sm">
                                            {engineerCompany} · {engineerSpecialization}
                                          </p>
                                        </div>
                                      </div>
                                      <span className="rounded-full border border-white/10 bg-white/5 px-2.5 py-1 text-xs font-semibold text-text-dark">
                                        {engineerExperience}
                                      </span>
                                    </div>
                                  </div>

                                  <div className="mb-4 rounded-lg bg-white/[0.03] p-3">
                                    <p className="text-text-muted-dark mb-2 text-xs font-semibold tracking-wider uppercase">
                                      Текст предложения
                                    </p>
                                    <p className="text-text-dark text-sm leading-6">
                                      {offer.description ||
                                        'Инженер не добавил описание предложения.'}
                                    </p>
                                  </div>

                                  <div className="grid gap-3 sm:grid-cols-2 xl:grid-cols-4">
                                    <div>
                                      <p className="text-text-muted-dark mb-1 text-xs tracking-wider uppercase">
                                        Цена
                                      </p>
                                      <p className="text-text-dark font-semibold">
                                        {formatBudget(offer.price)}
                                      </p>
                                    </div>
                                    <div>
                                      <p className="text-text-muted-dark mb-1 text-xs tracking-wider uppercase">
                                        Длительность
                                      </p>
                                      <p className="text-text-dark font-semibold">
                                        {offer.estimated_duration
                                          ? `${offer.estimated_duration}ч`
                                          : 'Не указана'}
                                      </p>
                                    </div>
                                    <div>
                                      <p className="text-text-muted-dark mb-1 text-xs tracking-wider uppercase">
                                        Дата начала
                                      </p>
                                      <p className="text-text-dark font-semibold">
                                        {formatDate(offer.start_date)}
                                      </p>
                                    </div>
                                    <div>
                                      <p className="text-text-muted-dark mb-1 text-xs tracking-wider uppercase">
                                        Подано
                                      </p>
                                      <p className="text-text-dark font-semibold">
                                        {formatDate(offer.created_at)}
                                      </p>
                                    </div>
                                  </div>
                                </div>

                                {canManageOffers && offer.status === 'pending' && (
                                  <div className="flex flex-shrink-0 flex-col gap-2">
                                    <Button
                                      size="sm"
                                      variant="danger"
                                      onClick={() => handleRejectOffer(String(offer.id))}
                                      isLoading={
                                        rejectOfferMutation.isPending &&
                                        selectedOfferId === String(offer.id)
                                      }
                                    >
                                      Отклонить
                                    </Button>
                                    <Button
                                      size="sm"
                                      onClick={() => handleAcceptOffer(String(offer.id))}
                                      isLoading={
                                        acceptOfferMutation.isPending &&
                                        selectedOfferId === String(offer.id)
                                      }
                                    >
                                      Принять
                                    </Button>
                                  </div>
                                )}
                              </div>
                            </div>
                          );
                        })}
                      </div>
                    )}
                    </section>
                  )}
                </div>

                <aside className="bg-background-dark h-fit rounded-lg border border-white/10 p-4">
                  <h3 className="text-text-dark mb-3 text-base font-semibold">Детали заявки</h3>
                  <div className="space-y-3">
                    <div>
                      <p className="text-text-muted-dark mb-1 text-xs tracking-wider uppercase">
                        Оборудование
                      </p>
                      <p className="text-text-dark font-semibold">
                        {request.machine?.model || `ID: ${request.machine_id}`}
                      </p>
                      {request.machine?.manufacturer && (
                        <p className="text-text-muted-dark mt-1 text-sm">
                          {request.machine.manufacturer}
                        </p>
                      )}
                    </div>
                    <div>
                      <p className="text-text-muted-dark mb-1 text-xs tracking-wider uppercase">
                        Локация
                      </p>
                      <p className="text-text-dark font-semibold">
                        {request.location || 'Не указана'}
                      </p>
                    </div>
                    <div>
                      <p className="text-text-muted-dark mb-1 text-xs tracking-wider uppercase">
                        Бюджет
                      </p>
                      <p className="text-text-dark font-semibold">{formatBudget(request.budget)}</p>
                    </div>
                    <div>
                      <p className="text-text-muted-dark mb-1 text-xs tracking-wider uppercase">
                        Срок
                      </p>
                      <p className="text-text-dark font-semibold">{formatDate(request.deadline)}</p>
                    </div>
                    <div>
                      <p className="text-text-muted-dark mb-1 text-xs tracking-wider uppercase">
                        Клиент
                      </p>
                      <p className="text-text-dark font-semibold">
                        {[request.customer?.firstName, request.customer?.lastName]
                          .filter(Boolean)
                          .join(' ') || 'Не указан'}
                      </p>
                    </div>
                    {request.customer?.company && (
                      <div>
                        <p className="text-text-muted-dark mb-1 text-xs tracking-wider uppercase">
                          Компания клиента
                        </p>
                        <p className="text-text-dark font-semibold">{request.customer.company}</p>
                      </div>
                    )}
                    {isAvailabilityRequest && targetEngineerId && (
                      <div>
                        <p className="text-text-muted-dark mb-1 text-xs tracking-wider uppercase">
                          Назначенный инженер
                        </p>
                        <p className="text-text-dark font-semibold">{targetEngineerName}</p>
                        {request.source_availability_slot_id && (
                          <p className="text-text-muted-dark mt-1 text-sm">
                            Окно #{request.source_availability_slot_id}
                          </p>
                        )}
                      </div>
                    )}
                    <div>
                      <p className="text-text-muted-dark mb-1 text-xs tracking-wider uppercase">
                        Создана
                      </p>
                      <p className="text-text-dark font-semibold">
                        {formatDate(request.created_at, true)}
                      </p>
                    </div>
                  </div>

                  {canCreateOffer && (
                    <div className="mt-4 border-t border-white/10 pt-4">
                      <Button
                        onClick={() => setShowCreateOfferModal(true)}
                        className="w-full justify-center"
                      >
                        Создать предложение
                      </Button>
                    </div>
                  )}

                  {canCompleteWork && (
                    <div className="mt-4 border-t border-white/10 pt-4">
                      <Button
                        onClick={() => setShowCompleteWorkModal(true)}
                        className="w-full justify-center"
                        leftIcon={<span className="material-symbols-outlined text-sm">task_alt</span>}
                      >
                        Завершить работу
                      </Button>
                    </div>
                  )}

                  {canCancelRequest && (
                    <div className="mt-4 border-t border-white/10 pt-4">
                      <Button
                        variant="danger"
                        onClick={handleCancelRequest}
                        isLoading={updateStatusMutation.isPending}
                        className="w-full justify-center"
                        leftIcon={<span className="material-symbols-outlined text-sm">cancel</span>}
                      >
                        Отменить заявку
                      </Button>
                    </div>
                  )}

                  {requestActionError && (
                    <div className="mt-3 rounded-lg border border-red-400/20 bg-red-400/10 p-3 text-sm text-red-300">
                      {requestActionError}
                    </div>
                  )}

                  {isCustomerWaitingForCompletion && (
                    <div className="mt-4 rounded-lg border border-info/20 bg-info/10 p-3 text-sm text-info">
                      Работа в процессе. Когда ремонт выполнен, назначенный инженер должен нажать
                      «Завершить работу», чтобы заявка ушла в историю ремонта.
                    </div>
                  )}
                </aside>
              </div>
            </>
          )}
        </ModalContent>
      </Modal>

      {request && (
        <CreateOfferModal
          isOpen={showCreateOfferModal}
          onClose={() => setShowCreateOfferModal(false)}
          requestId={request.id}
          onSuccess={handleOfferCreated}
        />
      )}

      <CompleteWorkModal
        isOpen={showCompleteWorkModal}
        request={request}
        isLoading={completeWorkMutation.isPending}
        error={completeWorkError}
        onClose={() => {
          if (!completeWorkMutation.isPending) {
            setShowCompleteWorkModal(false);
            setCompleteWorkError('');
          }
        }}
        onSubmit={handleCompleteWork}
      />
    </>
  );
}
