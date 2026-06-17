'use client';

import { useMemo, useRef, useState } from 'react';
import { Layout } from '@/components/layout';
import {
  Badge,
  Button,
  Card,
  CardContent,
  CardHeader,
  Input,
  Tabs,
  TabsContent,
  TabsList,
  TabsTrigger,
} from '@/components/ui';
import RequestDetailsModal from '@/components/requests/RequestDetailsModal';
import AvailabilityRequestDecisionModal from '@/components/availability/AvailabilityRequestDecisionModal';
import { useAuth } from '@/contexts/AuthContext';
import {
  useCreateEngineerAvailability,
  useDeleteEngineerAvailability,
  useMyEngineerAvailability,
  useUpdateEngineerAvailability,
} from '@/hooks/useEngineerAvailability';
import { useMachines } from '@/hooks/useMachines';
import { useRequests } from '@/hooks/useRequests';
import {
  ENGINEER_AVAILABILITY_SERVICE_OPTIONS,
  formatEngineerAvailabilityRange,
  getEngineerAvailabilityServiceLabel,
  getNextDateInputValue,
  getTodayDateInputValue,
  isEngineerAvailabilityPast,
} from '@/lib/engineer-availability';
import { Machine, RepairRequest, RequestStatus } from '@/types';

interface AvailabilityFormState {
  startDate: string;
  endDate: string;
  serviceTypes: string[];
  machineIds: string[];
  note: string;
}

type DecisionMode = Extract<RequestStatus, 'active' | 'cancelled' | 'rejected'>;
type AvailabilityTab = 'slots' | 'incoming';

function createInitialFormState(): AvailabilityFormState {
  return {
    startDate: getTodayDateInputValue(),
    endDate: getNextDateInputValue(2),
    serviceTypes: ['diagnostics'],
    machineIds: [],
    note: '',
  };
}

function formatAvailabilityMachine(machine: Machine) {
  return `${machine.manufacturer} ${machine.model} (${machine.year}) - ${machine.serial_number}`;
}

function formatMoney(value?: number) {
  if (value == null) {
    return 'Не указано';
  }

  return `₸${value.toLocaleString('ru-RU')}`;
}

function formatDate(value?: string) {
  if (!value) {
    return 'Не указано';
  }

  return new Date(value).toLocaleDateString('ru-RU');
}

