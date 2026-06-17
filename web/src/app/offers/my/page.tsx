'use client';

import { useMemo, useState } from 'react';
import Link from 'next/link';
import { useAuth } from '@/contexts/AuthContext';
import { useLanguage } from '@/contexts/LanguageContext';
import { useMyOffers, useWithdrawOffer } from '@/hooks/useOffers';
import { useRequests } from '@/hooks/useRequests';
import { Layout } from '@/components/layout';
import AvailabilityRequestDecisionModal from '@/components/availability/AvailabilityRequestDecisionModal';
import RequestDetailsModal from '@/components/requests/RequestDetailsModal';
import { Offer, OfferStatus, RepairRequest, RequestStatus } from '@/types';
import { getOfferRequestId } from '@/lib/offer-utils';
import Button from '@/components/ui/Button';

type EngineerItemStatus = OfferStatus | 'completed';
type OfferFilter = EngineerItemStatus | 'all';
type DecisionMode = Extract<RequestStatus, 'active' | 'cancelled' | 'rejected'>;

const ENGINEER_STATUS_LABELS: Record<EngineerItemStatus, string> = {
  pending: 'Ожидает',
  accepted: 'В работе',
  completed: 'Завершено',
  rejected: 'Отклонено',
  withdrawn: 'Отозвано',
};

const STATUS_SORT_ORDER: Record<EngineerItemStatus, number> = {
  accepted: 0,
  pending: 1,
  completed: 2,
  rejected: 3,
  withdrawn: 4,
};

type EngineerRequestItem =
  | {
      type: 'offer';
      key: string;
      status: EngineerItemStatus;
      createdAt: string;
      requestId: string;
      offer: Offer;
      request?: RepairRequest;
    }
  | {
      type: 'availability';
      key: string;
      status: EngineerItemStatus;
      createdAt: string;
      requestId: string;
      request: RepairRequest;
    };

function formatMoney(value?: number | null) {
  if (value === undefined || value === null || Number.isNaN(value)) return '—';
  return `₸${value.toLocaleString('ru-RU')}`;
}

function formatDate(value?: string | null) {
  if (!value) return '—';
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return '—';
  return date.toLocaleDateString('ru-RU');
}

function getMachineName(request?: RepairRequest) {
  const machine = request?.machine;
  if (!machine) return '—';

  return [machine.manufacturer, machine.model].filter(Boolean).join(' ') || '—';
}

function mapAvailabilityStatus(status: RequestStatus): EngineerItemStatus {
  switch (status) {
    case 'pending':
      return 'pending';
    case 'active':
    case 'in_progress':
      return 'accepted';
    case 'completed':
      return 'completed';
    case 'rejected':
      return 'rejected';
    case 'cancelled':
      return 'withdrawn';
    default:
      return 'pending';
  }
}

function getEffectiveOfferStatus(offer: Offer): EngineerItemStatus {
  switch (offer.request?.status) {
    case 'completed':
      return 'completed';
    case 'cancelled':
      return 'withdrawn';
    case 'rejected':
      return 'rejected';
    default:
      return offer.status;
  }
}

function getAvailabilityStatusLabel(status: RequestStatus) {
  const labels: Record<RequestStatus, string> = {
    pending: 'Ждет ответа',
    active: 'В работе',
    in_progress: 'В работе',
    completed: 'Завершена',
    cancelled: 'Отменена',
    rejected: 'Отклонена',
  };

  return labels[status] ?? status;
}

