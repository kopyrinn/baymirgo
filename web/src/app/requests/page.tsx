'use client';

import { useState } from 'react';
import { useAuth } from '@/contexts/AuthContext';
import { useLanguage } from '@/contexts/LanguageContext';
import { Layout } from '@/components/layout';
import RequestDetailsModal from '@/components/requests/RequestDetailsModal';
import {
  Card,
  CardHeader,
  CardContent,
  Button,
  Badge,
  Tabs,
  TabsList,
  TabsTrigger,
  TabsContent,
  Modal,
} from '@/components/ui';
import { CreateRequestForm } from '@/components/forms';
import {
  useRequestStats,
  useMyRequests,
  useRequests,
  useCreateRequest,
  useCreateRequestWithFiles,
  useOffersByRequest,
} from '@/hooks';
import { RepairRequest } from '@/types';

type RequestTab = 'all' | 'pending' | 'in_progress' | 'completed';

interface CreateRequestFormValues {
  title: string;
  description: string;
  priority: 'low' | 'medium' | 'high' | 'critical';
  machineId?: number;
  location: string;
  budget?: number;
  deadline?: string;
  attachments?: File[];
}

function formatOfferPrice(value?: number) {
  if (typeof value !== 'number') {
    return 'цена не указана';
  }

  return `₸${value.toLocaleString('ru-RU')}`;
}

function RequestOfferSummary({ request }: { request: RepairRequest }) {
  const { data: offersResponse, isLoading } = useOffersByRequest(String(request.id), 1, 20);
  const offers = offersResponse?.data ?? [];

  if (request.request_source === 'availability_slot') {
    const hasEngineerResponse = Boolean(request.engineer_response_at);
    const isAccepted = request.status === 'active' || request.status === 'in_progress';

    return (
      <div className="mt-3 flex flex-wrap gap-2">
        <Badge
          variant={isAccepted ? 'success' : hasEngineerResponse ? 'secondary' : 'warning'}
          size="sm"
          icon={<span className="material-symbols-outlined text-sm">event_available</span>}
        >
          Окно инженера
        </Badge>
        {request.target_engineer_id && (
          <Badge
            variant="info"
            size="sm"
            icon={<span className="material-symbols-outlined text-sm">engineering</span>}
          >
            Инженер #{request.target_engineer_id}
          </Badge>
        )}
        {isAccepted && (
          <Badge
            variant="success"
            size="sm"
            icon={<span className="material-symbols-outlined text-sm">check_circle</span>}
          >
            Принято: {formatOfferPrice(request.engineer_proposed_price)}
          </Badge>
        )}
      </div>
    );
  }

  if (isLoading) {
    return (
      <div className="mt-3">
        <Badge
          variant="secondary"
          size="sm"
          icon={<span className="material-symbols-outlined text-sm">sync</span>}
        >
          Проверяем предложения...
        </Badge>
      </div>
    );
  }

  if (offers.length === 0) {
    return null;
  }

  const acceptedOffer = offers.find(offer => offer.status === 'accepted');
  const pendingCount = offers.filter(offer => offer.status === 'pending').length;

  return (
    <div className="mt-3 flex flex-wrap gap-2">
      <Badge
        variant={acceptedOffer ? 'success' : 'info'}
        size="sm"
        icon={<span className="material-symbols-outlined text-sm">local_offer</span>}
      >
        Предложений: {offers.length}
      </Badge>
      {acceptedOffer ? (
        <Badge
          variant="success"
          size="sm"
          icon={<span className="material-symbols-outlined text-sm">check_circle</span>}
        >
          Принято: {formatOfferPrice(acceptedOffer.price)}
        </Badge>
      ) : (
        pendingCount > 0 && (
          <Badge
            variant="warning"
            size="sm"
            icon={<span className="material-symbols-outlined text-sm">schedule</span>}
          >
            Ожидают: {pendingCount}
          </Badge>
        )
      )}
    </div>
  );
}

