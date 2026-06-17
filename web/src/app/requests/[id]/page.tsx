'use client';

import { useState, useEffect } from 'react';
import { useParams } from 'next/navigation';
import { useAuth } from '@/contexts/AuthContext';
import { useLanguage } from '@/contexts/LanguageContext';
import { RequestService } from '@/services/requests';
import { OfferService } from '@/services/offers';
import {
  CompleteWorkData,
  RepairRequest,
  Offer,
  RequestPriority,
  RequestStatus,
  OfferStatus,
  User,
} from '@/types';
import { useCompleteWork } from '@/hooks/useRequests';
import Button from '@/components/ui/Button';
import { PageTransition, RequestAttachments } from '@/components/ui';
import CreateOfferModal from '@/components/offers/CreateOfferModal';
import CompleteWorkModal from '@/components/requests/CompleteWorkModal';
import AvailabilityRequestEngineerCard from '@/components/requests/AvailabilityRequestEngineerCard';
import Link from 'next/link';
import { getOfferEngineerId } from '@/lib/offer-utils';
import { fetchEngineerProfilesMap } from '@/lib/engineer-profiles';

export default function RequestDetailPage() {
  const params = useParams();
  const requestId = params.id as string;
  const { user } = useAuth();
  const { t } = useLanguage();

  const [request, setRequest] = useState<RepairRequest | null>(null);
  const [offers, setOffers] = useState<any>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [selectedOffer, setSelectedOffer] = useState<string | null>(null);
  const [showCreateOfferModal, setShowCreateOfferModal] = useState(false);
  const [showCompleteWorkModal, setShowCompleteWorkModal] = useState(false);
  const [engineerProfiles, setEngineerProfiles] = useState<Record<string, User>>({});
  const [completeWorkError, setCompleteWorkError] = useState('');
  const [requestActionError, setRequestActionError] = useState('');
  const [requestActionLoading, setRequestActionLoading] = useState(false);
  const completeWorkMutation = useCompleteWork();
  const offerItems = offers?.data ?? [];

  const fetchRequestData = async () => {
    const [requestResponse, offersResponse] = await Promise.all([
      RequestService.getRequest(requestId),
      OfferService.getOffersByRequest(requestId),
    ]);

    const offerList = offersResponse.data?.data ?? [];
    const nextEngineerProfiles = await fetchEngineerProfilesMap([
      ...offerList.map((offer: Offer) =>
        getOfferEngineerId(offer as Offer & { engineer_id?: number | string })
      ),
      requestResponse.data?.target_engineer_id,
    ]);

    return {
      request: requestResponse.data ?? null,
      offers: offersResponse.data,
      engineerProfiles: nextEngineerProfiles,
    };
  };

  useEffect(() => {
    if (!requestId) return;

    let isActive = true;

    const loadData = async () => {
      try {
        setLoading(true);
        setError(null);

        const data = await fetchRequestData();

        if (!isActive) return;

        setRequest(data.request);
        setOffers(data.offers);
        setEngineerProfiles(data.engineerProfiles);
      } catch (err: any) {
        if (!isActive) return;
        setError(err.message || 'Failed to load request');
      } finally {
        if (isActive) {
          setLoading(false);
        }
      }
    };

    loadData();

    return () => {
      isActive = false;
    };
  }, [requestId]);

  const reloadRequestData = async () => {
    const data = await fetchRequestData();
    setError(null);
    setRequest(data.request);
    setOffers(data.offers);
    setEngineerProfiles(data.engineerProfiles);
  };

  const handleOfferCreated = async () => {
    try {
      setShowCreateOfferModal(false);
      await reloadRequestData();
    } catch (err: any) {
      setError(err.message || 'Failed to reload request');
    }
  };

  const getPriorityColor = (priority: RequestPriority) => {
    switch (priority) {
      case 'critical':
        return 'text-red-400 bg-red-400/10';
      case 'high':
        return 'text-orange-400 bg-orange-400/10';
      case 'medium':
        return 'text-yellow-400 bg-yellow-400/10';
      case 'low':
        return 'text-green-400 bg-green-400/10';
      default:
        return 'text-white/40 bg-white/5';
    }
  };

  const getStatusColor = (status: RequestStatus) => {
    switch (status) {
      case 'pending':
        return 'text-yellow-400 bg-yellow-400/10';
      case 'active':
        return 'text-green-400 bg-green-400/10';
      case 'completed':
        return 'text-white/40 bg-white/5';
      case 'cancelled':
        return 'text-red-400 bg-red-400/10';
      case 'rejected':
        return 'text-red-400 bg-red-400/10';
      default:
        return 'text-white/40 bg-white/5';
    }
  };

  const getOfferStatusColor = (status: OfferStatus) => {
    switch (status) {
      case 'pending':
        return 'text-yellow-400 bg-yellow-400/10';
      case 'accepted':
        return 'text-green-400 bg-green-400/10';
      case 'rejected':
        return 'text-red-400 bg-red-400/10';
      case 'withdrawn':
        return 'text-white/40 bg-white/5';
      default:
        return 'text-white/40 bg-white/5';
    }
  };

  const handleAcceptOffer = async (offerId: string) => {
    try {
      setSelectedOffer(offerId);
      await OfferService.acceptOffer(offerId);
      const offersResponse = await OfferService.getOffersByRequest(requestId);
      setOffers(offersResponse.data);
    } catch (err) {
      console.error('Failed to accept offer:', err);
    } finally {
      setSelectedOffer(null);
    }
  };

  const handleRejectOffer = async (offerId: string) => {
    try {
      setSelectedOffer(offerId);
      await OfferService.rejectOffer(offerId);
      const offersResponse = await OfferService.getOffersByRequest(requestId);
      setOffers(offersResponse.data);
    } catch (err) {
      console.error('Failed to reject offer:', err);
    } finally {
      setSelectedOffer(null);
    }
  };

  const handleCompleteWork = async (data: CompleteWorkData) => {
    try {
      setCompleteWorkError('');
      await completeWorkMutation.mutateAsync({ id: requestId, data });
      setShowCompleteWorkModal(false);
      await reloadRequestData();
    } catch (err) {
      setCompleteWorkError(err instanceof Error ? err.message : 'Не удалось завершить работу');
    }
  };

  const isAvailabilityRequest = request?.request_source === 'availability_slot';
  const targetEngineerId = request?.target_engineer_id ? String(request.target_engineer_id) : '';
  const targetEngineerProfile = targetEngineerId ? engineerProfiles[targetEngineerId] : undefined;
  const targetEngineerName =
    `${targetEngineerProfile?.firstName ?? ''} ${targetEngineerProfile?.lastName ?? ''}`.trim() ||
    (targetEngineerId ? `Инженер #${targetEngineerId}` : 'Не указан');

  const canManageOffers =
    user &&
    ((user.role === 'customer' && request?.customer_id === user.id) || user.role === 'admin');

  const canCreateOffer =
    user &&
    user.role === 'engineer' &&
    request?.request_source !== 'availability_slot' &&
    (request?.status === 'pending' || !request?.status);

  const canCompleteWork =
    user &&
    user.role === 'engineer' &&
    request &&
    (request.status === 'active' || request.status === 'in_progress') &&
    ((
      request.request_source === 'availability_slot' &&
      request.target_engineer_id != null &&
      String(request.target_engineer_id) === String(user.id)
    ) ||
      offerItems.some((offer: Offer) => {
        const engineerId = getOfferEngineerId(offer as Offer & { engineer_id?: number | string });
        return offer.status === 'accepted' && String(engineerId) === String(user.id);
      }));

  const isCustomerWaitingForCompletion =
    user?.role === 'customer' &&
    request &&
    (request.status === 'active' || request.status === 'in_progress');

  const canCancelRequest =
    user?.role === 'customer' &&
    request &&
    String(user.id) === String(request.customer_id) &&
    (request.status === 'pending' || request.status === 'active');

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
      setRequestActionLoading(true);
      await RequestService.updateRequestStatus(requestId, 'cancelled');
      await reloadRequestData();
    } catch (err) {
      setRequestActionError(err instanceof Error ? err.message : 'Не удалось отменить заявку');
    } finally {
      setRequestActionLoading(false);
    }
  };

  if (loading) {
    return (
      <div className="bg-background-dark flex min-h-screen items-center justify-center">
        <div className="text-center">
          <div className="border-primary mx-auto h-8 w-8 animate-spin rounded-full border-4 border-t-transparent" />
          <p className="text-text-muted-dark mt-2">{t.requestDetail.loading}</p>
        </div>
      </div>
    );
  }

  if (error || !request) {
    return (
      <div className="bg-background-dark flex min-h-screen items-center justify-center">
        <div className="text-center">
          <h1 className="text-text-dark text-2xl font-bold">{t.requestDetail.requestNotFound}</h1>
          <p className="text-text-muted-dark mt-2">{t.requestDetail.requestNotFoundDesc}</p>
          <Link href="/requests">
            <Button className="mt-4">{t.requestDetail.backToRequests}</Button>
          </Link>
        </div>
      </div>
    );
  }

  const priorityLabel =
    t.requests.priorities[request.priority as keyof typeof t.requests.priorities] ??
    request.priority;
  const statusLabel =
    t.requests.statuses[request.status as keyof typeof t.requests.statuses] ?? request.status;
  const offerStatusLabel = (s: OfferStatus) =>
    t.offers.statuses[s as keyof typeof t.offers.statuses] ?? s;

  return (
    <PageTransition>
      <div className="bg-background-dark min-h-screen">
        <div className="container mx-auto px-4 py-8">
          <div className="mx-auto max-w-6xl">
            {/* Header */}
            <div className="mb-8">
              <div className="mb-4 flex items-center gap-4">
                <Link
                  href="/dashboard"
                  className="text-text-muted-dark hover:text-primary text-sm transition-colors"
                >
                  {t.requestDetail.backToDashboard}
                </Link>
                <span className="text-white/20">·</span>
                <Link
                  href="/requests"
                  className="text-text-muted-dark hover:text-primary text-sm transition-colors"
                >
                  {t.requestDetail.backToRequests}
                </Link>
              </div>
              <div className="flex items-start justify-between gap-4">
                <div>
                  <h1 className="text-text-dark text-3xl font-bold">{request.title}</h1>
                  <div className="mt-2 flex flex-wrap items-center gap-3">
                    <span
                      className={`rounded-full px-3 py-1 text-xs font-medium ${getPriorityColor(request.priority)}`}
                    >
                      {priorityLabel?.toUpperCase()}
                    </span>
                    <span
                      className={`rounded-full px-3 py-1 text-xs font-medium ${getStatusColor(request.status)}`}
                    >
                      {statusLabel?.toUpperCase()}
                    </span>
                  </div>
                </div>
                <div className="flex flex-wrap gap-2">
                  {canCreateOffer && (
                    <Button onClick={() => setShowCreateOfferModal(true)}>
                      {t.requestDetail.createOffer}
                    </Button>
                  )}
                  {canCompleteWork && (
                    <Button
                      onClick={() => setShowCompleteWorkModal(true)}
                      leftIcon={<span className="material-symbols-outlined text-sm">task_alt</span>}
                    >
                      Завершить работу
                    </Button>
                  )}
                  {canCancelRequest && (
                    <Button
                      variant="danger"
                      onClick={handleCancelRequest}
                      isLoading={requestActionLoading}
                      leftIcon={<span className="material-symbols-outlined text-sm">cancel</span>}
                    >
                      Отменить заявку
                    </Button>
                  )}
                </div>
              </div>
              {requestActionError && (
                <div className="mt-4 rounded-lg border border-red-400/20 bg-red-400/10 p-3 text-sm text-red-300">
                  {requestActionError}
                </div>
              )}
            </div>

            <div className="grid grid-cols-1 gap-8 lg:grid-cols-3">
              {/* Main content */}
              <div className="space-y-6 lg:col-span-2">
                {/* Description */}
                <div className="bg-surface-dark rounded-xl border border-white/10 p-6">
                  <h2 className="text-text-dark mb-4 text-xl font-semibold">
                    {t.requestDetail.description}
                  </h2>
                  <p className="text-text-muted-dark whitespace-pre-wrap">{request.description}</p>
                </div>

                {/* Attachments */}
                {request.attachments && request.attachments.length > 0 && (
                  <div className="bg-surface-dark rounded-xl border border-white/10 p-6">
                    <h2 className="text-text-dark mb-4 text-xl font-semibold">
                      {t.requestDetail.attachments} ({request.attachments.length})
                    </h2>
                    <RequestAttachments storagePaths={request.attachments} />
                  </div>
                )}

                {isAvailabilityRequest ? (
                  <div className="bg-surface-dark rounded-xl border border-white/10 p-6">
                    <h2 className="text-text-dark mb-4 text-xl font-semibold">
                      Инженер по выбранному окну
                    </h2>
                    <AvailabilityRequestEngineerCard
                      request={request}
                      engineer={targetEngineerProfile}
                    />
                  </div>
                ) : (
                  <div className="bg-surface-dark rounded-xl border border-white/10 p-6">
                    <h2 className="text-text-dark mb-4 text-xl font-semibold">
                      {t.requestDetail.offers} ({offers?.data?.length || 0})
                    </h2>

                    {offers?.data?.length === 0 ? (
                      <div className="py-8 text-center">
                        <div className="mb-4 text-4xl">💼</div>
                        <h3 className="text-text-dark mb-2 text-lg font-semibold">
                          {t.requestDetail.noOffersYet}
                        </h3>
                        <p className="text-text-muted-dark">{t.requestDetail.noOffersDesc}</p>
                      </div>
                    ) : (
                      <div className="space-y-4">
                      {offerItems.map((offer: Offer) => {
                        const engineerId = getOfferEngineerId(
                          offer as Offer & { engineer_id?: number | string }
                        );
                        const engineerProfile =
                          (engineerId ? engineerProfiles[engineerId] : undefined) ?? offer.engineer;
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
                          <div key={offer.id} className="rounded-lg border border-white/10 p-4">
                            <div className="flex items-start justify-between gap-4">
                              <div className="min-w-0 flex-1">
                                <div className="mb-3 flex flex-wrap items-center gap-3">
                                  <span
                                    className={`rounded-full px-2 py-0.5 text-xs font-medium ${getOfferStatusColor(offer.status)}`}
                                  >
                                    {offerStatusLabel(offer.status).toUpperCase()}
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

                                <div className="grid grid-cols-2 gap-3 text-sm md:grid-cols-4">
                                  <div>
                                    <p className="text-text-muted-dark mb-0.5 text-xs tracking-wider uppercase">
                                      {t.requestDetail.price}
                                    </p>
                                    <p className="text-text-dark font-medium">
                                      ₸{offer.price?.toLocaleString()}
                                    </p>
                                  </div>
                                  <div>
                                    <p className="text-text-muted-dark mb-0.5 text-xs tracking-wider uppercase">
                                      {t.requestDetail.duration}
                                    </p>
                                    <p className="text-text-dark font-medium">
                                      {offer.estimated_duration}ч
                                    </p>
                                  </div>
                                  <div>
                                    <p className="text-text-muted-dark mb-0.5 text-xs tracking-wider uppercase">
                                      {t.requestDetail.startDate}
                                    </p>
                                    <p className="text-text-dark font-medium">
                                      {offer.start_date
                                        ? new Date(offer.start_date).toLocaleDateString('ru-RU')
                                        : '-'}
                                    </p>
                                  </div>
                                  <div>
                                    <p className="text-text-muted-dark mb-0.5 text-xs tracking-wider uppercase">
                                      {t.requestDetail.submitted}
                                    </p>
                                    <p className="text-text-dark font-medium">
                                      {new Date(offer.created_at).toLocaleDateString('ru-RU')}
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
                                    isLoading={selectedOffer === offer.id.toString()}
                                  >
                                    {t.requestDetail.reject}
                                  </Button>
                                  <Button
                                    size="sm"
                                    onClick={() => handleAcceptOffer(String(offer.id))}
                                    isLoading={selectedOffer === offer.id.toString()}
                                  >
                                    {t.requestDetail.accept}
                                  </Button>
                                </div>
                              )}
                            </div>
                          </div>
                        );
                      })}
                      </div>
                    )}
                  </div>
                )}
              </div>

              {/* Sidebar */}
              <div className="space-y-6">
                <div className="bg-surface-dark rounded-xl border border-white/10 p-6">
                  <h3 className="text-text-dark mb-4 text-lg font-semibold">
                    {t.requestDetail.requestInfo}
                  </h3>
                  <div className="space-y-3 text-sm">
                    <div>
                      <p className="text-text-muted-dark mb-0.5 text-xs tracking-wider uppercase">
                        {t.requestDetail.machine}
                      </p>
                      <p className="text-text-dark">
                        {request.machine?.name || `ID: ${request.machine_id}`}
                      </p>
                      {request.machine?.model && (
                        <p className="text-text-muted-dark text-xs">{request.machine.model}</p>
                      )}
                    </div>
                    <div>
                      <p className="text-text-muted-dark mb-0.5 text-xs tracking-wider uppercase">
                        {t.requests.location}
                      </p>
                      <p className="text-text-dark">{request.location || t.requestDetail.notSet}</p>
                    </div>
                    <div>
                      <p className="text-text-muted-dark mb-0.5 text-xs tracking-wider uppercase">
                        {t.requests.budget}
                      </p>
                      <p className="text-text-dark">₸{request.budget?.toLocaleString()}</p>
                    </div>
                    <div>
                      <p className="text-text-muted-dark mb-0.5 text-xs tracking-wider uppercase">
                        {t.requests.deadline}
                      </p>
                      <p className="text-text-dark">
                        {request.deadline
                          ? new Date(request.deadline).toLocaleDateString('ru-RU')
                          : t.requestDetail.notSet}
                      </p>
                    </div>
                    <div>
                      <p className="text-text-muted-dark mb-0.5 text-xs tracking-wider uppercase">
                        {t.offerForm.customer}
                      </p>
                      <p className="text-text-dark">
                        {request.customer?.firstName} {request.customer?.lastName}
                      </p>
                    </div>
                    {isAvailabilityRequest && targetEngineerId && (
                      <div>
                        <p className="text-text-muted-dark mb-0.5 text-xs tracking-wider uppercase">
                          Назначенный инженер
                        </p>
                        <p className="text-text-dark">{targetEngineerName}</p>
                        {request.source_availability_slot_id && (
                          <p className="text-text-muted-dark text-xs">
                            Окно #{request.source_availability_slot_id}
                          </p>
                        )}
                      </div>
                    )}
                    <div>
                      <p className="text-text-muted-dark mb-0.5 text-xs tracking-wider uppercase">
                        {t.requestDetail.created}
                      </p>
                      <p className="text-text-dark">
                        {new Date(request.created_at).toLocaleDateString('ru-RU')}
                      </p>
                    </div>
                  </div>

                  {isCustomerWaitingForCompletion && (
                    <div className="mt-4 rounded-lg border border-info/20 bg-info/10 p-3 text-sm text-info">
                      Работа в процессе. Когда ремонт выполнен, назначенный инженер должен нажать
                      «Завершить работу», чтобы заявка ушла в историю ремонта.
                    </div>
                  )}
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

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
    </PageTransition>
  );
}
