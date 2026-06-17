'use client';

import { useDeferredValue, useMemo, useState } from 'react';
import { useAuth } from '@/contexts/AuthContext';
import { useLanguage } from '@/contexts/LanguageContext';
import { useRequests } from '@/hooks/useRequests';
import { Layout } from '@/components/layout';
import CreateOfferModal from '@/components/offers/CreateOfferModal';
import RequestDetailsModal from '@/components/requests/RequestDetailsModal';
import { RepairRequest, RequestStatus, RequestPriority } from '@/types';
import Button from '@/components/ui/Button';
import { MachineImage, Select } from '@/components/ui';

interface RequestFilters {
  status?: RequestStatus;
  priority?: RequestPriority;
  search?: string;
}

type RequestSortOrder = 'newest' | 'oldest';

export default function BrowseRequestsPage() {
  const { user } = useAuth();
  const { t } = useLanguage();
  const [filters, setFilters] = useState<RequestFilters>({ status: 'pending' });
  const [sortOrder, setSortOrder] = useState<RequestSortOrder>('newest');
  const [selectedRequestId, setSelectedRequestId] = useState<number | null>(null);
  const [selectedOfferRequestId, setSelectedOfferRequestId] = useState<number | null>(null);
  const deferredSearch = useDeferredValue(filters.search?.trim() ?? '');
  const requestFilters = useMemo(
    () => ({
      ...filters,
      requestSource: 'marketplace' as const,
      search: deferredSearch || undefined,
    }),
    [deferredSearch, filters]
  );

  const { data: requests, isLoading, isFetching, error } = useRequests(1, 20, requestFilters);
  const breadcrumbs = [
    {
      label: t.common.home,
      href: '/dashboard',
      icon: <span className="material-symbols-outlined text-sm">home</span>,
    },
    { label: t.browse.title },
  ];

  const handleFilterChange = (key: keyof RequestFilters, value: string) => {
    setFilters(prev => ({ ...prev, [key]: value === '' ? undefined : value }));
  };

  const getPriorityColor = (priority: RequestPriority) => {
    switch (priority) {
      case 'critical':
        return 'text-white bg-red-600 shadow-red-500/25';
      case 'high':
        return 'text-white bg-orange-500 shadow-orange-500/25';
      case 'medium':
        return 'text-white bg-yellow-500 shadow-yellow-500/25';
      case 'low':
        return 'text-white bg-green-500 shadow-green-500/25';
      default:
        return 'text-white bg-gray-500';
    }
  };

  const getStatusColor = (status: RequestStatus) => {
    switch (status) {
      case 'pending':
        return 'text-white bg-blue-500';
      case 'active':
        return 'text-white bg-green-500';
      case 'completed':
        return 'text-white bg-gray-500';
      case 'cancelled':
        return 'text-white bg-red-500';
      case 'rejected':
        return 'text-white bg-red-500';
      default:
        return 'text-white bg-gray-500';
    }
  };

  const priorityLabel = (p: string) =>
    t.requests.priorities[p as keyof typeof t.requests.priorities] ?? p;

  const statusLabel = (s: string) =>
    t.requests.statuses[s as keyof typeof t.requests.statuses] ?? s;

  const statusOptions = [
    { value: '', label: t.browse.allStatuses },
    { value: 'pending', label: statusLabel('pending') },
    { value: 'active', label: statusLabel('in_progress') },
    { value: 'completed', label: statusLabel('completed') },
    { value: 'cancelled', label: statusLabel('cancelled') },
    { value: 'rejected', label: statusLabel('rejected') },
  ];

  const priorityOptions = [
    { value: '', label: t.browse.allPriorities },
    { value: 'critical', label: priorityLabel('critical') },
    { value: 'high', label: priorityLabel('high') },
    { value: 'medium', label: priorityLabel('medium') },
    { value: 'low', label: priorityLabel('low') },
  ];

  const sortOptions = [
    { value: 'newest', label: t.browse.newestFirst },
    { value: 'oldest', label: t.browse.oldestFirst },
  ];

  const sortedRequests = useMemo(() => {
    const items = [...(requests?.data ?? [])];

    return items.sort((left, right) => {
      const leftDate = new Date(left.created_at).getTime();
      const rightDate = new Date(right.created_at).getTime();

      return sortOrder === 'newest' ? rightDate - leftDate : leftDate - rightDate;
    });
  }, [requests?.data, sortOrder]);

  if (user && user.role !== 'engineer' && user.role !== 'admin') {
    return (
      <div className="bg-background-dark flex min-h-screen items-center justify-center">
        <div className="text-center">
          <h1 className="text-text-dark text-2xl font-bold">{t.status.accessDenied}</h1>
          <p className="text-text-muted-dark mt-2">{t.browse.onlyEngineers}</p>
        </div>
      </div>
    );
  }

  const isInitialLoading = isLoading && !requests;

  if (isInitialLoading) {
    return (
      <div className="bg-background-dark flex min-h-screen items-center justify-center">
        <div className="text-center">
          <div className="border-primary mx-auto h-8 w-8 animate-spin rounded-full border-4 border-t-transparent" />
          <p className="text-text-muted-dark mt-2">{t.common.loading}</p>
        </div>
      </div>
    );
  }

  if (error) {
    return (
      <div className="bg-background-dark flex min-h-screen items-center justify-center">
        <div className="text-center">
          <h1 className="text-text-dark text-2xl font-bold">{t.common.error}</h1>
          <p className="text-text-muted-dark mt-2">{t.requests.noRequests}</p>
        </div>
      </div>
    );
  }

  return (
    <Layout title={t.browse.title} breadcrumbs={breadcrumbs}>
      <div className="space-y-8">
        {/* Header */}
        <div className="mb-8">
          <div className="mb-2 flex items-center gap-3">
            <span className="material-symbols-outlined text-primary text-2xl">engineering</span>
            <h1 className="text-text-dark text-3xl font-bold">{t.browse.title}</h1>
          </div>
          <p className="text-text-muted-dark">{t.browse.subtitle}</p>
          <div className="text-text-muted-dark mt-3 flex items-center gap-4 text-sm">
            <div className="flex items-center gap-1.5">
              <span className="material-symbols-outlined text-sm">info</span>
              <span>
                {t.browse.total}: {requests?.pagination?.total || requests?.data?.length || 0}
              </span>
            </div>
            {requests?.data && (
              <div className="flex items-center gap-1.5">
                <span className="material-symbols-outlined text-sm">filter_list</span>
                <span>
                  {t.browse.showing}: {sortedRequests.length} {t.browse.results}
                </span>
                {isFetching && (
                  <span className="border-primary inline-block h-4 w-4 animate-spin rounded-full border-2 border-t-transparent" />
                )}
              </div>
            )}
          </div>
        </div>

        {/* Filters */}
        <div className="bg-surface-dark mb-8 rounded-xl border border-white/10 p-6">
          <div className="mb-5 flex items-center gap-2">
            <span className="material-symbols-outlined text-text-muted-dark">tune</span>
            <h3 className="text-text-dark text-lg font-semibold">{t.browse.filters}</h3>
          </div>

          <div className="grid grid-cols-1 gap-4 md:grid-cols-2 xl:grid-cols-6">
            {/* Status */}
            <div>
              <label className="text-text-muted-dark mb-2 flex items-center gap-2 text-xs font-medium tracking-wider uppercase">
                <span className="material-symbols-outlined text-primary text-sm">flag</span>
                {t.browse.status}
              </label>
              <Select
                options={statusOptions}
                value={filters.status || ''}
                onValueChange={value => handleFilterChange('status', value)}
                placeholder={t.browse.allStatuses}
              />
            </div>

            {/* Priority */}
            <div>
              <label className="text-text-muted-dark mb-2 flex items-center gap-2 text-xs font-medium tracking-wider uppercase">
                <span className="material-symbols-outlined text-sm text-orange-400">
                  priority_high
                </span>
                {t.browse.priority}
              </label>
              <Select
                options={priorityOptions}
                value={filters.priority || ''}
                onValueChange={value => handleFilterChange('priority', value)}
                placeholder={t.browse.allPriorities}
              />
            </div>

            {/* Sort */}
            <div>
              <label className="text-text-muted-dark mb-2 flex items-center gap-2 text-xs font-medium tracking-wider uppercase">
                <span className="material-symbols-outlined text-sm text-cyan-400">swap_vert</span>
                {t.browse.sort}
              </label>
              <Select
                options={sortOptions}
                value={sortOrder}
                onValueChange={value => setSortOrder(value as RequestSortOrder)}
                placeholder={t.browse.newestFirst}
              />
            </div>

            {/* Search */}
            <div className="xl:col-span-2">
              <label className="text-text-muted-dark mb-2 flex items-center gap-2 text-xs font-medium tracking-wider uppercase">
                <span className="material-symbols-outlined text-sm text-green-400">search</span>
                {t.browse.search}
              </label>
              <div className="relative">
                <input
                  type="text"
                  value={filters.search || ''}
                  onChange={e => handleFilterChange('search', e.target.value)}
                  placeholder={t.browse.searchPlaceholder}
                  className="text-text-dark focus:border-primary w-full rounded-lg border border-white/10 bg-white/5 px-3 py-2.5 pl-9 text-sm placeholder-white/30 transition-colors focus:outline-none"
                />
                <span className="material-symbols-outlined absolute top-1/2 left-2.5 -translate-y-1/2 text-sm text-white/30">
                  search
                </span>
              </div>
            </div>

            {/* Reset */}
            <div className="flex items-end">
              <Button
                onClick={() => {
                  setFilters({ status: 'pending' });
                  setSortOrder('newest');
                }}
                variant="outline"
                className="flex w-full items-center justify-center gap-2"
              >
                <span className="material-symbols-outlined text-sm">refresh</span>
                {t.browse.resetFilters}
              </Button>
            </div>
          </div>
        </div>

        {/* Requests List */}
        <div className="space-y-6">
          {sortedRequests.length === 0 ? (
            <div className="bg-surface-dark rounded-xl border border-white/10 py-16 text-center">
              <div className="mb-4 text-6xl">🔍</div>
              <h3 className="text-text-dark mb-2 text-xl font-semibold">{t.browse.noFound}</h3>
              <p className="text-text-muted-dark">{t.browse.noFoundDesc}</p>
            </div>
          ) : (
            sortedRequests.map((request: RepairRequest) => (
              <div
                key={request.id}
                className="bg-surface-dark overflow-hidden rounded-xl border border-white/10 transition-all hover:border-white/20"
              >
                {/* Card header */}
                <div className="border-b border-white/10 px-6 py-4">
                  <div className="flex items-center justify-between gap-4">
                    <div className="flex min-w-0 items-center gap-3">
                      <span className="material-symbols-outlined text-primary flex-shrink-0">
                        build
                      </span>
                      <h3 className="text-text-dark truncate text-lg font-bold">{request.title}</h3>
                      <div className="flex flex-shrink-0 gap-2">
                        <span
                          className={`rounded-full px-2.5 py-0.5 text-xs font-semibold uppercase shadow-lg ${getPriorityColor(request.priority)}`}
                        >
                          {priorityLabel(request.priority)}
                        </span>
                        <span
                          className={`rounded-full px-2.5 py-0.5 text-xs font-semibold uppercase shadow-lg ${getStatusColor(request.status)}`}
                        >
                          {statusLabel(request.status)}
                        </span>
                      </div>
                    </div>
                    <span className="text-text-muted-dark flex-shrink-0 text-xs">
                      ID: #{request.id}
                    </span>
                  </div>
                </div>

                <div className="p-6">
                  {/* Description */}
                  <p className="text-text-muted-dark mb-6 text-sm leading-relaxed">
                    {request.description}
                  </p>

                  {/* Machine info */}
                  <div className="mb-6 rounded-lg bg-white/5 p-4">
                    <div className="mb-4 flex items-center gap-2">
                      <span className="material-symbols-outlined text-green-400">
                        precision_manufacturing
                      </span>
                      <h4 className="text-text-dark font-semibold">{t.browse.machineInfo}</h4>
                    </div>

                    {/* Machine photos */}
                    {request.machine?.attachments && request.machine.attachments.length > 0 && (
                      <div className="mb-4">
                        <p className="text-text-muted-dark mb-2 text-xs tracking-wider uppercase">
                          {t.browse.machinePhotos}
                        </p>
                        <div className="flex gap-2 overflow-x-auto pb-1">
                          {request.machine.attachments.slice(0, 4).map((attachment, index) => (
                            <div key={index} className="flex-shrink-0">
                              <MachineImage
                                storagePath={attachment}
                                alt={`${request.machine?.model} ${index + 1}`}
                                className="hover:border-primary h-20 w-20 cursor-pointer rounded-lg border border-white/10 object-cover transition-colors"
                              />
                            </div>
                          ))}
                          {request.machine.attachments.length > 4 && (
                            <div className="flex h-20 w-20 flex-shrink-0 items-center justify-center rounded-lg border border-white/10 bg-white/5">
                              <span className="text-text-muted-dark text-xs">
                                +{request.machine.attachments.length - 4}
                              </span>
                            </div>
                          )}
                        </div>
                      </div>
                    )}

                    <div className="grid grid-cols-2 gap-4 lg:grid-cols-4">
                      <div>
                        <p className="text-text-muted-dark mb-1 text-xs tracking-wider uppercase">
                          {t.machines.manufacturer}
                        </p>
                        <p className="text-text-dark font-semibold">
                          {request.machine?.manufacturer || '—'}
                        </p>
                      </div>
                      <div>
                        <p className="text-text-muted-dark mb-1 text-xs tracking-wider uppercase">
                          {t.machines.model}
                        </p>
                        <p className="text-text-dark font-semibold">
                          {request.machine?.model || '—'}
                        </p>
                      </div>
                      <div>
                        <p className="text-text-muted-dark mb-1 text-xs tracking-wider uppercase">
                          {t.machines.year}
                        </p>
                        <p className="text-text-dark font-semibold">
                          {request.machine?.year || '—'}
                        </p>
                      </div>
                      <div>
                        <p className="text-text-muted-dark mb-1 text-xs tracking-wider uppercase">
                          {t.machines.serialNumber}
                        </p>
                        <p className="text-text-dark font-mono text-sm font-semibold">
                          {request.machine?.serial_number || '—'}
                        </p>
                      </div>
                    </div>

                    {request.machine?.country && (
                      <div className="mt-3 flex items-center gap-2 border-t border-white/10 pt-3">
                        <span className="material-symbols-outlined text-primary text-sm">
                          public
                        </span>
                        <span className="text-text-muted-dark text-sm">{t.browse.madeIn}</span>
                        <span className="text-text-dark font-semibold">
                          {request.machine.country}
                        </span>
                      </div>
                    )}
                  </div>

                  {/* Location / Budget / Deadline */}
                  <div className="mb-6 grid grid-cols-1 gap-4 md:grid-cols-3">
                    <div className="flex items-start gap-3">
                      <div className="flex h-9 w-9 flex-shrink-0 items-center justify-center rounded-lg bg-blue-400/10">
                        <span className="material-symbols-outlined text-lg text-blue-400">
                          location_on
                        </span>
                      </div>
                      <div>
                        <p className="text-text-muted-dark mb-0.5 text-xs tracking-wider uppercase">
                          {t.requests.location}
                        </p>
                        <p className="text-text-dark text-sm font-semibold">{request.location}</p>
                      </div>
                    </div>
                    <div className="flex items-start gap-3">
                      <div className="flex h-9 w-9 flex-shrink-0 items-center justify-center rounded-lg bg-green-400/10">
                        <span className="material-symbols-outlined text-lg text-green-400">
                          payments
                        </span>
                      </div>
                      <div>
                        <p className="text-text-muted-dark mb-0.5 text-xs tracking-wider uppercase">
                          {t.requests.budget}
                        </p>
                        <p className="text-sm font-bold text-green-400">
                          {request.budget
                            ? `₸${request.budget.toLocaleString()}`
                            : t.requests.notSpecified}
                        </p>
                      </div>
                    </div>
                    <div className="flex items-start gap-3">
                      <div className="flex h-9 w-9 flex-shrink-0 items-center justify-center rounded-lg bg-orange-400/10">
                        <span className="material-symbols-outlined text-lg text-orange-400">
                          schedule
                        </span>
                      </div>
                      <div>
                        <p className="text-text-muted-dark mb-0.5 text-xs tracking-wider uppercase">
                          {t.requests.deadline}
                        </p>
                        <p className="text-text-dark text-sm font-semibold">
                          {request.deadline
                            ? new Date(request.deadline).toLocaleDateString('ru-RU', {
                                year: 'numeric',
                                month: 'short',
                                day: 'numeric',
                              })
                            : t.requests.notSet}
                        </p>
                      </div>
                    </div>
                  </div>

                  {/* Attachments badge */}
                  {request.attachments && request.attachments.length > 0 && (
                    <div className="bg-primary/10 mb-6 flex w-fit items-center gap-2 rounded-lg px-3 py-2">
                      <span className="material-symbols-outlined text-primary text-sm">
                        attach_file
                      </span>
                      <span className="text-primary text-sm font-medium">
                        {request.attachments.length} {t.browse.attachmentsAvailable}
                      </span>
                    </div>
                  )}

                  {/* Actions */}
                  <div className="flex items-center justify-between border-t border-white/10 pt-4">
                    <span className="text-text-muted-dark text-xs">
                      {t.browse.created}{' '}
                      {new Date(request.created_at).toLocaleDateString('ru-RU', {
                        year: 'numeric',
                        month: 'short',
                        day: 'numeric',
                        hour: '2-digit',
                        minute: '2-digit',
                      })}
                    </span>
                    <div className="flex gap-3">
                      <Button
                        variant="outline"
                        size="sm"
                        className="flex items-center gap-1.5"
                        onClick={() => setSelectedRequestId(request.id)}
                      >
                        <span className="material-symbols-outlined text-sm">visibility</span>
                        {t.common.viewDetails}
                      </Button>
                      {request.status === 'pending' || !request.status ? (
                        <Button
                          size="sm"
                          className="flex items-center gap-1.5"
                          onClick={() => setSelectedOfferRequestId(request.id)}
                        >
                          <span className="material-symbols-outlined text-sm">local_offer</span>
                          {t.browse.createOffer}
                        </Button>
                      ) : (
                        <Button size="sm" variant="outline" disabled>
                          Клиент отказался
                        </Button>
                      )}
                    </div>
                  </div>
                </div>
              </div>
            ))
          )}
        </div>

        {/* Pagination */}
        {requests?.pagination && requests.pagination.totalPages > 1 && (
          <div className="mt-8 flex justify-center gap-2">
            {Array.from({ length: requests.pagination.totalPages }, (_, i) => i + 1).map(
              pageNum => (
                <Button
                  key={pageNum}
                  variant={pageNum === requests.pagination.page ? 'primary' : 'outline'}
                  size="sm"
                >
                  {pageNum}
                </Button>
              )
            )}
          </div>
        )}
      </div>

      <RequestDetailsModal
        isOpen={selectedRequestId !== null}
        requestId={selectedRequestId}
        onClose={() => setSelectedRequestId(null)}
      />
      {selectedOfferRequestId !== null && (
        <CreateOfferModal
          isOpen={selectedOfferRequestId !== null}
          requestId={selectedOfferRequestId}
          onClose={() => setSelectedOfferRequestId(null)}
          onSuccess={() => setSelectedOfferRequestId(null)}
        />
      )}
    </Layout>
  );
}