export default function RequestsPage() {
  const { user } = useAuth();
  const { t } = useLanguage();
  const [showCreateModal, setShowCreateModal] = useState(false);
  const [selectedRequestId, setSelectedRequestId] = useState<number | null>(null);
  const [createError, setCreateError] = useState('');
  const [activeTab, setActiveTab] = useState<RequestTab>('all');
  const createRequestMutation = useCreateRequest();
  const createRequestWithFilesMutation = useCreateRequestWithFiles();

  // Use different hooks based on user role
  const isCustomer = user?.role === 'customer';
  const canCreateRequests = user?.role === 'customer' || user?.role === 'admin';
  const customerId = isCustomer ? user?.id : undefined;
  const requestStatsFilters = isCustomer && customerId ? { customerId } : undefined;
  const { data: stats, isLoading: statsLoading, error: statsError } = useRequestStats(
    requestStatsFilters,
    { enabled: Boolean(user) }
  );
  const myRequestsQuery = useMyRequests(customerId, 1, 10, undefined, {
    enabled: isCustomer && Boolean(customerId),
  });
  const allRequestsQuery = useRequests(1, 10, undefined, { enabled: Boolean(user) && !isCustomer });
  const {
    data: rawRequests,
    isLoading: requestsLoading,
    error: requestsError,
  } = isCustomer ? myRequestsQuery : allRequestsQuery;

  // Normalize: useMyRequests returns { items: [...] }, useRequests returns { data: [...] }
  const normalizedRawRequests = rawRequests as
    | { items?: RepairRequest[]; data?: RepairRequest[] }
    | undefined;
  const rawRequestItems: RepairRequest[] =
    normalizedRawRequests?.items ?? normalizedRawRequests?.data ?? [];
  const requestItems = isCustomer
    ? rawRequestItems.filter(request => String(request.customer_id) === String(customerId))
    : rawRequestItems;
  const requests = { items: requestItems };

  if (!user) {
    return (
      <div className="flex min-h-screen items-center justify-center">
        <div className="text-center">
          <h1 className="text-text-light dark:text-text-dark text-2xl font-bold">Access Denied</h1>
          <p className="text-text-muted-light dark:text-text-muted-dark mt-2">
            Please log in to access repair requests.
          </p>
        </div>
      </div>
    );
  }

  const breadcrumbs = [
    {
      label: t.common.home,
      href: '/dashboard',
      icon: <span className="material-symbols-outlined text-sm">home</span>,
    },
    { label: t.requests.title },
  ];

  const statusLabel = (s: string) => (t.requests.statuses as Record<string, string>)[s] ?? s;
  const priorityLabel = (p: string) => (t.requests.priorities as Record<string, string>)[p] ?? p;

  const getStatusColor = (status: string) => {
    switch (status) {
      case 'pending':
        return 'warning';
      case 'active':
      case 'in_progress':
        return 'info';
      case 'completed':
        return 'success';
      case 'cancelled':
        return 'error';
      case 'rejected':
        return 'error';
      default:
        return 'default';
    }
  };

  const isInWorkStatus = (status: string) => status === 'active' || status === 'in_progress';

  const getPriorityColor = (priority: string) => {
    switch (priority) {
      case 'critical':
        return 'error';
      case 'high':
        return 'warning';
      case 'medium':
        return 'info';
      case 'low':
        return 'default';
      default:
        return 'default';
    }
  };

  const handleCreateRequest = () => {
    setCreateError('');
    setShowCreateModal(true);
  };

  const handleCloseModal = () => {
    setCreateError('');
    setShowCreateModal(false);
  };

  const handleCreateSubmit = async (data: CreateRequestFormValues) => {
    if (!data.machineId) {
      console.error('Machine is required');
      return;
    }

    try {
      const requestData = {
        machine_id: data.machineId,
        title: data.title,
        description: data.description,
        priority: data.priority,
        location: data.location,
        budget: data.budget,
        deadline: data.deadline,
      };

      if (data.attachments && data.attachments.length > 0) {
        await createRequestWithFilesMutation.mutateAsync({
          data: requestData,
          files: data.attachments,
        });
      } else {
        await createRequestMutation.mutateAsync(requestData);
      }

      setShowCreateModal(false);
      // Show success message or redirect
    } catch (error) {
      console.error('Failed to create request:', error);
      setCreateError(error instanceof Error ? error.message : 'Не удалось создать заявку');
    }
  };

  return (
    <Layout
      title={isCustomer ? t.requests.myTitle : t.requests.title}
      breadcrumbs={breadcrumbs}
    >
      <div className="space-y-6">
        {/* Stats Cards */}
        <div className="grid grid-cols-2 gap-4 md:grid-cols-4">
          {[
            {
              key: 'all' as const,
              label: t.requests.total,
              count: statsLoading ? '...' : stats?.total || 0,
              icon: 'assignment',
              iconClass: 'text-primary bg-primary/10',
            },
            {
              key: 'in_progress' as const,
              label: t.requests.inProgress,
              count: statsLoading ? '...' : stats?.inProgress || 0,
              icon: 'engineering',
              iconClass: 'text-info bg-info/10',
            },
            {
              key: 'completed' as const,
              label: t.requests.completed,
              count: statsLoading ? '...' : stats?.completed || 0,
              icon: 'check_circle',
              iconClass: 'text-success bg-success/10',
            },
            {
              key: 'pending' as const,
              label: t.requests.pending,
              count: statsLoading ? '...' : stats?.pending || 0,
              icon: 'schedule',
              iconClass: 'text-warning bg-warning/10',
            },
          ].map(stat => {
            const isActive = activeTab === stat.key;

            return (
              <button
                key={stat.key}
                type="button"
                onClick={() => setActiveTab(prev => (prev === stat.key ? 'all' : stat.key))}
                className={`rounded-xl border p-5 text-left transition-all duration-200 ${
                  isActive
                    ? 'border-primary bg-primary/5 shadow-[0_0_0_1px_rgba(255,122,26,0.35)]'
                    : 'bg-surface-light border-border-light hover:border-primary/40 dark:bg-surface-dark dark:border-border-dark'
                }`}
              >
                <div className="flex items-center gap-3">
                  <div
                    className={`flex h-8 w-8 flex-shrink-0 items-center justify-center rounded-lg ${stat.iconClass}`}
                  >
                    <span className="material-symbols-outlined text-xl">{stat.icon}</span>
                  </div>
                  <div className="min-w-0">
                    <p className="truncate text-xs font-medium text-text-muted-light dark:text-text-muted-dark">
                      {stat.label}
                    </p>
                    <p className="mt-1 text-2xl font-bold text-text-light dark:text-text-dark">
                      {stat.count}
                    </p>
                  </div>
                </div>
              </button>
            );
          })}
        </div>

        {/* Error State */}
        {(statsError || requestsError) && (
          <Card>
            <CardContent className="p-6">
              <div className="text-center">
                <div className="bg-error/10 mx-auto mb-4 flex h-12 w-12 items-center justify-center rounded-lg">
                  <span className="material-symbols-outlined text-error">error</span>
                </div>
                <h3 className="text-text-light dark:text-text-dark mb-2 text-lg font-semibold">
                  Failed to Load Data
                </h3>
                <p className="text-text-muted-light dark:text-text-muted-dark mb-4">
                  {statsError?.message || requestsError?.message || 'Unable to fetch request data'}
                </p>
                <Badge variant="error">API Error</Badge>
              </div>
            </CardContent>
          </Card>
        )}

        {/* Requests List */}
        <Card>
          <CardHeader
            title={isCustomer ? t.requests.myTitle : t.requests.allRequests}
            action={
              canCreateRequests ? (
                <Button
                  leftIcon={<span className="material-symbols-outlined text-sm">add</span>}
                  onClick={handleCreateRequest}
                >
                  {t.requests.newRequest}
                </Button>
              ) : undefined
            }
          />
          <CardContent>
            <Tabs
              defaultValue="all"
              value={activeTab}
              onValueChange={value => setActiveTab(value as RequestTab)}
              className="w-full"
            >
              <TabsList>
                <TabsTrigger value="all">{t.requests.all}</TabsTrigger>
                <TabsTrigger value="pending">{t.requests.pending}</TabsTrigger>
                <TabsTrigger value="in_progress">{t.requests.inProgress}</TabsTrigger>
                <TabsTrigger value="completed">{t.requests.completed}</TabsTrigger>
              </TabsList>

              <TabsContent value="all" className="mt-6">
                {requestsLoading ? (
                  <div className="py-8 text-center">
                    <p className="text-text-muted-light dark:text-text-muted-dark">
                      {t.common.loading}
                    </p>
                  </div>
                ) : requestsError ? (
                  <div className="py-8 text-center">
                    <p className="text-error">{t.common.error}</p>
                  </div>
                ) : !requests?.items || requests.items.length === 0 ? (
                  <div className="py-8 text-center">
                    <div className="bg-primary/10 mx-auto mb-4 flex h-16 w-16 items-center justify-center rounded-full">
                      <span className="material-symbols-outlined text-primary text-2xl">build</span>
                    </div>
                    <h3 className="text-text-light dark:text-text-dark mb-2 text-lg font-semibold">
                      {t.requests.noRequests}
                    </h3>
                    <p className="text-text-muted-light dark:text-text-muted-dark mb-6">
                      {isCustomer ? t.requests.noRequestsDesc : t.requests.noRequestsDescEngineer}
                    </p>
                    {isCustomer && (
                      <Button onClick={handleCreateRequest}>{t.requests.createNew}</Button>
                    )}
                  </div>
                ) : (
                  <div className="space-y-4">
                    {requests.items.map(request => (
                      <div
                        key={request.id}
                        className="border-border-light dark:border-border-dark rounded-lg border p-4"
                      >
                        <div className="flex items-start justify-between">
                          <div className="flex-1">
                            <div className="mb-2 flex items-center gap-3">
                              <h4 className="text-text-light dark:text-text-dark font-semibold">
                                {request.title}
                              </h4>
                              <Badge variant={getStatusColor(request.status)}>
                                {statusLabel(request.status)}
                              </Badge>
                              <Badge variant={getPriorityColor(request.priority)}>
                                {priorityLabel(request.priority)}
                              </Badge>
                            </div>
                            <p className="text-text-muted-light dark:text-text-muted-dark mb-2 text-sm">
                              {t.requests.location}: {request.location}
                            </p>
                            <p className="text-text-light dark:text-text-dark mb-2 text-sm">
                              {request.description}
                            </p>
                            {isCustomer && <RequestOfferSummary request={request} />}
                            {request.budget && (
                              <p className="text-text-muted-light dark:text-text-muted-dark mb-2 text-sm">
                                {t.requests.budget}: ₸{request.budget}
                              </p>
                            )}
                            {request.deadline && (
                              <p className="text-text-muted-light dark:text-text-muted-dark text-sm">
                                {t.requests.deadline}:{' '}
                                {new Date(request.deadline).toLocaleDateString('ru-RU')}
                              </p>
                            )}
                          </div>
                          <div className="flex gap-2">
                            <Button
                              variant="outline"
                              size="sm"
                              onClick={() => setSelectedRequestId(request.id)}
                            >
                              {t.common.viewDetails}
                            </Button>
                          </div>
                        </div>
                      </div>
                    ))}
                  </div>
                )}
              </TabsContent>

              <TabsContent value="pending" className="mt-6">
                {requests?.items?.filter(r => r.status === 'pending').length === 0 ? (
                  <div className="py-8 text-center">
                    <p className="text-text-muted-light dark:text-text-muted-dark">
                      {t.requests.noRequests}
                    </p>
                  </div>
                ) : (
                  <div className="space-y-4">
                    {requests?.items
                      ?.filter(r => r.status === 'pending')
                      .map(request => (
                        <div
                          key={request.id}
                          className="border-border-light dark:border-border-dark rounded-lg border p-4"
                        >
                          <div className="flex items-start justify-between">
                            <div className="flex-1">
                              <div className="mb-2 flex items-center gap-3">
                                <h4 className="text-text-light dark:text-text-dark font-semibold">
                                  {request.title}
                                </h4>
                                <Badge variant={getPriorityColor(request.priority)}>
                                  {priorityLabel(request.priority)}
                                </Badge>
                              </div>
                              <p className="text-text-muted-light dark:text-text-muted-dark mb-2 text-sm">
                                {t.requests.location}: {request.location}
                              </p>
                              <p className="text-text-light dark:text-text-dark text-sm">
                                {request.description}
                              </p>
                              {isCustomer && <RequestOfferSummary request={request} />}
                            </div>
                            <div className="flex gap-2">
                              <Button
                                variant="outline"
                                size="sm"
                                onClick={() => setSelectedRequestId(request.id)}
                              >
                                {t.common.viewDetails}
                              </Button>
                            </div>
                          </div>
                        </div>
                      ))}
                  </div>
                )}
              </TabsContent>

              <TabsContent value="in_progress" className="mt-6">
                {requests?.items?.filter(r => isInWorkStatus(r.status)).length === 0 ? (
                  <div className="py-8 text-center">
                    <p className="text-text-muted-light dark:text-text-muted-dark">
                      {t.requests.noRequests}
                    </p>
                  </div>
                ) : (
                  <div className="space-y-4">
                    {requests?.items
                      ?.filter(r => isInWorkStatus(r.status))
                      .map(request => (
                        <div
                          key={request.id}
                          className="border-border-light dark:border-border-dark rounded-lg border p-4"
                        >
                          <div className="flex items-start justify-between">
                            <div className="flex-1">
                              <div className="mb-2 flex items-center gap-3">
                                <h4 className="text-text-light dark:text-text-dark font-semibold">
                                  {request.title}
                                </h4>
                                <Badge variant={getPriorityColor(request.priority)}>
                                  {priorityLabel(request.priority)}
                                </Badge>
                              </div>
                              <p className="text-text-muted-light dark:text-text-muted-dark mb-2 text-sm">
                                {t.requests.location}: {request.location}
                              </p>
                              <p className="text-text-light dark:text-text-dark text-sm">
                                {request.description}
                              </p>
                              {isCustomer && <RequestOfferSummary request={request} />}
                            </div>
                            <div className="flex gap-2">
                              <Button
                                variant="outline"
                                size="sm"
                                onClick={() => setSelectedRequestId(request.id)}
                              >
                                {t.common.viewDetails}
                              </Button>
                            </div>
                          </div>
                        </div>
                      ))}
                  </div>
                )}
              </TabsContent>

              <TabsContent value="completed" className="mt-6">
                {requests?.items?.filter(r => r.status === 'completed').length === 0 ? (
                  <div className="py-8 text-center">
                    <p className="text-text-muted-light dark:text-text-muted-dark">
                      {t.requests.noRequests}
                    </p>
                  </div>
                ) : (
                  <div className="space-y-4">
                    {requests?.items
                      ?.filter(r => r.status === 'completed')
                      .map(request => (
                        <div
                          key={request.id}
                          className="border-border-light dark:border-border-dark rounded-lg border p-4"
                        >
                          <div className="flex items-start justify-between">
                            <div className="flex-1">
                              <div className="mb-2 flex items-center gap-3">
                                <h4 className="text-text-light dark:text-text-dark font-semibold">
                                  {request.title}
                                </h4>
                                <Badge variant="success">{t.requests.statuses.completed}</Badge>
                              </div>
                              <p className="text-text-muted-light dark:text-text-muted-dark mb-2 text-sm">
                                {t.requests.location}: {request.location}
                              </p>
                              <p className="text-text-light dark:text-text-dark text-sm">
                                {request.description}
                              </p>
                              {isCustomer && <RequestOfferSummary request={request} />}
                            </div>
                            <div className="flex gap-2">
                              <Button
                                variant="outline"
                                size="sm"
                                onClick={() => setSelectedRequestId(request.id)}
                              >
                                {t.common.viewDetails}
                              </Button>
                            </div>
                          </div>
                        </div>
                      ))}
                  </div>
                )}
              </TabsContent>
            </Tabs>
          </CardContent>
        </Card>
      </div>

      {/* Create Request Modal */}
      <Modal
        isOpen={showCreateModal}
        onClose={handleCloseModal}
        title={t.requests.createNew}
        size="lg"
      >
        {createError && (
          <div className="mx-6 mt-6 rounded-lg border border-error/30 bg-error/10 px-4 py-3 text-sm text-error sm:mx-8">
            {createError}
          </div>
        )}
        <CreateRequestForm
          onSubmit={handleCreateSubmit}
          onCancel={handleCloseModal}
          isLoading={createRequestMutation.isPending || createRequestWithFilesMutation.isPending}
        />
      </Modal>

      <RequestDetailsModal
        isOpen={selectedRequestId !== null}
        requestId={selectedRequestId}
        onClose={() => setSelectedRequestId(null)}
      />
    </Layout>
  );
}
