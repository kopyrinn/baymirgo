'use client';

import { useMemo, useState } from 'react';
import { useAuth } from '@/contexts/AuthContext';
import { useToast } from '@/contexts/ToastContext';
import { useMachines } from '@/hooks/useMachines';
import { useCreateRequestWithFiles } from '@/hooks/useRequests';
import {
  formatEngineerAvailabilityRange,
  getEngineerAvailabilityServiceLabel,
} from '@/lib/engineer-availability';
import { CreateRequestData, EngineerAvailabilitySlot, Machine, RequestPriority } from '@/types';
import { Button, FileUpload, Modal, ModalContent, ModalFooter } from '@/components/ui';

interface CreateRequestModalProps {
  isOpen: boolean;
  onClose: () => void;
  engineerId?: number | string | null;
  availabilitySlot?: EngineerAvailabilitySlot | null;
  onSuccess?: (requestId?: number) => void;
}

interface CreateRequestFormState {
  machine_id: number | '';
  title: string;
  description: string;
  priority: RequestPriority;
  location: string;
  budget: string;
  deadline: string;
  attachments: File[];
}

type CreateRequestErrors = Partial<Record<keyof CreateRequestFormState, string>>;

const TITLE_MIN_LENGTH = 5;
const TITLE_MAX_LENGTH = 200;
const DESCRIPTION_MIN_LENGTH = 10;
const DESCRIPTION_MAX_LENGTH = 2000;
const LOCATION_MIN_LENGTH = 3;
const LOCATION_MAX_LENGTH = 500;

function formatSlotMachine(machine: Machine) {
  return [machine.manufacturer, machine.model, machine.year ? `(${machine.year})` : '']
    .filter(Boolean)
    .join(' ');
}

function createInitialState(): CreateRequestFormState {
  return {
    machine_id: '',
    title: '',
    description: '',
    priority: 'medium',
    location: '',
    budget: '',
    deadline: '',
    attachments: [],
  };
}

