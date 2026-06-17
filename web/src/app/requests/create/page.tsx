'use client';

import { Suspense, useMemo, useState } from 'react';
import { useRouter, useSearchParams } from 'next/navigation';
import { useAuth } from '@/contexts/AuthContext';
import { useMachines } from '@/hooks/useMachines';
import { usePublicEngineerAvailability } from '@/hooks/useEngineerAvailability';
import { useCreateRequestWithFiles } from '@/hooks/useRequests';
import {
  formatEngineerAvailabilityRange,
  getEngineerAvailabilityServiceLabel,
} from '@/lib/engineer-availability';

import FileUpload from '@/components/ui/FileUpload';
import { PageTransition } from '@/components/ui';

interface CreateRequestForm {
  machine_id: number | '';
  title: string;
  description: string;
  priority: 'low' | 'medium' | 'high' | 'critical';
  location: string;
  budget: number | '';
  deadline: string;
  attachments: File[];
}

type CreateRequestFormErrors = Partial<Record<keyof CreateRequestForm, string>>;

const TITLE_MIN_LENGTH = 5;
const TITLE_MAX_LENGTH = 200;
const DESCRIPTION_MIN_LENGTH = 10;
const DESCRIPTION_MAX_LENGTH = 2000;
const LOCATION_MIN_LENGTH = 5;
const LOCATION_MAX_LENGTH = 500;

function formatSlotMachine(machine: { manufacturer: string; model: string; year: number; serial_number: string }) {
  return `${machine.manufacturer} ${machine.model} (${machine.year}) - ${machine.serial_number}`;
}