export default function AvailabilityPage() {
  const { user } = useAuth();
  const { data: availabilitySlots = [], isLoading, error } = useMyEngineerAvailability();
  const { data: machinesData, isLoading: machinesLoading } = useMachines(1, 100, {
    archived: false,
    approval_status: 'approved',
  });
  const {
    data: incomingRequestsData,
    isLoading: isIncomingRequestsLoading,
    error: incomingRequestsError,
  } = useRequests(
    1,
    20,
    {
      targetEngineerId: user?.id,
      requestSource: 'availability_slot',
    },
    { enabled: Boolean(user?.id && user.role === 'engineer') }
  );
  const createAvailabilityMutation = useCreateEngineerAvailability();
  const updateAvailabilityMutation = useUpdateEngineerAvailability();
  const deleteAvailabilityMutation = useDeleteEngineerAvailability();
  const slotFormRef = useRef<HTMLDivElement | null>(null);

  const [formState, setFormState] = useState<AvailabilityFormState>(createInitialFormState);
  const [editingSlotId, setEditingSlotId] = useState<string | null>(null);
  const [selectedSlotId, setSelectedSlotId] = useState<string | null>(null);
  const [selectedRequestId, setSelectedRequestId] = useState<number | string | null>(null);
  const [selectedDecision, setSelectedDecision] = useState<{
    requestId: string;
    mode: DecisionMode;
  } | null>(null);
  const [activeTab, setActiveTab] = useState<AvailabilityTab>('slots');
  const [saveMessage, setSaveMessage] = useState('');
  const [saveError, setSaveError] = useState('');
  const [decisionMessage, setDecisionMessage] = useState('');

  const breadcrumbs = [
    {
      label: 'Главная',
      href: '/dashboard',
      icon: <span className="material-symbols-outlined text-sm">home</span>,
    },
    { label: 'Свободные даты' },
  ];

  const upcomingSlots = useMemo(
    () => availabilitySlots.filter(slot => !isEngineerAvailabilityPast(slot)),
    [availabilitySlots]
  );

  const slotById = useMemo(
    () =>
      Object.fromEntries(availabilitySlots.map(slot => [String(slot.id), slot])) as Record<
        string,
        (typeof availabilitySlots)[number]
      >,
    [availabilitySlots]
  );

  const uniqueServiceCount = useMemo(
    () => new Set(upcomingSlots.flatMap(slot => slot.serviceTypes)).size,
    [upcomingSlots]
  );

  const nearestSlot = upcomingSlots[0];
  const approvedMachines = machinesData?.items ?? [];
  const publishedDays = upcomingSlots.reduce((total, slot) => {
    const start = new Date(slot.startDate);
    const end = new Date(slot.endDate);
    const diffInDays = Math.max(
      1,
      Math.round((end.getTime() - start.getTime()) / (1000 * 60 * 60 * 24)) + 1
    );

    return total + diffInDays;
  }, 0);

  const incomingAvailabilityRequests = incomingRequestsData?.data ?? [];
  const isEditingSlot = editingSlotId !== null;
  const pendingIncomingRequestsCount = incomingAvailabilityRequests.filter(
    request => request.status === 'pending'
  ).length;
  const selectedDecisionRequest = selectedDecision
    ? (incomingAvailabilityRequests.find(
        request => String(request.id) === selectedDecision.requestId
      ) ?? null)
    : null;
  const selectedDecisionSlot =
    selectedDecisionRequest?.source_availability_slot_id != null
      ? slotById[String(selectedDecisionRequest.source_availability_slot_id)]
      : null;

  const getRequestStatusColor = (status?: string) => {
    switch (status) {
      case 'pending':
        return 'text-yellow-400 bg-yellow-400/10';
      case 'active':
      case 'in_progress':
        return 'text-green-400 bg-green-400/10';
      case 'completed':
        return 'text-white/50 bg-white/10';
      case 'cancelled':
      case 'rejected':
        return 'text-red-400 bg-red-400/10';
      default:
        return 'text-white/40 bg-white/5';
    }
  };

  const getAvailabilityDecisionLabel = (request: RepairRequest) => {
    switch (request.status) {
      case 'pending':
        return 'Ждёт вашего решения';
      case 'active':
        return 'Вы подтвердили условия';
      case 'completed':
        return 'Работа завершена';
      case 'cancelled':
        return 'Вы отказали';
      case 'rejected':
        return 'Не помещается в даты';
      case 'in_progress':
        return 'В работе';
      default:
        return request.status || 'Не указано';
    }
  };

  const getAvailabilityDecisionHint = (request: RepairRequest) => {
    switch (request.status) {
      case 'pending':
        return 'Клиент хочет работать с вами именно в пределах этого окна. Откройте модалку и отправьте ответ с вашими условиями по цене, срокам и комментарию.';
      case 'active':
        return 'Вы подтвердили заявку и отправили клиенту свои условия по работе.';
      case 'cancelled':
        return 'Вы отказали по этой заявке.';
      case 'rejected':
        return 'Вы отметили, что задача не помещается в выбранное окно.';
      case 'completed':
        return 'Работа по этому запросу уже завершена.';
      default:
        return '';
    }
  };

  const setField = (field: keyof AvailabilityFormState, value: string) => {
    setSaveError('');
    setSaveMessage('');
    setFormState(current => ({
      ...current,
      [field]: value,
    }));
  };

  const toggleServiceType = (value: string) => {
    setSaveError('');
    setSaveMessage('');
    setFormState(current => {
      const serviceTypes = current.serviceTypes.includes(value)
        ? current.serviceTypes.filter(serviceType => serviceType !== value)
        : [...current.serviceTypes, value];

      return {
        ...current,
        serviceTypes,
      };
    });
  };

  const toggleMachine = (machineId: string) => {
    setSaveError('');
    setSaveMessage('');
    setFormState(current => {
      const machineIds = current.machineIds.includes(machineId)
        ? current.machineIds.filter(id => id !== machineId)
        : [...current.machineIds, machineId];

      return {
        ...current,
        machineIds,
      };
    });
  };

  const resetForm = () => {
    setSaveError('');
    setSaveMessage('');
    setEditingSlotId(null);
    setFormState(createInitialFormState());
  };

  const handleCreateSlot = async () => {
    if (formState.serviceTypes.length === 0) {
      setSaveError('Выберите хотя бы один вид услуг.');
      return;
    }

    if (formState.machineIds.length === 0) {
      setSaveError('Выберите хотя бы одно оборудование из базы, с которым вы готовы работать.');
      return;
    }

    if (formState.endDate < formState.startDate) {
      setSaveError('Дата окончания не может быть раньше даты начала.');
      return;
    }

    const payload = {
      startDate: formState.startDate,
      endDate: formState.endDate,
      serviceTypes: formState.serviceTypes,
      machineIds: formState.machineIds,
      note: formState.note,
    };

    try {
      if (editingSlotId) {
        await updateAvailabilityMutation.mutateAsync({
          slotId: editingSlotId,
          data: payload,
        });
      } else {
        await createAvailabilityMutation.mutateAsync(payload);
      }

      setSaveError('');
      if (editingSlotId) {
        setSaveMessage(
          '\u0421\u0432\u043e\u0431\u043e\u0434\u043d\u043e\u0435 \u043e\u043a\u043d\u043e \u043e\u0431\u043d\u043e\u0432\u043b\u0435\u043d\u043e. \u0417\u0430\u043a\u0430\u0437\u0447\u0438\u043a\u0438 \u0443\u0432\u0438\u0434\u044f\u0442 \u0430\u043a\u0442\u0443\u0430\u043b\u044c\u043d\u044b\u0435 \u0434\u0430\u0442\u044b \u0438 \u0443\u0441\u043b\u0443\u0433\u0438.'
        );
        resetForm();
        return;
      }
      setSaveMessage(
        'Свободные даты опубликованы. Заказчики увидят эти окна в вашем публичном профиле.'
      );
      resetForm();
    } catch (mutationError) {
      setSaveMessage('');
      if (!(mutationError instanceof Error) && editingSlotId) {
        setSaveError('\u041d\u0435 \u0443\u0434\u0430\u043b\u043e\u0441\u044c \u043e\u0431\u043d\u043e\u0432\u0438\u0442\u044c \u0441\u0432\u043e\u0431\u043e\u0434\u043d\u044b\u0439 \u0441\u043b\u043e\u0442.');
        return;
      }
      setSaveError(
        mutationError instanceof Error
          ? mutationError.message
          : 'Не удалось сохранить свободные даты.'
      );
    }
  };

  const handleDeleteSlot = async (slotId: string) => {
    try {
      setSelectedSlotId(slotId);
      await deleteAvailabilityMutation.mutateAsync(slotId);
    } catch (mutationError) {
      setSaveMessage('');
      setSaveError(
        mutationError instanceof Error ? mutationError.message : 'Не удалось удалить слот.'
      );
    } finally {
      setSelectedSlotId(null);
    }
  };

  const handleStartEditSlot = (slot: (typeof availabilitySlots)[number]) => {
    setActiveTab('slots');
    setEditingSlotId(String(slot.id));
    setSaveError('');
    setSaveMessage('');
    setFormState({
      startDate: slot.startDate,
      endDate: slot.endDate,
      serviceTypes: [...slot.serviceTypes],
      machineIds: [...slot.machineIds],
      note: slot.note ?? '',
    });

    requestAnimationFrame(() => {
      slotFormRef.current?.scrollIntoView({ behavior: 'smooth', block: 'start' });
    });
  };

  const renderIncomingAvailabilityRequests = () => {
    if (isIncomingRequestsLoading) {
      return (
        <div className="py-8 text-center">
          <div className="border-primary mx-auto h-6 w-6 animate-spin rounded-full border-4 border-t-transparent" />
          <p className="text-text-muted-dark mt-3 text-sm">
            Загружаем заявки по вашим свободным датам...
          </p>
        </div>
      );
    }

    if (incomingRequestsError) {
      return (
        <div className="rounded-xl border border-red-500/20 bg-red-500/10 px-4 py-3 text-sm text-red-200">
          {incomingRequestsError instanceof Error
            ? incomingRequestsError.message
            : 'Не удалось загрузить заявки по свободным датам.'}
        </div>
      );
    }

    if (incomingAvailabilityRequests.length === 0) {
      return (
        <div className="rounded-xl border border-white/10 bg-white/5 px-4 py-5 text-sm text-white/60">
          Пока сюда не поступали заявки от клиентов по вашим опубликованным окнам.
        </div>
      );
    }

    return (
      <div className="space-y-4">
        {incomingAvailabilityRequests.map((request: RepairRequest) => {
          const linkedSlot =
            request.source_availability_slot_id != null
              ? slotById[String(request.source_availability_slot_id)]
              : undefined;
          const decisionHint = getAvailabilityDecisionHint(request);

          return (
            <div
              key={`availability-request-${request.id}`}
              className="rounded-xl border border-white/10 bg-white/[0.03] p-5"
            >
              <div className="flex items-start justify-between gap-4">
                <div className="min-w-0 flex-1">
                  <div className="mb-3 flex flex-wrap items-center gap-2">
                    <h3 className="text-text-dark text-lg font-semibold">{request.title}</h3>
                    <span
                      className={`rounded-full px-2.5 py-1 text-xs font-semibold ${getRequestStatusColor(request.status)}`}
                    >
                      {getAvailabilityDecisionLabel(request)}
                    </span>
                    <span className="bg-primary/10 text-primary rounded-full px-2.5 py-1 text-xs font-semibold">
                      По свободной дате
                    </span>
                  </div>

                  <p className="text-text-muted-dark mb-4 text-sm leading-6">
                    {request.description}
                  </p>

                  <div className="grid grid-cols-2 gap-4 text-sm md:grid-cols-4">
                    <div>
                      <p className="text-text-muted-dark mb-1 text-xs tracking-wider uppercase">
                        Клиент
                      </p>
                      <p className="text-text-dark font-medium">
                        {request.customer?.firstName ||
                          request.customer?.email ||
                          `#${request.customer_id}`}
                      </p>
                    </div>
                    <div>
                      <p className="text-text-muted-dark mb-1 text-xs tracking-wider uppercase">
                        Местоположение
                      </p>
                      <p className="text-text-dark font-medium">
                        {request.location || 'Не указано'}
                      </p>
                    </div>
                    <div>
                      <p className="text-text-muted-dark mb-1 text-xs tracking-wider uppercase">
                        Бюджет клиента
                      </p>
                      <p className="text-text-dark font-medium">{formatMoney(request.budget)}</p>
                    </div>
                    <div>
                      <p className="text-text-muted-dark mb-1 text-xs tracking-wider uppercase">
                        Срок клиента
                      </p>
                      <p className="text-text-dark font-medium">{formatDate(request.deadline)}</p>
                    </div>
                  </div>

                  {linkedSlot && (
                    <div className="mt-4 rounded-xl border border-white/10 bg-white/5 px-4 py-3">
                      <p className="text-text-muted-dark mb-1 text-xs tracking-wider uppercase">
                        Привязано к вашему окну
                      </p>
                      <p className="text-text-dark text-sm font-semibold">
                        {formatEngineerAvailabilityRange(linkedSlot.startDate, linkedSlot.endDate)}
                      </p>
                      <div className="mt-2 flex flex-wrap gap-2">
                        {linkedSlot.serviceTypes.map(serviceType => (
                          <span
                            key={`${request.id}-${serviceType}`}
                            className="border-primary/30 bg-primary/10 text-primary rounded-full border px-2.5 py-1 text-xs font-semibold"
                          >
                            {getEngineerAvailabilityServiceLabel(serviceType)}
                          </span>
                        ))}
                      </div>
                      {linkedSlot.machines.length > 0 && (
                        <div className="mt-3 flex flex-wrap gap-2">
                          {linkedSlot.machines.map(machine => (
                            <span
                              key={`${request.id}-linked-machine-${machine.id}`}
                              className="rounded-full border border-white/10 bg-white/5 px-2.5 py-1 text-xs font-medium text-text-dark"
                            >
                              {formatAvailabilityMachine(machine)}
                            </span>
                          ))}
                        </div>
                      )}
                    </div>
                  )}

                  {decisionHint && (
                    <p className="text-text-muted-dark mt-4 text-sm leading-6">{decisionHint}</p>
                  )}

                  {(request.engineer_response_message ||
                    request.engineer_proposed_price != null ||
                    request.engineer_estimated_duration_hours != null ||
                    request.engineer_proposed_start_date) && (
                    <div className="border-primary/20 bg-primary/10 mt-4 rounded-xl border px-4 py-4">
                      <p className="text-primary text-xs font-semibold tracking-wider uppercase">
                        Ваш ответ клиенту
                      </p>
                      {request.engineer_response_message && (
                        <p className="text-text-dark mt-3 text-sm leading-6 whitespace-pre-line">
                          {request.engineer_response_message}
                        </p>
                      )}
                      <div className="mt-4 grid grid-cols-1 gap-3 text-sm md:grid-cols-3">
                        <div>
                          <p className="text-text-muted-dark mb-1 text-xs tracking-wider uppercase">
                            Ваш ценник
                          </p>
                          <p className="text-text-dark font-semibold">
                            {formatMoney(request.engineer_proposed_price)}
                          </p>
                        </div>
                        <div>
                          <p className="text-text-muted-dark mb-1 text-xs tracking-wider uppercase">
                            Ваш срок
                          </p>
                          <p className="text-text-dark font-semibold">
                            {request.engineer_estimated_duration_hours != null
                              ? `${request.engineer_estimated_duration_hours} ч`
                              : 'Не указано'}
                          </p>
                        </div>
                        <div>
                          <p className="text-text-muted-dark mb-1 text-xs tracking-wider uppercase">
                            Предлагаемый старт
                          </p>
                          <p className="text-text-dark font-semibold">
                            {formatDate(request.engineer_proposed_start_date)}
                          </p>
                        </div>
                      </div>
                    </div>
                  )}

                </div>

                <div className="flex flex-shrink-0 flex-col gap-2">
                  <Button
                    variant="outline"
                    size="sm"
                    onClick={() => setSelectedRequestId(request.id)}
                  >
                    Подробнее
                  </Button>

                  {request.status === 'active' && (
                    <>
                      <Button
                        size="sm"
                        onClick={() =>
                          setSelectedDecision({
                            requestId: String(request.id),
                            mode: 'active',
                          })
                        }
                      >
                        {'\u0418\u0437\u043c\u0435\u043d\u0438\u0442\u044c \u0443\u0441\u043b\u043e\u0432\u0438\u044f'}
                      </Button>
                      <Button
                        variant="danger"
                        size="sm"
                        onClick={() =>
                          setSelectedDecision({
                            requestId: String(request.id),
                            mode: 'cancelled',
                          })
                        }
                      >
                        {'\u041e\u0442\u043a\u0430\u0437\u0430\u0442\u044c\u0441\u044f'}
                      </Button>
                    </>
                  )}

                  {request.status === 'pending' && (
                    <>
                      <Button
                        size="sm"
                        onClick={() =>
                          setSelectedDecision({
                            requestId: String(request.id),
                            mode: 'active',
                          })
                        }
                      >
                        Принять
                      </Button>
                      <Button
                        variant="outline"
                        size="sm"
                        onClick={() =>
                          setSelectedDecision({
                            requestId: String(request.id),
                            mode: 'rejected',
                          })
                        }
                      >
                        Не помещается
                      </Button>
                      <Button
                        variant="danger"
                        size="sm"
                        onClick={() =>
                          setSelectedDecision({
                            requestId: String(request.id),
                            mode: 'cancelled',
                          })
                        }
                      >
                        Отказать
                      </Button>
                    </>
                  )}
                </div>
              </div>
            </div>
          );
        })}
      </div>
    );
  };

  const renderMyAvailabilityTab = () => (
    <>
      <Card>
        <CardHeader
          title="Мои свободные даты"
          subtitle="Здесь вы публикуете свои свободные окна. Клиент привязывается именно к этому окну, пишет, что хочет сделать в пределах дат, а вы принимаете решение и отправляете свои условия по цене и срокам."
          action={
            <Badge variant="primary">
              {upcomingSlots.length > 0 ? `${upcomingSlots.length} активных окон` : 'Пока пусто'}
            </Badge>
          }
        />
        <CardContent className="grid gap-4 md:grid-cols-4">
          <div className="rounded-xl border border-white/10 bg-white/5 p-4">
            <p className="text-text-muted-dark text-xs tracking-[0.18em] uppercase">
              Опубликовано окон
            </p>
            <p className="text-text-dark mt-2 text-3xl font-bold">{availabilitySlots.length}</p>
          </div>
          <div className="rounded-xl border border-white/10 bg-white/5 p-4">
            <p className="text-text-muted-dark text-xs tracking-[0.18em] uppercase">
              Ближайшее окно
            </p>
            <p className="text-text-dark mt-2 text-base font-semibold">
              {nearestSlot
                ? formatEngineerAvailabilityRange(nearestSlot.startDate, nearestSlot.endDate)
                : 'Не опубликовано'}
            </p>
          </div>
          <div className="rounded-xl border border-white/10 bg-white/5 p-4">
            <p className="text-text-muted-dark text-xs tracking-[0.18em] uppercase">
              Видов услуг
            </p>
            <p className="text-text-dark mt-2 text-3xl font-bold">{uniqueServiceCount}</p>
          </div>
          <div className="rounded-xl border border-white/10 bg-white/5 p-4">
            <p className="text-text-muted-dark text-xs tracking-[0.18em] uppercase">
              Дней доступности
            </p>
            <p className="text-text-dark mt-2 text-3xl font-bold">{publishedDays}</p>
          </div>
        </CardContent>
      </Card>

      <div ref={slotFormRef}>
        <Card>
          <CardHeader
            title={isEditingSlot ? 'Редактировать опубликованное окно' : 'Добавить свободное окно'}
            subtitle={
              isEditingSlot
                ? 'Измените диапазон дат, услуги или комментарий. После сохранения заказчики увидят обновлённые условия по этому окну.'
                : 'Укажите диапазон дат и отметьте, что именно готовы делать: диагностику, ремонт, восстановление, калибровку, пуско-наладку и другие работы.'
            }
          />
          <CardContent className="space-y-5">
            {saveError && (
              <div className="rounded-xl border border-red-500/30 bg-red-500/10 px-4 py-3 text-sm text-red-200">
                {saveError}
              </div>
            )}

            {saveMessage && (
              <div className="rounded-xl border border-emerald-500/30 bg-emerald-500/10 px-4 py-3 text-sm text-emerald-200">
                {saveMessage}
              </div>
            )}

            {isEditingSlot && (
              <div className="rounded-xl border border-primary/30 bg-primary/10 px-4 py-3 text-sm text-primary">
                {'\u0420\u0435\u0436\u0438\u043c \u0440\u0435\u0434\u0430\u043a\u0442\u0438\u0440\u043e\u0432\u0430\u043d\u0438\u044f \u043e\u043a\u043d\u0430. \u0418\u0437\u043c\u0435\u043d\u0438\u0442\u0435 \u0434\u0430\u0442\u044b, \u0443\u0441\u043b\u0443\u0433\u0438 \u0438\u043b\u0438 \u043a\u043e\u043c\u043c\u0435\u043d\u0442\u0430\u0440\u0438\u0439, \u0430 \u043f\u043e\u0442\u043e\u043c \u0441\u043e\u0445\u0440\u0430\u043d\u0438\u0442\u0435 \u0438\u0437\u043c\u0435\u043d\u0435\u043d\u0438\u044f.'}
              </div>
            )}

            <div className="grid gap-4 md:grid-cols-2">
              <Input
                label="Дата начала"
                type="date"
                value={formState.startDate}
                onChange={event => setField('startDate', event.target.value)}
              />
              <Input
                label="Дата окончания"
                type="date"
                value={formState.endDate}
                onChange={event => setField('endDate', event.target.value)}
              />
            </div>

            <div>
              <p className="text-text-dark mb-3 text-sm font-semibold">Виды услуг</p>
              <div className="grid gap-3 md:grid-cols-2">
                {ENGINEER_AVAILABILITY_SERVICE_OPTIONS.map(option => {
                  const isSelected = formState.serviceTypes.includes(option.value);

                  return (
                    <button
                      key={option.value}
                      type="button"
                      onClick={() => toggleServiceType(option.value)}
                      className={`rounded-xl border p-4 text-left transition-all ${
                        isSelected
                          ? 'border-primary bg-primary/10 shadow-[0_0_0_1px_rgba(255,122,26,0.35)]'
                          : 'border-white/10 bg-white/5 hover:border-white/20'
                      }`}
                    >
                      <div className="flex items-start justify-between gap-3">
                        <div>
                          <p className="text-text-dark text-sm font-semibold">{option.label}</p>
                          <p className="text-text-muted-dark mt-1 text-sm">{option.description}</p>
                        </div>
                        <span
                          className={`material-symbols-outlined text-lg ${
                            isSelected ? 'text-primary' : 'text-white/30'
                          }`}
                        >
                          {isSelected ? 'check_circle' : 'radio_button_unchecked'}
                        </span>
                      </div>
                    </button>
                  );
                })}
              </div>
            </div>

            <div>
              <p className="text-text-dark mb-3 text-sm font-semibold">
                Оборудование из базы <span className="text-primary">*</span>
              </p>
              {machinesLoading ? (
                <div className="rounded-xl border border-white/10 bg-white/5 px-4 py-3 text-sm text-text-muted-dark">
                  Загружаем оборудование...
                </div>
              ) : approvedMachines.length === 0 ? (
                <div className="rounded-xl border border-yellow-500/30 bg-yellow-500/10 px-4 py-3 text-sm text-yellow-100">
                  В базе пока нет подтвержденного оборудования. Добавьте оборудование и дождитесь
                  модерации.
                </div>
              ) : (
                <div className="grid gap-3 md:grid-cols-2">
                  {approvedMachines.map(machine => {
                    const machineId = String(machine.id);
                    const isSelected = formState.machineIds.includes(machineId);

                    return (
                      <button
                        key={machine.id}
                        type="button"
                        onClick={() => toggleMachine(machineId)}
                        className={`rounded-xl border p-4 text-left transition-all ${
                          isSelected
                            ? 'border-primary bg-primary/10 shadow-[0_0_0_1px_rgba(255,122,26,0.35)]'
                            : 'border-white/10 bg-white/5 hover:border-white/20'
                        }`}
                      >
                        <div className="flex items-start justify-between gap-3">
                          <div className="min-w-0">
                            <p className="truncate text-sm font-semibold text-text-dark">
                              {formatAvailabilityMachine(machine)}
                            </p>
                            <p className="mt-1 text-xs text-text-muted-dark">
                              {machine.country}
                            </p>
                          </div>
                          <span
                            className={`material-symbols-outlined text-lg ${
                              isSelected ? 'text-primary' : 'text-white/30'
                            }`}
                          >
                            {isSelected ? 'check_circle' : 'radio_button_unchecked'}
                          </span>
                        </div>
                      </button>
                    );
                  })}
                </div>
              )}
            </div>

            <div>
              <label className="text-text-dark mb-2 block text-sm font-semibold">
                Комментарий для заказчика
              </label>
              <textarea
                rows={4}
                value={formState.note}
                onChange={event => setField('note', event.target.value)}
                placeholder="Например: свободен на короткую диагностику по ЧПУ, готов на срочный выезд или восстановление после аварии."
                className="text-text-dark focus:ring-primary w-full rounded-lg border border-white/10 bg-white/5 px-3 py-3 text-sm placeholder:text-white/30 focus:border-transparent focus:ring-2 focus:outline-none"
              />
            </div>

            <div className="flex flex-wrap gap-3">
              <Button
                onClick={handleCreateSlot}
                isLoading={
                  isEditingSlot
                    ? updateAvailabilityMutation.isPending
                    : createAvailabilityMutation.isPending
                }
                leftIcon={
                  <span className="material-symbols-outlined text-sm">
                    {isEditingSlot ? 'edit_calendar' : 'event_available'}
                  </span>
                }
              >
                {isEditingSlot ? 'Сохранить изменения' : 'Опубликовать свободные даты'}
              </Button>
              <Button variant="outline" onClick={resetForm}>
                {isEditingSlot ? 'Отменить редактирование' : 'Сбросить форму'}
              </Button>
            </div>
          </CardContent>
        </Card>
      </div>

      <Card>
        <CardHeader
          title="Мои опубликованные окна"
          subtitle="Старые слоты можно убирать, а актуальные окна будут видны заказчикам в вашем профиле."
        />
        <CardContent className="space-y-4">
          {isLoading ? (
            <div className="py-10 text-center">
              <div className="border-primary mx-auto h-8 w-8 animate-spin rounded-full border-4 border-t-transparent" />
              <p className="text-text-muted-dark mt-3 text-sm">Загружаем свободные даты...</p>
            </div>
          ) : error ? (
            <div className="rounded-xl border border-red-500/30 bg-red-500/10 px-4 py-3 text-sm text-red-200">
              {error instanceof Error ? error.message : 'Не удалось загрузить свободные даты.'}
            </div>
          ) : availabilitySlots.length === 0 ? (
            <div className="rounded-xl border border-white/10 bg-white/5 px-6 py-12 text-center">
              <div className="bg-primary/10 mx-auto mb-4 flex h-16 w-16 items-center justify-center rounded-full">
                <span className="material-symbols-outlined text-primary text-3xl">
                  calendar_month
                </span>
              </div>
              <h3 className="text-text-dark text-xl font-semibold">Свободных дат пока нет</h3>
              <p className="text-text-muted-dark mx-auto mt-2 max-w-2xl text-sm">
                Добавьте несколько окон доступности и отметьте услуги, которые готовы выполнять.
                Это будет работать как ваше публичное предложение для заказчиков.
              </p>
            </div>
          ) : (
            availabilitySlots.map(slot => {
              const isPast = isEngineerAvailabilityPast(slot);

              return (
                <div
                  key={slot.id}
                  className={`rounded-xl border p-5 ${
                    isPast
                      ? 'border-white/10 bg-white/[0.03] opacity-70'
                      : 'border-white/10 bg-white/5'
                  }`}
                >
                  <div className="flex flex-col gap-4 lg:flex-row lg:items-start lg:justify-between">
                    <div className="space-y-3">
                      <div className="flex flex-wrap items-center gap-3">
                        <h3 className="text-text-dark text-lg font-semibold">
                          {formatEngineerAvailabilityRange(slot.startDate, slot.endDate)}
                        </h3>
                        <Badge variant={isPast ? 'default' : 'primary'}>
                          {isPast ? 'Прошедший слот' : 'Доступно для заказчиков'}
                        </Badge>
                      </div>

                      <div className="flex flex-wrap gap-2">
                        {slot.serviceTypes.map(serviceType => (
                          <span
                            key={`${slot.id}-${serviceType}`}
                            className="border-primary/30 bg-primary/10 text-primary rounded-full border px-3 py-1 text-xs font-semibold"
                          >
                            {getEngineerAvailabilityServiceLabel(serviceType)}
                          </span>
                        ))}
                      </div>

                      {slot.machines.length > 0 && (
                        <div className="space-y-2">
                          <p className="text-[11px] font-semibold uppercase tracking-[0.16em] text-text-muted-dark">
                            Оборудование
                          </p>
                          <div className="flex flex-wrap gap-2">
                            {slot.machines.map(machine => (
                              <span
                                key={`${slot.id}-machine-${machine.id}`}
                                className="rounded-full border border-white/10 bg-white/5 px-3 py-1 text-xs font-medium text-text-dark"
                              >
                                {formatAvailabilityMachine(machine)}
                              </span>
                            ))}
                          </div>
                        </div>
                      )}

                      <p className="text-text-muted-dark text-sm leading-6 whitespace-pre-line">
                        {slot.note?.trim() ||
                          'Без комментария. Заказчик увидит только даты и список услуг.'}
                      </p>
                    </div>

                    <div className="flex flex-shrink-0 flex-col gap-2">
                      <Button
                        variant="outline"
                        size="sm"
                        onClick={() => handleStartEditSlot(slot)}
                      >
                        {'\u0420\u0435\u0434\u0430\u043a\u0442\u0438\u0440\u043e\u0432\u0430\u0442\u044c \u0441\u043b\u043e\u0442'}
                      </Button>
                      <Button
                        variant="outline"
                        size="sm"
                        onClick={() => handleDeleteSlot(slot.id)}
                        isLoading={
                          deleteAvailabilityMutation.isPending && selectedSlotId === slot.id
                        }
                        className="border-red-500/50 text-red-300 hover:border-red-500 hover:bg-red-500 hover:text-white"
                      >
                        Удалить слот
                      </Button>
                    </div>
                  </div>
                </div>
              );
            })
          )}
        </CardContent>
      </Card>
    </>
  );

  const renderIncomingRequestsTab = () => (
    <Card>
      <CardHeader
        title="Мне поступили заявки по свободным датам"
        subtitle="Здесь клиент уже выбрал ваше окно. Принятие и отказ идут через модалку, где вы можете написать комментарий и предложить свой ценник и сроки выполнения."
        action={
          <Badge variant="primary">
            {incomingAvailabilityRequests.length > 0
              ? `${incomingAvailabilityRequests.length} входящих`
              : 'Пока нет заявок'}
          </Badge>
        }
      />
      <CardContent className="space-y-4">
        {decisionMessage && (
          <div className="rounded-xl border border-emerald-500/30 bg-emerald-500/10 px-4 py-3 text-sm text-emerald-200">
            {decisionMessage}
          </div>
        )}
        {renderIncomingAvailabilityRequests()}
      </CardContent>
    </Card>
  );

  const tabbedAvailabilityContent = (
    <div className="space-y-6">
      <div className="flex flex-col gap-4 lg:flex-row lg:items-end lg:justify-between">
        <div className="space-y-2">
          <h2 className="text-text-dark text-3xl font-semibold">
            {'\u0421\u0432\u043e\u0431\u043e\u0434\u043d\u044b\u0435 \u0434\u0430\u0442\u044b \u0438\u043d\u0436\u0435\u043d\u0435\u0440\u0430'}
          </h2>
          <p className="text-text-muted-dark max-w-3xl text-sm leading-6">
            {
              '\u0420\u0430\u0437\u0434\u0435\u043b \u043d\u0430 \u0434\u0432\u0435 \u0432\u043a\u043b\u0430\u0434\u043a\u0438: \u043e\u0442\u0434\u0435\u043b\u044c\u043d\u043e \u0432\u0430\u0448\u0438 \u043e\u043f\u0443\u0431\u043b\u0438\u043a\u043e\u0432\u0430\u043d\u043d\u044b\u0435 \u043e\u043a\u043d\u0430 \u0438 \u043e\u0442\u0434\u0435\u043b\u044c\u043d\u043e \u0432\u0441\u0435 \u043f\u0440\u0435\u0434\u043b\u043e\u0436\u0435\u043d\u0438\u044f, \u043a\u043e\u0442\u043e\u0440\u044b\u0435 \u043f\u0440\u0438\u0445\u043e\u0434\u044f\u0442 \u043f\u043e \u043d\u0438\u043c.'
            }
          </p>
        </div>
        {pendingIncomingRequestsCount > 0 && (
          <Badge variant="primary">
            {`${pendingIncomingRequestsCount} ${'\u0436\u0434\u0443\u0442 \u0432\u0430\u0448\u0435\u0433\u043e \u043e\u0442\u0432\u0435\u0442\u0430'}`}
          </Badge>
        )}
      </div>

      <Tabs
        defaultValue="slots"
        value={activeTab}
        onValueChange={value => setActiveTab(value as AvailabilityTab)}
        className="space-y-6"
      >
        <div className="overflow-x-auto">
          <TabsList className="min-w-max gap-6">
            <TabsTrigger
              value="slots"
              icon={<span className="material-symbols-outlined text-lg">event_available</span>}
              badge={
                <span className="rounded-full bg-white/10 px-2 py-0.5 text-xs text-white/70">
                  {availabilitySlots.length}
                </span>
              }
            >
              {'\u041c\u043e\u0438 \u0434\u0430\u0442\u044b'}
            </TabsTrigger>
            <TabsTrigger
              value="incoming"
              icon={<span className="material-symbols-outlined text-lg">mail</span>}
              badge={
                <span
                  className={`rounded-full px-2 py-0.5 text-xs ${
                    pendingIncomingRequestsCount > 0
                      ? 'bg-primary/15 text-primary'
                      : 'bg-white/10 text-white/70'
                  }`}
                >
                  {incomingAvailabilityRequests.length}
                </span>
              }
            >
              {'\u041c\u043d\u0435 \u043f\u043e\u0441\u0442\u0443\u043f\u0438\u043b\u0438 \u043f\u0440\u0435\u0434\u043b\u043e\u0436\u0435\u043d\u0438\u044f'}
            </TabsTrigger>
          </TabsList>
        </div>

        <TabsContent value="slots" className="space-y-6">
          {renderMyAvailabilityTab()}
        </TabsContent>

        <TabsContent value="incoming" className="space-y-6">
          {renderIncomingRequestsTab()}
        </TabsContent>
      </Tabs>
    </div>
  );

  if (user && user.role !== 'engineer') {
    return (
      <Layout title="Свободные даты" breadcrumbs={breadcrumbs}>
        <Card>
          <CardHeader
            title="Доступ запрещён"
            subtitle="Этот раздел предназначен только для инженеров."
          />
        </Card>
      </Layout>
    );
  }

  return (
    <Layout title="Свободные даты" breadcrumbs={breadcrumbs}>
      {tabbedAvailabilityContent}
      <RequestDetailsModal
        isOpen={selectedRequestId !== null}
        requestId={selectedRequestId}
        onClose={() => setSelectedRequestId(null)}
      />

      <AvailabilityRequestDecisionModal
        isOpen={selectedDecision !== null}
        mode={selectedDecision?.mode ?? null}
        request={selectedDecisionRequest}
        linkedSlot={
          selectedDecisionSlot
            ? {
                startDate: selectedDecisionSlot.startDate,
                endDate: selectedDecisionSlot.endDate,
              }
            : null
        }
        onClose={() => setSelectedDecision(null)}
        onSuccess={message => {
          setDecisionMessage(message);
          setSelectedDecision(null);
        }}
      />
    </Layout>
  );
}
