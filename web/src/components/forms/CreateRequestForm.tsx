'use client';

import { useState } from 'react';
import { Button, Input, Select } from '@/components/ui';
import { useCreateMachine, useMachines } from '@/hooks';
import { useLanguage } from '@/contexts/LanguageContext';
import { CreateMachineData } from '@/types';

interface CreateRequestFormProps {
  onSubmit: (data: CreateRequestData) => void;
  onCancel: () => void;
  isLoading?: boolean;
}

interface CreateRequestData {
  title: string;
  description: string;
  priority: 'low' | 'medium' | 'high' | 'critical';
  machineId?: number;
  location: string;
  budget?: number;
  deadline?: string; // ISO date string
  attachments?: File[];
}

const MACHINE_TEXT_MIN_LENGTH = 2;
const MACHINE_TEXT_MAX_LENGTH = 100;
const MACHINE_DESCRIPTION_MAX_LENGTH = 1000;

export function CreateRequestForm({ onSubmit, onCancel, isLoading = false }: CreateRequestFormProps) {
  const { language } = useLanguage();
  const currentYear = new Date().getFullYear();
  const [formData, setFormData] = useState<CreateRequestData>({
    title: '',
    description: '',
    priority: 'medium',
    machineId: undefined,
    location: '',
    budget: undefined,
    deadline: undefined,
    attachments: [],
  });

  const [errors, setErrors] = useState<Record<string, string>>({});
  const [showMachineForm, setShowMachineForm] = useState(false);
  const [machineNotice, setMachineNotice] = useState('');
  const [newMachine, setNewMachine] = useState<CreateMachineData>({
    manufacturer: '',
    country: '',
    model: '',
    year: currentYear,
    serial_number: '',
    description: '',
    attachments: [],
  });
  const [machineErrors, setMachineErrors] = useState<Record<string, string>>({});

  // Fetch machines for dropdown
  const { data: machinesData, isLoading: machinesLoading } = useMachines(1, 100, { archived: false, approval_status: 'approved' });
  const createMachineMutation = useCreateMachine();

  const text = language === 'kz'
    ? {
        titleRequired: 'Тақырыпты енгізіңіз',
        titleLength: 'Тақырып 5-200 таңба аралығында болуы керек',
        descriptionRequired: 'Сипаттаманы енгізіңіз',
        descriptionLength: 'Сипаттама 10-2000 таңба аралығында болуы керек',
        machineRequired: 'Жабдықты таңдаңыз',
        locationRequired: 'Орналасқан жерін енгізіңіз',
        locationLength: 'Орналасқан жері 5-500 таңба аралығында болуы керек',
        budgetPositive: 'Бюджет оң сан болуы керек',
        deadlineFuture: 'Мерзім болашақта болуы керек',
        priorities: {
          low: 'Төмен басымдық',
          medium: 'Орташа басымдық',
          high: 'Жоғары басымдық',
          critical: 'Шұғыл',
        },
        selectMachine: 'Жабдықты таңдаңыз...',
        requestTitle: 'Өтінім тақырыбы',
        titlePlaceholder: 'Мәселенің қысқаша сипаттамасы',
        description: 'Сипаттама',
        descriptionPlaceholder: 'Мәселені толық сипаттаңыз...',
        characters: 'таңба',
        priority: 'Басымдық',
        machine: 'Жабдық',
        loadingMachines: 'Жабдықтар жүктелуде...',
        noMachines: 'Жабдық жоқ',
        noMachinesDesc: 'Жөндеу өтінімін жасамас бұрын базаға жабдық қосу керек.',
        addMachine: 'Жабдық қосу',
        location: 'Орналасқан жері',
        locationPlaceholder: 'Жабдық қай жерде орналасқан?',
        budget: 'Бюджет (міндетті емес)',
        deadline: 'Мерзім (міндетті емес)',
        attachments: 'Қосымшалар (міндетті емес)',
        filesSelected: 'файл таңдалды',
        machineFormTitle: 'Жабдықты модерацияға жіберу',
        manufacturer: 'Өндіруші',
        manufacturerPlaceholder: 'Мысалы, HAAS',
        country: 'Ел',
        countryPlaceholder: 'Мысалы, Германия',
        model: 'Үлгі',
        modelPlaceholder: 'Мысалы, VF-2',
        year: 'Жылы',
        serialNumber: 'Сериялық нөмір',
        serialPlaceholder: 'Мысалы, SN123456',
        machineDescription: 'Жабдық сипаттамасы (міндетті емес)',
        machineDescriptionPlaceholder: 'Жабдық туралы қысқаша мәлімет...',
        submitMachine: 'Модерацияға жіберу',
        machineSubmitted: 'Жабдық модерацияға жіберілді. Модератор растағаннан кейін оны өтінімде таңдауға болады.',
        machineValidationRequired: 'Бұл өрісті толтырыңыз',
        machineTextLength: 'Өріс 2-100 таңба аралығында болуы керек',
        machineMaxLength: 'Өріс 100 таңбадан аспауы керек',
        machineDescriptionLength: 'Сипаттама 1000 таңбадан аспауы керек',
        machineYearInvalid: `Жыл 1900-${currentYear + 1} аралығында болуы керек`,
        cancel: 'Болдырмау',
        submit: 'Өтінім жасау',
      }
    : {
        titleRequired: 'Введите название заявки',
        titleLength: 'Название должно быть от 5 до 200 символов',
        descriptionRequired: 'Введите описание',
        descriptionLength: 'Описание должно быть от 10 до 2000 символов',
        machineRequired: 'Выберите оборудование',
        locationRequired: 'Укажите местоположение',
        locationLength: 'Местоположение должно быть от 5 до 500 символов',
        budgetPositive: 'Бюджет должен быть положительным числом',
        deadlineFuture: 'Срок должен быть в будущем',
        priorities: {
          low: 'Низкий приоритет',
          medium: 'Средний приоритет',
          high: 'Высокий приоритет',
          critical: 'Срочно',
        },
        selectMachine: 'Выберите оборудование...',
        requestTitle: 'Название заявки',
        titlePlaceholder: 'Кратко опишите проблему',
        description: 'Описание',
        descriptionPlaceholder: 'Подробно опишите проблему...',
        characters: 'символов',
        priority: 'Приоритет',
        machine: 'Оборудование',
        loadingMachines: 'Загрузка оборудования...',
        noMachines: 'Оборудование не найдено',
        noMachinesDesc: 'Перед созданием заявки на ремонт нужно добавить оборудование в базу.',
        addMachine: 'Добавить оборудование',
        location: 'Местоположение',
        locationPlaceholder: 'Где находится оборудование?',
        budget: 'Бюджет (необязательно)',
        deadline: 'Срок (необязательно)',
        attachments: 'Вложения (необязательно)',
        filesSelected: 'файл(ов) выбрано',
        machineFormTitle: 'Добавить оборудование на модерацию',
        manufacturer: 'Производитель',
        manufacturerPlaceholder: 'Например, HAAS',
        country: 'Страна',
        countryPlaceholder: 'Например, Германия',
        model: 'Модель',
        modelPlaceholder: 'Например, VF-2',
        year: 'Год',
        serialNumber: 'Серийный номер',
        serialPlaceholder: 'Например, SN123456',
        machineDescription: 'Описание оборудования (необязательно)',
        machineDescriptionPlaceholder: 'Кратко опишите оборудование...',
        submitMachine: 'Отправить на модерацию',
        machineSubmitted: 'Оборудование отправлено на модерацию. После подтверждения модератором его можно будет выбрать в заявке.',
        machineValidationRequired: 'Заполните это поле',
        machineTextLength: 'Поле должно быть от 2 до 100 символов',
        machineMaxLength: 'Поле должно быть не длиннее 100 символов',
        machineDescriptionLength: 'Описание должно быть не длиннее 1000 символов',
        machineYearInvalid: `Год должен быть от 1900 до ${currentYear + 1}`,
        cancel: 'Отмена',
        submit: 'Создать заявку',
      };

  const handleInputChange = <K extends keyof CreateRequestData>(field: K, value: CreateRequestData[K]) => {
    setFormData(prev => ({ ...prev, [field]: value }));
    // Clear error when user starts typing
    if (errors[field]) {
      setErrors(prev => ({ ...prev, [field]: '' }));
    }
  };

  const handleFileChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const files = Array.from(e.target.files || []);
    setFormData(prev => ({ ...prev, attachments: files }));
  };

  const handleMachineInputChange = <K extends keyof CreateMachineData>(field: K, value: CreateMachineData[K]) => {
    setNewMachine(prev => ({ ...prev, [field]: value }));
    setMachineNotice('');
    if (machineErrors[field]) {
      setMachineErrors(prev => ({ ...prev, [field]: '' }));
    }
  };

  const validateMachineForm = () => {
    const nextErrors: Record<string, string> = {};
    const manufacturer = newMachine.manufacturer.trim();
    const country = newMachine.country.trim();
    const model = newMachine.model.trim();
    const serialNumber = newMachine.serial_number.trim();
    const description = newMachine.description?.trim() ?? '';

    if (!manufacturer) {
      nextErrors.manufacturer = text.machineValidationRequired;
    } else if (
      manufacturer.length < MACHINE_TEXT_MIN_LENGTH ||
      manufacturer.length > MACHINE_TEXT_MAX_LENGTH
    ) {
      nextErrors.manufacturer = text.machineTextLength;
    }
    if (!country) {
      nextErrors.country = text.machineValidationRequired;
    } else if (country.length < MACHINE_TEXT_MIN_LENGTH || country.length > MACHINE_TEXT_MAX_LENGTH) {
      nextErrors.country = text.machineTextLength;
    }
    if (!model) {
      nextErrors.model = text.machineValidationRequired;
    } else if (model.length > MACHINE_TEXT_MAX_LENGTH) {
      nextErrors.model = text.machineMaxLength;
    }
    if (!serialNumber) {
      nextErrors.serial_number = text.machineValidationRequired;
    } else if (serialNumber.length > MACHINE_TEXT_MAX_LENGTH) {
      nextErrors.serial_number = text.machineMaxLength;
    }
    if (!newMachine.year || newMachine.year < 1900 || newMachine.year > currentYear + 1) {
      nextErrors.year = text.machineYearInvalid;
    }
    if (description.length > MACHINE_DESCRIPTION_MAX_LENGTH) {
      nextErrors.description = text.machineDescriptionLength;
    }
    setMachineErrors(nextErrors);
    return Object.keys(nextErrors).length === 0;
  };

  const handleCreateMachine = async () => {
    if (!validateMachineForm()) return;

    await createMachineMutation.mutateAsync(newMachine);
    setMachineNotice(text.machineSubmitted);
    setShowMachineForm(false);
    setNewMachine({
      manufacturer: '',
      country: '',
      model: '',
      year: currentYear,
      serial_number: '',
      description: '',
      attachments: [],
    });
  };

  const validateForm = (): boolean => {
    const newErrors: Record<string, string> = {};

    if (!formData.title.trim()) {
      newErrors.title = text.titleRequired;
    } else if (formData.title.trim().length < 5 || formData.title.trim().length > 200) {
      newErrors.title = text.titleLength;
    }

    if (!formData.description.trim()) {
      newErrors.description = text.descriptionRequired;
    } else if (formData.description.trim().length < 10 || formData.description.trim().length > 2000) {
      newErrors.description = text.descriptionLength;
    }

    if (!formData.machineId) {
      newErrors.machineId = text.machineRequired;
    }

    if (!formData.location.trim()) {
      newErrors.location = text.locationRequired;
    } else if (formData.location.trim().length < 5 || formData.location.trim().length > 500) {
      newErrors.location = text.locationLength;
    }

    if (formData.budget !== undefined && formData.budget < 0) {
      newErrors.budget = text.budgetPositive;
    }

    if (formData.deadline) {
      const deadlineDate = new Date(formData.deadline);
      const now = new Date();
      if (deadlineDate <= now) {
        newErrors.deadline = text.deadlineFuture;
      }
    }

    setErrors(newErrors);
    return Object.keys(newErrors).length === 0;
  };

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    
    if (!validateForm()) {
      return;
    }

    onSubmit(formData);
  };

  const priorityOptions = [
    { value: 'low', label: text.priorities.low },
    { value: 'medium', label: text.priorities.medium },
    { value: 'high', label: text.priorities.high },
    { value: 'critical', label: text.priorities.critical },
  ];

  // Create machine options for dropdown
  const machineOptions = machinesData?.items?.map(machine => ({
    value: machine.id.toString(),
    label: `${machine.manufacturer} ${machine.model} (${machine.year}) - ${machine.serial_number}`,
  })) || [];

  // Add empty option at the beginning
  const allMachineOptions = [
    { value: '', label: text.selectMachine },
    ...machineOptions,
  ];

  return (
    <form onSubmit={handleSubmit} className="space-y-6 px-6 pb-6 pt-6 sm:px-8">
      <div className="space-y-4">
        <Input
          label={text.requestTitle}
          placeholder={text.titlePlaceholder}
          value={formData.title}
          onChange={(e) => handleInputChange('title', e.target.value)}
          error={errors.title}
          required
        />

        <div>
          <label className="block text-sm font-medium text-text-light dark:text-text-dark mb-2">
            {text.description} *
          </label>
          <textarea
            className="w-full px-3 py-2 border border-border-light dark:border-border-dark rounded-lg
                     bg-background-light dark:bg-background-dark
                     text-text-light dark:text-text-dark
                     focus:ring-2 focus:ring-primary focus:border-transparent
                     placeholder-text-muted-light dark:placeholder-text-muted-dark
                     resize-none"
            rows={4}
            placeholder={text.descriptionPlaceholder}
            value={formData.description}
            onChange={(e) => handleInputChange('description', e.target.value)}
            maxLength={2000}
            required
          />
          {errors.description && (
            <p className="mt-1 text-sm text-error">{errors.description}</p>
          )}
          <p className="mt-1 text-xs text-text-muted-light dark:text-text-muted-dark">
            {formData.description?.length || 0}/2000 {text.characters}
          </p>
        </div>

        <Select
          label={text.priority}
          value={formData.priority}
          onValueChange={(value) => handleInputChange('priority', value as CreateRequestData['priority'])}
          options={priorityOptions}
        />

        <Select
          label={`${text.machine} *`}
          placeholder={text.selectMachine}
          value={formData.machineId?.toString() || ''}
          onValueChange={(value) => handleInputChange('machineId', value ? parseInt(value) : undefined)}
          options={allMachineOptions}
          error={errors.machineId}
          disabled={machinesLoading}
        />

        {!machinesLoading && (
          <button
            type="button"
            onClick={() => setShowMachineForm(prev => !prev)}
            className="inline-flex items-center gap-1 text-sm font-medium text-primary hover:underline"
          >
            <span className="material-symbols-outlined text-base">add</span>
            {text.addMachine}
          </button>
        )}

        {machinesLoading && (
          <p className="text-sm text-text-muted-light dark:text-text-muted-dark">
            {text.loadingMachines}
          </p>
        )}

        {!machinesLoading && machineOptions.length === 0 && (
          <div className="p-4 bg-warning/10 border border-warning/20 rounded-lg">
            <div className="flex items-start gap-3">
              <span className="material-symbols-outlined text-warning text-xl">info</span>
              <div className="flex-1">
                <p className="text-sm font-medium text-text-light dark:text-text-dark mb-1">
                  {text.noMachines}
                </p>
                <p className="text-sm text-text-muted-light dark:text-text-muted-dark">
                  {text.noMachinesDesc}
                </p>
              </div>
            </div>
          </div>
        )}

        {machineNotice && (
          <div className="rounded-lg border border-success/20 bg-success/10 px-4 py-3 text-sm text-success">
            {machineNotice}
          </div>
        )}

        {showMachineForm && (
          <div className="rounded-lg border border-primary/30 bg-primary/5 p-4">
            <h3 className="mb-4 text-sm font-semibold text-text-light dark:text-text-dark">
              {text.machineFormTitle}
            </h3>
            <div className="grid grid-cols-1 gap-4 md:grid-cols-2">
              <Input
                label={text.manufacturer}
                placeholder={text.manufacturerPlaceholder}
                value={newMachine.manufacturer}
                onChange={(e) => handleMachineInputChange('manufacturer', e.target.value)}
                error={machineErrors.manufacturer}
                minLength={MACHINE_TEXT_MIN_LENGTH}
                maxLength={MACHINE_TEXT_MAX_LENGTH}
                required
              />
              <Input
                label={text.country}
                placeholder={text.countryPlaceholder}
                value={newMachine.country}
                onChange={(e) => handleMachineInputChange('country', e.target.value)}
                error={machineErrors.country}
                minLength={MACHINE_TEXT_MIN_LENGTH}
                maxLength={MACHINE_TEXT_MAX_LENGTH}
                required
              />
              <Input
                label={text.model}
                placeholder={text.modelPlaceholder}
                value={newMachine.model}
                onChange={(e) => handleMachineInputChange('model', e.target.value)}
                error={machineErrors.model}
                maxLength={MACHINE_TEXT_MAX_LENGTH}
                required
              />
              <Input
                label={text.year}
                type="number"
                min={1900}
                max={currentYear + 1}
                value={newMachine.year.toString()}
                onChange={(e) => handleMachineInputChange('year', e.target.value ? Number(e.target.value) : currentYear)}
                error={machineErrors.year}
                required
              />
              <Input
                label={text.serialNumber}
                placeholder={text.serialPlaceholder}
                value={newMachine.serial_number}
                onChange={(e) => handleMachineInputChange('serial_number', e.target.value)}
                error={machineErrors.serial_number}
                maxLength={MACHINE_TEXT_MAX_LENGTH}
                required
              />
            </div>
            <div className="mt-4">
              <label className="mb-2 block text-sm font-medium text-text-light dark:text-text-dark">
                {text.machineDescription}
              </label>
              <textarea
                className="w-full resize-none rounded-lg border border-border-light bg-background-light px-3 py-2 text-sm text-text-light transition-colors placeholder:text-text-muted-light focus:border-transparent focus:ring-2 focus:ring-primary dark:border-border-dark dark:bg-background-dark dark:text-text-dark dark:placeholder-text-muted-dark"
                rows={3}
                placeholder={text.machineDescriptionPlaceholder}
                value={newMachine.description || ''}
                onChange={(e) => handleMachineInputChange('description', e.target.value)}
                maxLength={MACHINE_DESCRIPTION_MAX_LENGTH}
              />
              {machineErrors.description && (
                <p className="mt-1 text-sm text-error">{machineErrors.description}</p>
              )}
            </div>
            <div className="mt-4 flex justify-end">
              <Button
                type="button"
                onClick={handleCreateMachine}
                isLoading={createMachineMutation.isPending}
                leftIcon={<span className="material-symbols-outlined text-sm">send</span>}
              >
                {text.submitMachine}
              </Button>
            </div>
          </div>
        )}

        <Input
          label={text.location}
          placeholder={text.locationPlaceholder}
          value={formData.location}
          onChange={(e) => handleInputChange('location', e.target.value)}
          error={errors.location}
          required
        />

        <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
          <Input
            label={text.budget}
            type="number"
            placeholder="0.00"
            value={formData.budget?.toString() || ''}
            onChange={(e) => handleInputChange('budget', e.target.value ? parseFloat(e.target.value) : undefined)}
            error={errors.budget}
            leftIcon={<span className="text-sm">₸</span>}
          />

          <Input
            label={text.deadline}
            type="datetime-local"
            value={formData.deadline || ''}
            onChange={(e) => handleInputChange('deadline', e.target.value || undefined)}
            error={errors.deadline}
          />
        </div>

        <div>
          <label className="block text-sm font-medium text-text-light dark:text-text-dark mb-2">
            {text.attachments}
          </label>
          <input
            type="file"
            multiple
            accept="image/*,.pdf,.doc,.docx"
            onChange={handleFileChange}
            className="w-full px-3 py-2 border border-border-light dark:border-border-dark rounded-lg 
                     bg-background-light dark:bg-background-dark 
                     text-text-light dark:text-text-dark
                     file:mr-4 file:py-2 file:px-4 file:rounded-lg file:border-0
                     file:text-sm file:font-medium file:bg-primary file:text-white
                     hover:file:bg-primary/90"
          />
          {formData.attachments && formData.attachments.length > 0 && (
            <div className="mt-2">
              <p className="text-sm text-text-muted-light dark:text-text-muted-dark">
                {formData.attachments.length} {text.filesSelected}
              </p>
              <ul className="mt-1 text-xs text-text-muted-light dark:text-text-muted-dark">
                {formData.attachments.map((file, index) => (
                  <li key={index}>• {file.name}</li>
                ))}
              </ul>
            </div>
          )}
        </div>
      </div>

      <div className="flex gap-3 justify-end pt-4 border-t border-border-light dark:border-border-dark">
        <Button
          type="button"
          variant="outline"
          onClick={onCancel}
          disabled={isLoading}
        >
          {text.cancel}
        </Button>
        <Button
          type="submit"
          isLoading={isLoading}
          disabled={isLoading || machinesLoading || machineOptions.length === 0}
          leftIcon={<span className="material-symbols-outlined text-sm">send</span>}
        >
          {text.submit}
        </Button>
      </div>
    </form>
  );
}