export default function MyOffersPage() {
  const { user } = useAuth();
  const { t } = useLanguage();
  const { data: offersData, isLoading: offersLoading, error: offersError } = useMyOffers();
  const {
    data: availabilityRequestsData,
    isLoading: availabilityRequestsLoading,
    error: availabilityRequestsError,
  } = useRequests(
    1,
    100,
    {
      targetEngineerId: user?.id,
      requestSource: 'availability_slot',
    },
    { enabled: Boolean(user?.id && user.role === 'engineer') }
  );
  const withdrawOfferMutation = useWithdrawOffer();

  const [selectedOffer, setSelectedOffer] = useState<string | null>(null);
  const [selectedRequestId, setSelectedRequestId] = useState<number | string | null>(null);
  const [selectedDecision, setSelectedDecision] = useState<{
    request: RepairRequest;
    mode: DecisionMode;
  } | null>(null);
  const [decisionMessage, setDecisionMessage] = useState('');
  const [activeStatus, setActiveStatus] = useState<OfferFilter>('all');

  const breadcrumbs = [
    {
      label: t.common.home,
      href: '/dashboard',
      icon: <span className="material-symbols-outlined text-sm">home</span>,
    },
    { label: t.offers.title },
  ];

  const getOfferStatusColor = (status: EngineerItemStatus) => {
    switch (status) {
      case 'pending':
        return 'text-yellow-400 bg-yellow-400/10';
      case 'accepted':
        return 'text-green-400 bg-green-400/10';
      case 'completed':
        return 'text-blue-400 bg-blue-400/10';
      case 'rejected':
        return 'text-red-400 bg-red-400/10';
      case 'withdrawn':
        return 'text-white/40 bg-white/5';
      default:
        return 'text-white/40 bg-white/5';
    }
  };

  const getOfferStatusLabel = (status: EngineerItemStatus) => {
    return ENGINEER_STATUS_LABELS[status] ?? status;
  };

  const items = useMemo<EngineerRequestItem[]>(() => {
    const offers = offersData?.offers ?? [];
    const availabilityRequests = availabilityRequestsData?.data ?? [];

    const offerItems: EngineerRequestItem[] = offers.map((offer: Offer) => {
      const requestId = getOfferRequestId(offer);
      return {
        type: 'offer',
        key: `offer-${offer.id}`,
        status: getEffectiveOfferStatus(offer),
        createdAt: offer.created_at,
        requestId,
        offer,
        request: offer.request,
      };
    });

    const availabilityItems: EngineerRequestItem[] = availabilityRequests.map(request => ({
      type: 'availability',
      key: `availability-${request.id}`,
      status: mapAvailabilityStatus(request.status),
      createdAt: request.engineer_response_at ?? request.updated_at ?? request.created_at,
      requestId: String(request.id),
      request,
    }));

    return [...offerItems, ...availabilityItems].sort((left, right) => {
      const statusDelta = STATUS_SORT_ORDER[left.status] - STATUS_SORT_ORDER[right.status];
      if (statusDelta !== 0) return statusDelta;

      const leftTime = new Date(left.createdAt).getTime();
      const rightTime = new Date(right.createdAt).getTime();
      return (Number.isNaN(rightTime) ? 0 : rightTime) - (Number.isNaN(leftTime) ? 0 : leftTime);
    });
  }, [availabilityRequestsData?.data, offersData?.offers]);

  const filteredItems =
    activeStatus === 'all' ? items : items.filter(item => item.status === activeStatus);
  const activeFilterLabel =
    activeStatus === 'all' ? t.requests.all : getOfferStatusLabel(activeStatus);

  const stats: Array<{ key: EngineerItemStatus; label: string; icon: string; color: string }> = [
    { key: 'pending', label: ENGINEER_STATUS_LABELS.pending, icon: 'pending', color: 'text-yellow-400' },
    {
      key: 'accepted',
      label: ENGINEER_STATUS_LABELS.accepted,
      icon: 'check_circle',
      color: 'text-green-400',
    },
    {
      key: 'completed',
      label: ENGINEER_STATUS_LABELS.completed,
      icon: 'task_alt',
      color: 'text-blue-400',
    },
    { key: 'rejected', label: ENGINEER_STATUS_LABELS.rejected, icon: 'cancel', color: 'text-red-400' },
    {
      key: 'withdrawn',
      label: ENGINEER_STATUS_LABELS.withdrawn,
      icon: 'remove_circle',
      color: 'text-white/40',
    },
  ];

  const handleWithdrawOffer = async (offerId: string) => {
    try {
      setSelectedOffer(offerId);
      await withdrawOfferMutation.mutateAsync(offerId);
    } catch (err) {
      console.error('Failed to withdraw offer:', err);
    } finally {
      setSelectedOffer(null);
    }
  };

  const renderDetailsGrid = (item: EngineerRequestItem) => {
    const request = item.request;
    const price =
      item.type === 'offer'
        ? item.offer.price
        : item.request.engineer_proposed_price ?? item.request.budget;
    const duration =
      item.type === 'offer'
        ? item.offer.estimated_duration
        : item.request.engineer_estimated_duration_hours;
    const startDate =
      item.type === 'offer' ? item.offer.start_date : item.request.engineer_proposed_start_date;

    return (
      <>
        <div className="grid grid-cols-2 gap-4 text-sm md:grid-cols-4">
          <div>
            <p className="text-text-muted-dark mb-1 text-xs tracking-wider uppercase">Цена</p>
            <p className="text-text-dark font-medium">{formatMoney(price)}</p>
          </div>
          <div>
            <p className="text-text-muted-dark mb-1 text-xs tracking-wider uppercase">
              Длительность
            </p>
            <p className="text-text-dark font-medium">{duration ? `${duration}ч` : '—'}</p>
          </div>
          <div>
            <p className="text-text-muted-dark mb-1 text-xs tracking-wider uppercase">
              Дата начала
            </p>
            <p className="text-text-dark font-medium">{formatDate(startDate)}</p>
          </div>
          <div>
            <p className="text-text-muted-dark mb-1 text-xs tracking-wider uppercase">Подано</p>
            <p className="text-text-dark font-medium">{formatDate(item.createdAt)}</p>
          </div>
        </div>

        <div className="mt-4 grid grid-cols-2 gap-4 border-t border-white/10 pt-4 text-sm md:grid-cols-4">
          <div>
            <p className="text-text-muted-dark mb-1 text-xs tracking-wider uppercase">
              Оборудование
            </p>
            <p className="text-text-dark">{getMachineName(request)}</p>
          </div>
          <div>
            <p className="text-text-muted-dark mb-1 text-xs tracking-wider uppercase">
              {t.requests.location}
            </p>
            <p className="text-text-dark">{request?.location ?? '—'}</p>
          </div>
          <div>
            <p className="text-text-muted-dark mb-1 text-xs tracking-wider uppercase">
              Бюджет клиента
            </p>
            <p className="text-text-dark">{formatMoney(request?.budget)}</p>
          </div>
          <div>
            <p className="text-text-muted-dark mb-1 text-xs tracking-wider uppercase">
              {t.requests.deadline}
            </p>
            <p className="text-text-dark">{formatDate(request?.deadline)}</p>
          </div>
        </div>
      </>
    );
  };

  const renderItemActions = (item: EngineerRequestItem) => {
    if (item.type === 'offer') {
      return (
        <div className="flex flex-shrink-0 flex-col gap-2">
          {item.requestId ? (
            <Button
              variant="outline"
              size="sm"
              onClick={() => setSelectedRequestId(item.requestId)}
            >
              {t.common.viewDetails}
            </Button>
          ) : (
            <Button variant="outline" size="sm" disabled>
              {t.common.viewDetails}
            </Button>
          )}

          {item.status === 'pending' && (
            <Button
              variant="danger"
              size="sm"
              onClick={() => handleWithdrawOffer(String(item.offer.id))}
              isLoading={
                withdrawOfferMutation.isPending && selectedOffer === String(item.offer.id)
              }
            >
              {t.offers.withdraw}
            </Button>
          )}

          {item.status === 'accepted' && item.requestId && (
            <Link href={`/requests/${item.requestId}/work`}>
              <Button size="sm">Открыть работу</Button>
            </Link>
          )}
        </div>
      );
    }

    const request = item.request;
    const canAnswer = request.status === 'pending';
    const canManageAccepted = request.status === 'active' || request.status === 'in_progress';

    return (
      <div className="flex flex-shrink-0 flex-col gap-2">
        <Button
          variant="outline"
          size="sm"
          onClick={() => setSelectedRequestId(item.requestId)}
        >
          {t.common.viewDetails}
        </Button>

        {canAnswer && (
          <>
            <Button
              size="sm"
              onClick={() => setSelectedDecision({ request, mode: 'active' })}
            >
              Принять
            </Button>
            <Button
              variant="outline"
              size="sm"
              onClick={() => setSelectedDecision({ request, mode: 'cancelled' })}
            >
              Отказать
            </Button>
          </>
        )}

        {canManageAccepted && (
          <>
            <Button
              variant="outline"
              size="sm"
              onClick={() => setSelectedDecision({ request, mode: 'active' })}
            >
              Изменить условия
            </Button>
            <Link href={`/requests/${item.requestId}/work`}>
              <Button size="sm">В работу</Button>
            </Link>
          </>
        )}
      </div>
    );
  };

  const renderItem = (item: EngineerRequestItem) => {
    const request = item.request;
    const title =
      request?.title?.trim() ||
      (item.requestId ? `Заявка #${item.requestId}` : 'Заявка клиента');
    const description =
      item.type === 'offer'
        ? item.offer.description
        : item.request.engineer_response_message?.trim() || item.request.description;
    const statusLabel =
      item.type === 'offer'
        ? getOfferStatusLabel(item.status)
        : getAvailabilityStatusLabel(item.request.status);

    return (
      <div key={item.key} className="bg-surface-dark rounded-xl border border-white/10 p-6">
        <div className="flex flex-col gap-5 lg:flex-row lg:items-start lg:justify-between">
          <div className="min-w-0 flex-1">
            <div className="mb-2 flex flex-wrap items-center gap-3">
              <h3 className="text-text-dark truncate text-lg font-semibold">{title}</h3>
              <span
                className={`rounded-full px-2 py-0.5 text-xs font-medium ${getOfferStatusColor(
                  item.status
                )}`}
              >
                {statusLabel}
              </span>
              <span className="rounded-full border border-white/10 bg-white/5 px-2 py-0.5 text-xs font-medium text-text-muted-dark">
                {item.type === 'offer' ? 'Отклик на заявку' : 'Заявка на ваше окно'}
              </span>
            </div>
            <p className="text-text-muted-dark mb-4 text-sm leading-6">{description}</p>
            {item.status === 'accepted' && (
              <p className="mb-4 rounded-lg border border-emerald-500/20 bg-emerald-500/10 px-3 py-2 text-sm text-emerald-200">
                Клиент принял предложение. Заявка находится в работе.
              </p>
            )}
            {item.status === 'completed' && (
              <p className="mb-4 rounded-lg border border-blue-500/20 bg-blue-500/10 px-3 py-2 text-sm text-blue-200">
                Работа завершена и перенесена в историю.
              </p>
            )}
            {renderDetailsGrid(item)}
          </div>

          {renderItemActions(item)}
        </div>
      </div>
    );
  };

  if (user && user.role !== 'engineer') {
    return (
      <div className="bg-background-dark flex min-h-screen items-center justify-center">
        <div className="text-center">
          <h1 className="text-text-dark text-2xl font-bold">{t.status.accessDenied}</h1>
          <p className="text-text-muted-dark mt-2">{t.status.noPermission}</p>
        </div>
      </div>
    );
  }

  if (offersLoading || availabilityRequestsLoading) {
    return (
      <div className="bg-background-dark flex min-h-screen items-center justify-center">
        <div className="text-center">
          <div className="border-primary mx-auto h-8 w-8 animate-spin rounded-full border-4 border-t-transparent" />
          <p className="text-text-muted-dark mt-2">{t.common.loading}</p>
        </div>
      </div>
    );
  }

  if (offersError || availabilityRequestsError) {
    return (
      <div className="bg-background-dark flex min-h-screen items-center justify-center">
        <div className="text-center">
          <h1 className="text-text-dark text-2xl font-bold">{t.common.error}</h1>
          <p className="text-text-muted-dark mt-2">
            Не удалось загрузить заявки инженера. Проверьте API и попробуйте обновить страницу.
          </p>
        </div>
      </div>
    );
  }

  return (
    <Layout title={t.offers.title} breadcrumbs={breadcrumbs}>
      <div className="space-y-8">
        <div className="mb-8 flex flex-col gap-4 lg:flex-row lg:items-center lg:justify-between">
          <div>
            <h1 className="text-text-dark text-3xl font-bold">{t.offers.title}</h1>
            <p className="text-text-muted-dark mt-1">
              Здесь собраны ваши отклики на заявки и прямые заявки клиентов на ваши свободные окна.
            </p>
          </div>
          <Link href="/requests/browse">
            <Button>{t.browse.title}</Button>
          </Link>
        </div>

        <div className="mb-8 grid grid-cols-2 gap-4 md:grid-cols-5">
          {stats.map(stat => {
            const isActive = activeStatus === stat.key;
            const count = items.filter(item => item.status === stat.key).length;

            return (
              <button
                key={stat.key}
                type="button"
                onClick={() => setActiveStatus(prev => (prev === stat.key ? 'all' : stat.key))}
                className={`rounded-xl border p-5 text-left transition-all duration-200 ${
                  isActive
                    ? 'border-primary bg-primary/5 shadow-[0_0_0_1px_rgba(255,122,26,0.35)]'
                    : 'bg-surface-dark border-white/10 hover:border-white/20'
                }`}
              >
                <div className="flex items-center gap-3">
                  <span className={`material-symbols-outlined ${stat.color}`}>{stat.icon}</span>
                  <div>
                    <p className="text-text-muted-dark text-xs">{stat.label}</p>
                    <p className="text-text-dark text-2xl font-bold">{count}</p>
                  </div>
                </div>
              </button>
            );
          })}
        </div>

        <div className="space-y-4">
          {decisionMessage && (
            <div className="rounded-xl border border-emerald-500/30 bg-emerald-500/10 px-4 py-3 text-sm text-emerald-200">
              {decisionMessage}
            </div>
          )}

          {items.length > 0 && (
            <div className="bg-surface-dark flex flex-wrap items-center justify-between gap-3 rounded-xl border border-white/10 px-4 py-3">
              <div>
                <p className="text-text-muted-dark text-sm">
                  {t.common.filter}: <span className="text-text-dark">{activeFilterLabel}</span>
                </p>
                <p className="text-text-muted-dark text-xs">
                  {filteredItems.length} / {items.length}
                </p>
              </div>
              {activeStatus !== 'all' && (
                <button
                  type="button"
                  onClick={() => setActiveStatus('all')}
                  className="text-text-dark rounded-lg border border-white/10 px-3 py-2 text-sm transition-colors hover:border-white/20 hover:bg-white/5"
                >
                  {t.common.reset}
                </button>
              )}
            </div>
          )}

          {!items.length ? (
            <div className="bg-surface-dark rounded-xl border border-white/10 py-16 text-center">
              <div className="mb-4 text-5xl">0</div>
              <h3 className="text-text-dark mb-2 text-xl font-semibold">
                У вас пока нет заявок клиентов
              </h3>
              <p className="text-text-muted-dark mb-6">
                Откликнитесь на доступную заявку или дождитесь прямой заявки на ваше свободное
                окно.
              </p>
              <Link href="/requests/browse">
                <Button>{t.browse.title}</Button>
              </Link>
            </div>
          ) : !filteredItems.length ? (
            <div className="bg-surface-dark rounded-xl border border-white/10 py-16 text-center">
              <div className="mb-4 text-5xl">0</div>
              <h3 className="text-text-dark mb-2 text-xl font-semibold">{activeFilterLabel}</h3>
              <p className="text-text-muted-dark mb-6">{t.offers.noOffers}</p>
              <button
                type="button"
                onClick={() => setActiveStatus('all')}
                className="text-text-dark rounded-lg border border-white/10 px-4 py-2 text-sm transition-colors hover:border-white/20 hover:bg-white/5"
              >
                {t.common.reset}
              </button>
            </div>
          ) : (
            filteredItems.map(renderItem)
          )}
        </div>
      </div>

      <RequestDetailsModal
        isOpen={selectedRequestId !== null}
        requestId={selectedRequestId}
        onClose={() => setSelectedRequestId(null)}
      />

      <AvailabilityRequestDecisionModal
        isOpen={selectedDecision !== null}
        mode={selectedDecision?.mode ?? null}
        request={selectedDecision?.request ?? null}
        linkedSlot={null}
        onClose={() => setSelectedDecision(null)}
        onSuccess={message => {
          setDecisionMessage(message);
          setSelectedDecision(null);
        }}
      />
    </Layout>
  );
}