export default function CreateRequestModal({
  isOpen,
  onClose,
  engineerId,
  availabilitySlot,
  onSuccess,
}: CreateRequestModalProps) {
  const { user } = useAuth();
  const { showSuccess, showError } = useToast();
  const { data: machines, isLoading: machinesLoading } = useMachines(
    1,
    100,
    {
      archived: false,
      approval_status: 'approved',
    }
  );
  const createRequestMutation = useCreateRequestWithFiles();

  const [formData, setFormData] = useState<CreateRequestFormState>(createInitialState);
  const [errors, setErrors] = useState<CreateRequestErrors>({});

  const machineOptions = useMemo(() => {
    const items = machines?.items ?? [];
    if (!availabilitySlot || availabilitySlot.machineIds.length === 0) {
      return items;
    }

    const availableMachineIds = new Set(availabilitySlot.machineIds.map(String));
    return items.filter(machine => availableMachineIds.has(String(machine.id)));
  }, [availabilitySlot, machines?.items]);

  const setField = (field: keyof CreateRequestFormState, value: string | number | File[]) => {
    setFormData(current => ({
      ...current,
      [field]: value,
    }));
    setErrors(current => ({ ...current, [field]: undefined }));
  };

  const resetAndClose = () => {
    if (createRequestMutation.isPending) return;
    setFormData(createInitialState());
    setErrors({});
    onClose();
  };

  const validateForm = () => {
    const nextErrors: CreateRequestErrors = {};
    const title = formData.title.trim();
    const description = formData.description.trim();
    const location = formData.location.trim();
    const budget = formData.budget.trim() ? Number(formData.budget) : undefined;

    if (!formData.machine_id) {
      nextErrors.machine_id = 'Выберите оборудование';
    }
    if (!title) {
      nextErrors.title = 'Укажите название заявки';
    } else if (title.length < TITLE_MIN_LENGTH || title.length > TITLE_MAX_LENGTH) {
      nextErrors.title = `От ${TITLE_MIN_LENGTH} до ${TITLE_MAX_LENGTH} символов`;
    }
    if (!description) {
      nextErrors.description = 'Опишите проблему';
    } else if (
      description.length < DESCRIPTION_MIN_LENGTH ||
      description.length > DESCRIPTION_MAX_LENGTH
    ) {
      nextErrors.description = `От ${DESCRIPTION_MIN_LENGTH} до ${DESCRIPTION_MAX_LENGTH} символов`;
    }
    if (!location) {
      nextErrors.location = 'Укажите местоположение';
    } else if (location.length < LOCATION_MIN_LENGTH || location.length > LOCATION_MAX_LENGTH) {
      nextErrors.location = `От ${LOCATION_MIN_LENGTH} до ${LOCATION_MAX_LENGTH} символов`;
    }
    if (budget !== undefined && (!Number.isFinite(budget) || budget <= 0)) {
      nextErrors.budget = 'Бюджет должен быть больше 0';
    }
    if (formData.deadline) {
      const deadlineDate = new Date(formData.deadline);
      if (Number.isNaN(deadlineDate.getTime()) || deadlineDate <= new Date()) {
        nextErrors.deadline = 'Срок должен быть в будущем';
      }
    }

    setErrors(nextErrors);
    return Object.keys(nextErrors).length === 0;
  };

  const handleSubmit = async (event?: React.FormEvent) => {
    event?.preventDefault();
    if (!validateForm()) return;

    const requestData: CreateRequestData = {
      machine_id: Number(formData.machine_id),
      target_engineer_id: engineerId ? Number(engineerId) : undefined,
      source_availability_slot_id: availabilitySlot ? Number(availabilitySlot.id) : undefined,
      request_source: engineerId && availabilitySlot ? 'availability_slot' : undefined,
      title: formData.title.trim(),
      description: formData.description.trim(),
      priority: formData.priority,
      location: formData.location.trim(),
      budget: formData.budget.trim() ? Number(formData.budget) : undefined,
      deadline: formData.deadline || undefined,
    };

    try {
      const response = await createRequestMutation.mutateAsync({
        data: requestData,
        files: formData.attachments,
      });

      const requestId = response.data?.request?.id;
      showSuccess('Заявка отправлена инженеру.', 'Заявка создана');
      setFormData(createInitialState());
      setErrors({});
      onSuccess?.(requestId);
      onClose();
    } catch (error) {
      showError(
        error instanceof Error ? error.message : 'Не удалось создать заявку.',
        'Ошибка'
      );
    }
  };

  if (!user || (user.role !== 'customer' && user.role !== 'admin')) {
    return null;
  }

  return (
    <Modal
      isOpen={isOpen}
      onClose={resetAndClose}
      size="lg"
      title="Новая заявка"
      description={
        availabilitySlot
          ? 'Заявка уйдет выбранному инженеру на опубликованное свободное окно.'
          : 'Заполните данные по ремонту.'
      }
    >
      <form onSubmit={handleSubmit}>
        <ModalContent className="space-y-5">
          {availabilitySlot && (
            <div className="rounded-xl border border-primary/30 bg-primary/10 p-4 text-sm">
              <p className="font-semibold text-text-dark">
                {formatEngineerAvailabilityRange(availabilitySlot.startDate, availabilitySlot.endDate)}
              </p>
              <div className="mt-3 flex flex-wrap gap-2">
                {availabilitySlot.serviceTypes.map(serviceType => (
                  <span
                    key={serviceType}
                    className="rounded-full border border-primary/30 bg-primary/10 px-2.5 py-1 text-xs font-semibold text-primary"
                  >
                    {getEngineerAvailabilityServiceLabel(serviceType)}
                  </span>
                ))}
              </div>
              {availabilitySlot.machines.length > 0 && (
                <div className="mt-2 flex flex-wrap gap-2">
                  {availabilitySlot.machines.map(machine => (
                    <span
                      key={`${availabilitySlot.id}-machine-${machine.id}`}
                      className="rounded-full border border-white/10 bg-white/5 px-2.5 py-1 text-xs font-semibold text-text-dark"
                    >
                      {formatSlotMachine(machine)}
                    </span>
                  ))}
                </div>
              )}
            </div>
          )}

          <div>
            <label className="mb-2 block text-sm font-semibold text-text-dark">
              Оборудование <span className="text-red-400">*</span>
            </label>
            <select
              value={formData.machine_id}
              onChange={event =>
                setField(
                  'machine_id',
                  event.target.value === '' ? '' : Number(event.target.value)
                )
              }
              disabled={machinesLoading}
              className="w-full rounded-lg border border-white/10 bg-white/5 px-3 py-2.5 text-sm text-text-dark outline-none transition-colors focus:border-primary"
            >
              <option value="">Выберите оборудование</option>
              {machineOptions.map(machine => (
                <option key={machine.id} value={machine.id}>
                  {formatSlotMachine(machine)}
                </option>
              ))}
            </select>
            {errors.machine_id && <p className="mt-1 text-sm text-red-400">{errors.machine_id}</p>}
            {!machinesLoading && machineOptions.length === 0 && (
              <p className="mt-2 text-sm text-text-muted-dark">
                Нет подходящего оборудования. Добавьте его в базе оборудования клиента.
              </p>
            )}
          </div>

          <div className="grid gap-4 md:grid-cols-2">
            <div>
              <label className="mb-2 block text-sm font-semibold text-text-dark">
                Название <span className="text-red-400">*</span>
              </label>
              <input
                type="text"
                value={formData.title}
                onChange={event => setField('title', event.target.value)}
                placeholder="Коротко опишите проблему"
                className="w-full rounded-lg border border-white/10 bg-white/5 px-3 py-2.5 text-sm text-text-dark placeholder:text-white/30 outline-none transition-colors focus:border-primary"
              />
              {errors.title && <p className="mt-1 text-sm text-red-400">{errors.title}</p>}
            </div>
            <div>
              <label className="mb-2 block text-sm font-semibold text-text-dark">
                Местоположение <span className="text-red-400">*</span>
              </label>
              <input
                type="text"
                value={formData.location}
                onChange={event => setField('location', event.target.value)}
                placeholder="Цех, участок, город"
                className="w-full rounded-lg border border-white/10 bg-white/5 px-3 py-2.5 text-sm text-text-dark placeholder:text-white/30 outline-none transition-colors focus:border-primary"
              />
              {errors.location && <p className="mt-1 text-sm text-red-400">{errors.location}</p>}
            </div>
          </div>

          <div>
            <label className="mb-2 block text-sm font-semibold text-text-dark">
              Описание <span className="text-red-400">*</span>
            </label>
            <textarea
              rows={4}
              value={formData.description}
              onChange={event => setField('description', event.target.value)}
              placeholder="Что сломалось, какие симптомы, что уже пробовали"
              className="w-full rounded-lg border border-white/10 bg-white/5 px-3 py-3 text-sm text-text-dark placeholder:text-white/30 outline-none transition-colors focus:border-primary"
            />
            {errors.description && (
              <p className="mt-1 text-sm text-red-400">{errors.description}</p>
            )}
          </div>

          <div className="grid gap-4 md:grid-cols-3">
            <div>
              <label className="mb-2 block text-sm font-semibold text-text-dark">Приоритет</label>
              <select
                value={formData.priority}
                onChange={event => setField('priority', event.target.value as RequestPriority)}
                className="w-full rounded-lg border border-white/10 bg-white/5 px-3 py-2.5 text-sm text-text-dark outline-none transition-colors focus:border-primary"
              >
                <option value="low">Низкий</option>
                <option value="medium">Средний</option>
                <option value="high">Высокий</option>
                <option value="critical">Срочный</option>
              </select>
            </div>
            <div>
              <label className="mb-2 block text-sm font-semibold text-text-dark">Бюджет</label>
              <input
                type="number"
                min="1"
                value={formData.budget}
                onChange={event => setField('budget', event.target.value)}
                placeholder="150000"
                className="w-full rounded-lg border border-white/10 bg-white/5 px-3 py-2.5 text-sm text-text-dark placeholder:text-white/30 outline-none transition-colors focus:border-primary"
              />
              {errors.budget && <p className="mt-1 text-sm text-red-400">{errors.budget}</p>}
            </div>
            <div>
              <label className="mb-2 block text-sm font-semibold text-text-dark">Срок</label>
              <input
                type="datetime-local"
                value={formData.deadline}
                onChange={event => setField('deadline', event.target.value)}
                className="w-full rounded-lg border border-white/10 bg-white/5 px-3 py-2.5 text-sm text-text-dark outline-none transition-colors focus:border-primary"
              />
              {errors.deadline && <p className="mt-1 text-sm text-red-400">{errors.deadline}</p>}
            </div>
          </div>

          <div>
            <label className="mb-2 block text-sm font-semibold text-text-dark">
              Вложения <span className="font-normal text-text-muted-dark">(необязательно)</span>
            </label>
            <FileUpload
              files={formData.attachments}
              onFilesChange={files => setField('attachments', files)}
              maxFiles={10}
              maxSize={10}
              acceptedTypes={[
                'image/*',
                'video/*',
                'application/pdf',
                '.doc',
                '.docx',
                '.txt',
              ]}
            />
          </div>
        </ModalContent>

        <ModalFooter>
          <Button type="button" variant="outline" onClick={resetAndClose}>
            Отмена
          </Button>
          <Button
            type="submit"
            disabled={machineOptions.length === 0 || createRequestMutation.isPending}
            isLoading={createRequestMutation.isPending}
          >
            Отправить заявку
          </Button>
        </ModalFooter>
      </form>
    </Modal>
  );
}