function CreateRequestPageContent() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const { user } = useAuth();
  const { data: machines, isLoading: machinesLoading } = useMachines(1, 100, {
    archived: false,
    approval_status: 'approved',
  });
  const createRequestMutation = useCreateRequestWithFiles();
  const engineerIdParam = searchParams.get('engineerId');
  const availabilitySlotIdParam = searchParams.get('availabilitySlotId');
  const engineerId = engineerIdParam ? Number(engineerIdParam) : null;
  const availabilitySlotId = availabilitySlotIdParam ? Number(availabilitySlotIdParam) : null;
  const { data: engineerAvailability = [] } = usePublicEngineerAvailability(
    engineerIdParam || undefined
  );
  const selectedAvailabilitySlot = useMemo(
    () => engineerAvailability.find(slot => Number(slot.id) === availabilitySlotId) ?? null,
    [availabilitySlotId, engineerAvailability]
  );
  const machineOptions = useMemo(() => {
    const items = machines?.items ?? [];
    if (!selectedAvailabilitySlot || selectedAvailabilitySlot.machineIds.length === 0) {
      return items;
    }

    const availableMachineIds = new Set(selectedAvailabilitySlot.machineIds.map(String));
    return items.filter(machine => availableMachineIds.has(String(machine.id)));
  }, [machines?.items, selectedAvailabilitySlot]);

  const [formData, setFormData] = useState<CreateRequestForm>({
    machine_id: '',
    title: '',
    description: '',
    priority: 'medium',
    location: '',
    budget: '',
    deadline: '',
    attachments: [],
  });

  const [errors, setErrors] = useState<CreateRequestFormErrors>({});
  const [submitError, setSubmitError] = useState<string | null>(null);

  // Only customers and admins can create requests
  if (user && user.role !== 'customer' && user.role !== 'admin') {
    return (
      <div className="flex min-h-screen items-center justify-center">
        <div className="text-center">
          <h1 className="text-text-light dark:text-text-dark text-2xl font-bold">Нет доступа</h1>
          <p className="text-text-muted-light dark:text-text-muted-dark mt-2">
            Создавать заявки могут только клиенты и администраторы.
          </p>
        </div>
      </div>
    );
  }

  const handleChange = (
    e: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement | HTMLSelectElement>
  ) => {
    const { name, value } = e.target;
    setFormData(prev => ({
      ...prev,
      [name]:
        name === 'machine_id' || name === 'budget' ? (value === '' ? '' : Number(value)) : value,
    }));
    setSubmitError(null);

    // Clear error when user starts typing
    if (errors[name as keyof CreateRequestForm]) {
      setErrors(prev => ({ ...prev, [name]: undefined }));
    }
  };

  const handleFilesChange = (files: File[]) => {
    setFormData(prev => ({ ...prev, attachments: files }));
  };

  const validateForm = (): boolean => {
    const newErrors: CreateRequestFormErrors = {};
    const title = formData.title.trim();
    const description = formData.description.trim();
    const location = formData.location.trim();

    if (!formData.machine_id) newErrors.machine_id = 'Выберите оборудование';
    if (!title) {
      newErrors.title = 'Укажите название заявки';
    } else if (title.length < TITLE_MIN_LENGTH || title.length > TITLE_MAX_LENGTH) {
      newErrors.title = 'Название должно быть от 5 до 200 символов';
    }
    if (!description) {
      newErrors.description = 'Опишите проблему';
    } else if (
      description.length < DESCRIPTION_MIN_LENGTH ||
      description.length > DESCRIPTION_MAX_LENGTH
    ) {
      newErrors.description = 'Описание должно быть от 10 до 2000 символов';
    }
    if (!location) {
      newErrors.location = 'Укажите местоположение';
    } else if (location.length < LOCATION_MIN_LENGTH || location.length > LOCATION_MAX_LENGTH) {
      newErrors.location = 'Местоположение должно быть от 5 до 500 символов';
    }
    if (formData.budget !== '' && (!Number.isFinite(formData.budget) || formData.budget <= 0)) {
      newErrors.budget = 'Бюджет должен быть больше 0';
    }
    if (formData.deadline) {
      const deadlineDate = new Date(formData.deadline);
      if (Number.isNaN(deadlineDate.getTime()) || deadlineDate <= new Date()) {
        newErrors.deadline = 'Срок должен быть в будущем';
      }
    }

    setErrors(newErrors);
    return Object.keys(newErrors).length === 0;
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setSubmitError(null);

    if (!validateForm()) return;

    try {
      const requestData = {
        machine_id: Number(formData.machine_id),
        target_engineer_id: engineerId ?? undefined,
        source_availability_slot_id: availabilitySlotId ?? undefined,
        request_source:
          engineerId && availabilitySlotId ? ('availability_slot' as const) : undefined,
        title: formData.title.trim(),
        description: formData.description.trim(),
        priority: formData.priority,
        location: formData.location.trim(),
        budget: formData.budget === '' ? undefined : Number(formData.budget),
        deadline: formData.deadline || undefined,
      };

      await createRequestMutation.mutateAsync({
        data: requestData,
        files: formData.attachments,
      });

      router.push('/requests');
    } catch (error) {
      console.error('Failed to create request:', error);
      setSubmitError(error instanceof Error ? error.message : 'Не удалось создать заявку');
    }
  };

  if (machinesLoading) {
    return (
      <div className="flex min-h-screen items-center justify-center">
        <div className="text-center">
          <div className="border-primary h-8 w-8 animate-spin rounded-full border-4 border-t-transparent"></div>
          <p className="text-text-muted-light dark:text-text-muted-dark mt-2">
            Загружаем оборудование...
          </p>
        </div>
      </div>
    );
  }

  return (
    <PageTransition>
      <div className="bg-background-light dark:bg-background-dark min-h-screen py-8">
        <div className="mx-auto max-w-3xl px-4 sm:px-6 lg:px-8">
          <div className="dark:bg-background-dark/50 rounded-xl bg-white shadow-sm">
            <div className="border-b border-gray-200 p-6 sm:p-8 dark:border-gray-800">
              <h2 className="text-2xl font-bold text-gray-900 dark:text-white">
                Создать заявку
              </h2>
              <p className="mt-1 text-sm text-gray-500 dark:text-gray-400">
                Заполните данные по ремонту, и заявка уйдет инженеру или в общий список.
              </p>
            </div>

            <form onSubmit={handleSubmit} className="space-y-8 p-6 sm:p-8">
              {engineerId && availabilitySlotId && (
                <div className="border-primary/30 bg-primary/10 rounded-xl border p-4 text-sm text-white">
                  <p className="font-semibold">Заявка на свободное окно инженера</p>
                  <p className="mt-2 text-white/80">
                    Заявка будет отправлена инженеру, который опубликовал это свободное окно.
                  </p>
                  {selectedAvailabilitySlot ? (
                    <div className="mt-3 space-y-2">
                      <p className="font-medium">
                        {formatEngineerAvailabilityRange(
                          selectedAvailabilitySlot.startDate,
                          selectedAvailabilitySlot.endDate
                        )}
                      </p>
                      <div className="flex flex-wrap gap-2">
                        {selectedAvailabilitySlot.serviceTypes.map(serviceType => (
                          <span
                            key={serviceType}
                            className="border-primary/40 rounded-full border bg-white/10 px-2.5 py-1 text-xs font-semibold"
                          >
                            {getEngineerAvailabilityServiceLabel(serviceType)}
                          </span>
                        ))}
                      </div>
                      {selectedAvailabilitySlot.machines.length > 0 && (
                        <div className="flex flex-wrap gap-2">
                          {selectedAvailabilitySlot.machines.map(machine => (
                            <span
                              key={`${selectedAvailabilitySlot.id}-machine-${machine.id}`}
                              className="rounded-full border border-primary/30 bg-white/10 px-2.5 py-1 text-xs font-semibold"
                            >
                              {formatSlotMachine(machine)}
                            </span>
                          ))}
                        </div>
                      )}
                      {selectedAvailabilitySlot.note && (
                        <p className="text-white/75">{selectedAvailabilitySlot.note}</p>
                      )}
                    </div>
                  ) : (
                    <p className="mt-3 text-white/75">
                      Выбранное окно: #{availabilitySlotId}. После сохранения заявка уйдет этому
                      инженеру напрямую.
                    </p>
                  )}
                </div>
              )}

              {submitError && (
                <div className="rounded-lg border border-red-500/30 bg-red-500/10 px-4 py-3 text-sm font-medium text-red-300">
                  {submitError}
                </div>
              )}

              {/* Basic Information Section */}
              <div className="space-y-6">
                <h3 className="text-lg font-medium text-gray-900 dark:text-white">
                  Основная информация
                </h3>
                <div className="grid grid-cols-1 gap-6">
                  {/* Machine Selection */}
                  <div>
                    <label
                      htmlFor="machine_id"
                      className="block text-sm font-medium text-gray-700 dark:text-gray-300"
                    >
                      Оборудование <span className="text-red-500">*</span>
                    </label>
                    <select
                      id="machine_id"
                      name="machine_id"
                      value={formData.machine_id}
                      onChange={handleChange}
                      className="focus:ring-primary mt-1 block w-full rounded-md border-0 bg-gray-100 px-3 py-2 text-gray-900 focus:bg-white focus:ring-2 dark:bg-gray-800 dark:text-white dark:focus:bg-gray-700"
                      required
                    >
                      <option value="" disabled>
                        Выберите оборудование
                      </option>
                      {machineOptions.map(machine => (
                        <option key={machine.id} value={machine.id}>
                          {formatSlotMachine(machine)}
                        </option>
                      ))}
                    </select>
                    {errors.machine_id && (
                      <p className="mt-1 text-sm text-red-500">{errors.machine_id}</p>
                    )}
                  </div>

                  {/* Title */}
                  <div>
                    <label
                      htmlFor="title"
                      className="block text-sm font-medium text-gray-700 dark:text-gray-300"
                    >
                      Название заявки <span className="text-red-500">*</span>
                    </label>
                    <input
                      type="text"
                      id="title"
                      name="title"
                      value={formData.title}
                      onChange={handleChange}
                      minLength={TITLE_MIN_LENGTH}
                      maxLength={TITLE_MAX_LENGTH}
                      placeholder="Кратко опишите проблему"
                      className="focus:ring-primary mt-1 block w-full rounded-md border-0 bg-gray-100 px-3 py-2 text-gray-900 placeholder-gray-400 focus:bg-white focus:ring-2 dark:bg-gray-800 dark:text-white dark:placeholder-gray-500 dark:focus:bg-gray-700"
                      required
                    />
                    {errors.title && <p className="mt-1 text-sm text-red-500">{errors.title}</p>}
                  </div>

                  {/* Description */}
                  <div>
                    <label
                      htmlFor="description"
                      className="block text-sm font-medium text-gray-700 dark:text-gray-300"
                    >
                      Описание <span className="text-red-500">*</span>
                    </label>
                    <textarea
                      id="description"
                      name="description"
                      value={formData.description}
                      onChange={handleChange}
                      rows={4}
                      minLength={DESCRIPTION_MIN_LENGTH}
                      maxLength={DESCRIPTION_MAX_LENGTH}
                      placeholder="Подробно опишите, что нужно сделать..."
                      className="focus:ring-primary mt-1 block w-full rounded-md border-0 bg-gray-100 px-3 py-2 text-gray-900 placeholder-gray-400 focus:bg-white focus:ring-2 dark:bg-gray-800 dark:text-white dark:placeholder-gray-500 dark:focus:bg-gray-700"
                      required
                    />
                    {errors.description && (
                      <p className="mt-1 text-sm text-red-500">{errors.description}</p>
                    )}
                  </div>
                </div>
              </div>

              {/* Priority and Location Section */}
              <div className="space-y-6">
                <h3 className="text-lg font-medium text-gray-900 dark:text-white">
                  Приоритет и местоположение
                </h3>
                <div className="grid grid-cols-1 gap-6 md:grid-cols-2">
                  <div>
                    <label
                      htmlFor="priority"
                      className="block text-sm font-medium text-gray-700 dark:text-gray-300"
                    >
                      Приоритет <span className="text-red-500">*</span>
                    </label>
                    <select
                      id="priority"
                      name="priority"
                      value={formData.priority}
                      onChange={handleChange}
                      className="focus:ring-primary mt-1 block w-full rounded-md border-0 bg-gray-100 px-3 py-2 text-gray-900 focus:bg-white focus:ring-2 dark:bg-gray-800 dark:text-white dark:focus:bg-gray-700"
                    >
                      <option value="low">Низкий</option>
                      <option value="medium">Средний</option>
                      <option value="high">Высокий</option>
                      <option value="critical">Срочный</option>
                    </select>
                  </div>

                  <div>
                    <label
                      htmlFor="location"
                      className="block text-sm font-medium text-gray-700 dark:text-gray-300"
                    >
                      Местоположение <span className="text-red-500">*</span>
                    </label>
                    <input
                      type="text"
                      id="location"
                      name="location"
                      value={formData.location}
                      onChange={handleChange}
                      minLength={LOCATION_MIN_LENGTH}
                      maxLength={LOCATION_MAX_LENGTH}
                      placeholder="Например: цех 1, участок 3"
                      className="focus:ring-primary mt-1 block w-full rounded-md border-0 bg-gray-100 px-3 py-2 text-gray-900 placeholder-gray-400 focus:bg-white focus:ring-2 dark:bg-gray-800 dark:text-white dark:placeholder-gray-500 dark:focus:bg-gray-700"
                      required
                    />
                    {errors.location && (
                      <p className="mt-1 text-sm text-red-500">{errors.location}</p>
                    )}
                  </div>
                </div>
              </div>

              {/* Budget and Deadline Section */}
              <div className="space-y-6">
                <h3 className="text-lg font-medium text-gray-900 dark:text-white">
                  Бюджет и срок
                </h3>
                <div className="grid grid-cols-1 gap-6 md:grid-cols-2">
                  <div>
                    <label
                      htmlFor="budget"
                      className="block text-sm font-medium text-gray-700 dark:text-gray-300"
                    >
                      Бюджет (необязательно)
                    </label>
                    <div className="relative mt-1">
                      <div className="pointer-events-none absolute inset-y-0 left-0 flex items-center pl-3">
                        <span className="text-gray-500 sm:text-sm dark:text-gray-400">₸</span>
                      </div>
                      <input
                        type="number"
                        id="budget"
                        name="budget"
                        value={formData.budget}
                        onChange={handleChange}
                        min="1"
                        placeholder="50000.00"
                        className="focus:ring-primary block w-full rounded-md border-0 bg-gray-100 py-2 pr-3 pl-7 text-gray-900 placeholder-gray-400 focus:bg-white focus:ring-2 dark:bg-gray-800 dark:text-white dark:placeholder-gray-500 dark:focus:bg-gray-700"
                      />
                    </div>
                    {errors.budget && <p className="mt-1 text-sm text-red-500">{errors.budget}</p>}
                  </div>

                  <div>
                    <label
                      htmlFor="deadline"
                      className="block text-sm font-medium text-gray-700 dark:text-gray-300"
                    >
                      Срок (необязательно)
                    </label>
                    <input
                      type="datetime-local"
                      id="deadline"
                      name="deadline"
                      value={formData.deadline}
                      onChange={handleChange}
                      className="focus:ring-primary mt-1 block w-full rounded-md border-0 bg-gray-100 px-3 py-2 text-gray-900 placeholder-gray-400 focus:bg-white focus:ring-2 dark:bg-gray-800 dark:text-white dark:placeholder-gray-500 dark:focus:bg-gray-700"
                    />
                    {errors.deadline && (
                      <p className="mt-1 text-sm text-red-500">{errors.deadline}</p>
                    )}
                  </div>
                </div>
              </div>

              {/* File Upload Section */}
              <div className="space-y-6">
                <h3 className="text-lg font-medium text-gray-900 dark:text-white">
                  Вложения{' '}
                  <span className="text-sm font-normal text-gray-500 dark:text-gray-400">
                    (необязательно)
                  </span>
                </h3>
                <div>
                  <FileUpload
                    files={formData.attachments}
                    onFilesChange={handleFilesChange}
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
              </div>

              {/* Submit Buttons */}
              <div className="border-t border-gray-200 pt-5 dark:border-gray-800">
                <div className="flex justify-end gap-3">
                  <button
                    type="button"
                    onClick={() => router.back()}
                    className="dark:bg-background-dark dark:ring-offset-background-dark focus:ring-primary rounded-md border border-gray-300 bg-white px-4 py-2 text-sm font-medium text-gray-700 hover:bg-gray-50 focus:ring-2 focus:ring-offset-2 focus:outline-none dark:border-gray-700 dark:text-gray-300 dark:hover:bg-gray-800"
                  >
                    Отмена
                  </button>
                  <button
                    type="submit"
                    disabled={createRequestMutation.isPending}
                    className="bg-primary hover:bg-primary/90 dark:ring-offset-background-dark focus:ring-primary inline-flex items-center justify-center rounded-md border border-transparent px-4 py-2 text-sm font-medium text-white shadow-sm focus:ring-2 focus:ring-offset-2 focus:outline-none disabled:opacity-50"
                  >
                    {createRequestMutation.isPending && (
                      <svg
                        className="mr-3 -ml-1 h-5 w-5 animate-spin text-white"
                        fill="none"
                        viewBox="0 0 24 24"
                        xmlns="http://www.w3.org/2000/svg"
                      >
                        <circle
                          className="opacity-25"
                          cx="12"
                          cy="12"
                          r="10"
                          stroke="currentColor"
                          strokeWidth="4"
                        ></circle>
                        <path
                          className="opacity-75"
                          d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"
                          fill="currentColor"
                        ></path>
                      </svg>
                    )}
                    {createRequestMutation.isPending ? 'Создаем...' : 'Создать заявку'}
                  </button>
                </div>
              </div>
            </form>
          </div>
        </div>
      </div>
    </PageTransition>
  );
}

export default function CreateRequestPage() {
  return (
    <Suspense fallback={null}>
      <CreateRequestPageContent />
    </Suspense>
  );
}
