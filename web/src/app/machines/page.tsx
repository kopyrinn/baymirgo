'use client';

import { useState } from 'react';
import { useAuth } from '@/contexts/AuthContext';
import { useLanguage } from '@/contexts/LanguageContext';
import { Layout } from '@/components/layout';
import { Card, CardHeader, CardContent, Button, Badge, Tabs, TabsList, TabsTrigger, TabsContent, Input, Modal, FileUpload } from '@/components/ui';
import { useApproveMachine, useArchiveMachine, useCreateMachineWithFiles, useMachines, useRestoreMachine } from '@/hooks';
import { MachineFilters } from '@/types';

interface CreateMachineForm {
  manufacturer: string;
  country: string;
  model: string;
  year: number | '';
  serial_number: string;
  description: string;
  attachments: File[];
}

const emptyMachineForm: CreateMachineForm = {
  manufacturer: '',
  country: '',
  model: '',
  year: '',
  serial_number: '',
  description: '',
  attachments: [],
};

export default function MachinesPage() {
  const { user } = useAuth();
  const { t, language } = useLanguage();
  const [filters, setFilters] = useState<MachineFilters>({});
  const isAdmin = user?.role === 'admin';
  const approvedFilters: MachineFilters = { ...filters, approval_status: 'approved' };
  const pendingFilters: MachineFilters = { ...filters, archived: false, approval_status: 'pending' };
  const moderationText = language === 'kz'
    ? {
        pending: 'Модерацияда',
        pendingEmpty: 'Модерацияда жабдық жоқ',
        approve: 'Растау',
        approved: 'Расталған',
      }
    : {
        pending: 'На модерации',
        pendingEmpty: 'Нет оборудования на модерации',
        approve: 'Подтвердить',
        approved: 'Подтверждено',
      };

  const { data: machines, isLoading, error } = useMachines(1, 20, approvedFilters);
  const { data: pendingMachinesData, isLoading: pendingMachinesLoading } = useMachines(1, 100, pendingFilters);
  const archiveMachineMutation = useArchiveMachine();
  const restoreMachineMutation = useRestoreMachine();
  const approveMachineMutation = useApproveMachine();
  const createMachineMutation = useCreateMachineWithFiles();

  const [showCreateModal, setShowCreateModal] = useState(false);
  const [createFormData, setCreateFormData] = useState<CreateMachineForm>(emptyMachineForm);
  const [createErrors, setCreateErrors] = useState<Record<string, string>>({});

  const createModalText = language === 'kz'
    ? {
        title: 'Жабдықты модерацияға жіберу',
        description: 'Жабдық деректерін енгізіңіз. Модератор растағаннан кейін ол базада көрінеді.',
        manufacturerPlaceholder: 'Мысалы, HAAS',
        countryPlaceholder: 'Мысалы, Германия',
        modelPlaceholder: 'Мысалы, VF-2',
        yearPlaceholder: '2020',
        serialPlaceholder: 'Мысалы, SN123456',
        descriptionLabel: 'Сипаттама',
        descriptionPlaceholder: 'Жабдықты сипаттаңыз...',
        attachments: 'Қосымшалар (міндетті емес)',
        cancel: 'Болдырмау',
        submit: 'Модерацияға жіберу',
        validationRequired: 'Бұл өрісті толтырыңыз',
        yearInvalid: 'Жыл дұрыс емес',
      }
    : {
        title: 'Добавить оборудование на модерацию',
        description: 'Заполните данные оборудования. После подтверждения модератором оно появится в базе.',
        manufacturerPlaceholder: 'Например, HAAS',
        countryPlaceholder: 'Например, Германия',
        modelPlaceholder: 'Например, VF-2',
        yearPlaceholder: '2020',
        serialPlaceholder: 'Например, SN123456',
        descriptionLabel: 'Описание',
        descriptionPlaceholder: 'Опишите оборудование...',
        attachments: 'Вложения (необязательно)',
        cancel: 'Отмена',
        submit: 'Отправить на модерацию',
        validationRequired: 'Заполните это поле',
        yearInvalid: 'Некорректный год',
      };

  const breadcrumbs = [
    { label: t.common.home, href: '/dashboard', icon: <span className="material-symbols-outlined text-sm">home</span> },
    { label: t.machines.title },
  ];

  const handleCreateMachine = () => {
    setCreateFormData(emptyMachineForm);
    setCreateErrors({});
    setShowCreateModal(true);
  };

  const handleCloseCreateModal = () => {
    if (createMachineMutation.isPending) return;
    setShowCreateModal(false);
    setCreateFormData(emptyMachineForm);
    setCreateErrors({});
  };

  const handleCreateFieldChange = <K extends keyof CreateMachineForm>(field: K, value: CreateMachineForm[K]) => {
    setCreateFormData(prev => ({ ...prev, [field]: value }));
    if (createErrors[field as string]) {
      setCreateErrors(prev => {
        const next = { ...prev };
        delete next[field as string];
        return next;
      });
    }
  };

  const validateCreateForm = (): boolean => {
    const errs: Record<string, string> = {};
    if (!createFormData.manufacturer.trim()) errs.manufacturer = createModalText.validationRequired;
    if (!createFormData.country.trim()) errs.country = createModalText.validationRequired;
    if (!createFormData.model.trim()) errs.model = createModalText.validationRequired;
    if (!createFormData.serial_number.trim()) errs.serial_number = createModalText.validationRequired;
    if (!createFormData.description.trim()) errs.description = createModalText.validationRequired;
    const currentYear = new Date().getFullYear();
    if (!createFormData.year || createFormData.year < 1900 || createFormData.year > currentYear + 1) {
      errs.year = createModalText.yearInvalid;
    }
    setCreateErrors(errs);
    return Object.keys(errs).length === 0;
  };

  const handleCreateSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!validateCreateForm()) return;

    try {
      await createMachineMutation.mutateAsync({
        data: {
          manufacturer: createFormData.manufacturer.trim(),
          country: createFormData.country.trim(),
          model: createFormData.model.trim(),
          year: Number(createFormData.year),
          serial_number: createFormData.serial_number.trim(),
          description: createFormData.description.trim(),
        },
        files: createFormData.attachments,
      });
      setShowCreateModal(false);
      setCreateFormData(emptyMachineForm);
      setCreateErrors({});
    } catch (error) {
      console.error('Failed to create machine:', error);
    }
  };

  const handleArchive = async (id: number) => {
    try {
      await archiveMachineMutation.mutateAsync(id);
    } catch (error) {
      console.error('Failed to archive machine:', error);
    }
  };

  const handleRestore = async (id: number) => {
    try {
      await restoreMachineMutation.mutateAsync(id);
    } catch (error) {
      console.error('Failed to restore machine:', error);
    }
  };

  const handleApprove = async (id: number) => {
    try {
      await approveMachineMutation.mutateAsync(id);
    } catch (error) {
      console.error('Failed to approve machine:', error);
    }
  };

  const handleFilterChange = <K extends keyof MachineFilters>(key: K, value: MachineFilters[K]) => {
    setFilters(prev => ({ ...prev, [key]: value }));
  };

  const clearFilters = () => {
    setFilters({});
  };

  const activeMachines = machines?.items?.filter(m => !m.archived) || [];
  const archivedMachines = machines?.items?.filter(m => m.archived) || [];
  const pendingMachines = pendingMachinesData?.items || [];

  const canCreateMachine =
    user?.role === 'admin' || user?.role === 'engineer' || user?.role === 'customer';

  return (
    <Layout title={t.machines.title} breadcrumbs={breadcrumbs}>
      <div className="space-y-6">
        {/* Filters */}
        <Card>
          <CardHeader>
            <h3 className="text-lg font-semibold text-text-light dark:text-text-dark">
              {t.machines.filters}
            </h3>
          </CardHeader>
          <CardContent>
            <div className="grid grid-cols-1 md:grid-cols-4 gap-4">
              <Input
                placeholder={t.machines.manufacturer}
                value={filters.manufacturer || ''}
                onChange={(e) => handleFilterChange('manufacturer', e.target.value)}
              />
              <Input
                placeholder={t.machines.country}
                value={filters.country || ''}
                onChange={(e) => handleFilterChange('country', e.target.value)}
              />
              <Input
                placeholder={t.machines.model}
                value={filters.model || ''}
                onChange={(e) => handleFilterChange('model', e.target.value)}
              />
              <div className="flex gap-2">
                <Input
                  type="number"
                  placeholder={t.machines.yearFrom}
                  value={filters.year_from || ''}
                  onChange={(e) => handleFilterChange('year_from', e.target.value ? parseInt(e.target.value) : undefined)}
                />
                <Input
                  type="number"
                  placeholder={t.machines.yearTo}
                  value={filters.year_to || ''}
                  onChange={(e) => handleFilterChange('year_to', e.target.value ? parseInt(e.target.value) : undefined)}
                />
              </div>
            </div>
            <div className="mt-4 flex justify-end">
              <Button variant="outline" onClick={clearFilters}>
                {t.machines.clearFilters}
              </Button>
            </div>
          </CardContent>
        </Card>

        {/* Statistics */}
        <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
          <Card>
            <CardContent className="p-6">
              <div className="flex items-center justify-between">
                <div>
                  <p className="text-sm text-text-muted-light dark:text-text-muted-dark">{t.machines.total}</p>
                  <p className="text-2xl font-bold text-text-light dark:text-text-dark">
                    {machines?.total || 0}
                  </p>
                </div>
                <div className="h-12 w-12 bg-primary/10 rounded-full flex items-center justify-center">
                  <span className="material-symbols-outlined text-primary text-xl">precision_manufacturing</span>
                </div>
              </div>
            </CardContent>
          </Card>

          <Card>
            <CardContent className="p-6">
              <div className="flex items-center justify-between">
                <div>
                  <p className="text-sm text-text-muted-light dark:text-text-muted-dark">{t.machines.active}</p>
                  <p className="text-2xl font-bold text-text-light dark:text-text-dark">
                    {activeMachines.length}
                  </p>
                </div>
                <div className="h-12 w-12 bg-success/10 rounded-full flex items-center justify-center">
                  <span className="material-symbols-outlined text-success text-xl">check_circle</span>
                </div>
              </div>
            </CardContent>
          </Card>

          <Card>
            <CardContent className="p-6">
              <div className="flex items-center justify-between">
                <div>
                  <p className="text-sm text-text-muted-light dark:text-text-muted-dark">{t.machines.archived}</p>
                  <p className="text-2xl font-bold text-text-light dark:text-text-dark">
                    {archivedMachines.length}
                  </p>
                </div>
                <div className="h-12 w-12 bg-warning/10 rounded-full flex items-center justify-center">
                  <span className="material-symbols-outlined text-warning text-xl">archive</span>
                </div>
              </div>
            </CardContent>
          </Card>
        </div>

        {/* Machines List */}
        <Card>
          <CardHeader>
            <div className="flex items-center justify-between gap-4">
              <h3 className="text-lg font-semibold text-text-light dark:text-text-dark">
                {t.machines.title}
              </h3>
              {canCreateMachine && (
                <Button
                  onClick={handleCreateMachine}
                  leftIcon={<span className="material-symbols-outlined text-sm">add</span>}
                >
                  {t.machines.addMachine}
                </Button>
              )}
            </div>
          </CardHeader>
          <CardContent>
            <Tabs defaultValue="active" className="w-full">
              <TabsList className={`grid w-full ${isAdmin ? 'grid-cols-3' : 'grid-cols-2'}`}>
                <TabsTrigger value="active">
                  {t.machines.active} ({activeMachines.length})
                </TabsTrigger>
                <TabsTrigger value="archived">
                  {t.machines.archived} ({archivedMachines.length})
                </TabsTrigger>
                {isAdmin && (
                  <TabsTrigger value="pending">
                    {moderationText.pending} ({pendingMachines.length})
                  </TabsTrigger>
                )}
              </TabsList>

              <TabsContent value="active" className="mt-6">
                {isLoading ? (
                  <div className="text-center py-8">
                    <p className="text-text-muted-light dark:text-text-muted-dark">{t.common.loading}</p>
                  </div>
                ) : error ? (
                  <div className="text-center py-8">
                    <p className="text-error">Failed to load machines</p>
                  </div>
                ) : activeMachines.length === 0 ? (
                  <div className="text-center py-8">
                    <div className="h-16 w-16 bg-primary/10 rounded-full flex items-center justify-center mx-auto mb-4">
                      <span className="material-symbols-outlined text-primary text-2xl">precision_manufacturing</span>
                    </div>
                    <h3 className="text-lg font-semibold text-text-light dark:text-text-dark mb-2">
                      {t.machines.noActive}
                    </h3>
                    <p className="text-text-muted-light dark:text-text-muted-dark mb-6">
                      {t.machines.noActiveDesc}
                    </p>
                    {(user?.role === 'admin' || user?.role === 'engineer' || user?.role === 'customer') && (
                      <Button onClick={handleCreateMachine}>
                        {t.machines.addMachine}
                      </Button>
                    )}
                  </div>
                ) : (
                  <div className="space-y-4">
                    {activeMachines.map((machine) => (
                      <div key={machine.id} className="border border-border-light dark:border-border-dark rounded-lg p-4">
                        <div className="flex items-start justify-between">
                          <div className="flex-1">
                            <div className="flex items-center gap-3 mb-2">
                              <h4 className="font-semibold text-text-light dark:text-text-dark">
                                {machine.manufacturer} {machine.model}
                              </h4>
                              <Badge variant="secondary">{machine.year}</Badge>
                              <Badge variant="outline">{machine.country}</Badge>
                            </div>
                            <p className="text-sm text-text-muted-light dark:text-text-muted-dark mb-2">
                              {t.machines.serialNumber}: {machine.serial_number}
                            </p>
                            {machine.description && (
                              <p className="text-sm text-text-light dark:text-text-dark">
                                {machine.description}
                              </p>
                            )}
                          </div>
                          <div className="flex gap-2">
                            {(user?.role === 'admin' || user?.role === 'customer') && (
                              <Button
                                variant="outline"
                                size="sm"
                                onClick={() => handleArchive(machine.id)}
                                isLoading={archiveMachineMutation.isPending}
                              >
                                {t.common.archive}
                              </Button>
                            )}
                          </div>
                        </div>
                      </div>
                    ))}
                  </div>
                )}
              </TabsContent>

              <TabsContent value="archived" className="mt-6">
                {archivedMachines.length === 0 ? (
                  <div className="text-center py-8">
                    <p className="text-text-muted-light dark:text-text-muted-dark">
                      {t.machines.noArchived}
                    </p>
                  </div>
                ) : (
                  <div className="space-y-4">
                    {archivedMachines.map((machine) => (
                      <div key={machine.id} className="border border-border-light dark:border-border-dark rounded-lg p-4 opacity-75">
                        <div className="flex items-start justify-between">
                          <div className="flex-1">
                            <div className="flex items-center gap-3 mb-2">
                              <h4 className="font-semibold text-text-light dark:text-text-dark">
                                {machine.manufacturer} {machine.model}
                              </h4>
                              <Badge variant="secondary">{machine.year}</Badge>
                              <Badge variant="outline">{machine.country}</Badge>
                              <Badge variant="warning">{t.common.archive}d</Badge>
                            </div>
                            <p className="text-sm text-text-muted-light dark:text-text-muted-dark mb-2">
                              {t.machines.serialNumber}: {machine.serial_number}
                            </p>
                            {machine.description && (
                              <p className="text-sm text-text-light dark:text-text-dark">
                                {machine.description}
                              </p>
                            )}
                          </div>
                          <div className="flex gap-2">
                            {(user?.role === 'admin' || user?.role === 'customer') && (
                              <Button
                                variant="outline"
                                size="sm"
                                onClick={() => handleRestore(machine.id)}
                                isLoading={restoreMachineMutation.isPending}
                              >
                                {t.common.restore}
                              </Button>
                            )}
                          </div>
                        </div>
                      </div>
                    ))}
                  </div>
                )}
              </TabsContent>

              {isAdmin && (
                <TabsContent value="pending" className="mt-6">
                  {pendingMachinesLoading ? (
                    <div className="text-center py-8">
                      <p className="text-text-muted-light dark:text-text-muted-dark">{t.common.loading}</p>
                    </div>
                  ) : pendingMachines.length === 0 ? (
                    <div className="text-center py-8">
                      <p className="text-text-muted-light dark:text-text-muted-dark">
                        {moderationText.pendingEmpty}
                      </p>
                    </div>
                  ) : (
                    <div className="space-y-4">
                      {pendingMachines.map((machine) => (
                        <div key={machine.id} className="border border-warning/30 rounded-lg p-4 bg-warning/5">
                          <div className="flex flex-col gap-4 md:flex-row md:items-start md:justify-between">
                            <div className="flex-1">
                              <div className="flex flex-wrap items-center gap-3 mb-2">
                                <h4 className="font-semibold text-text-light dark:text-text-dark">
                                  {machine.manufacturer} {machine.model}
                                </h4>
                                <Badge variant="secondary">{machine.year}</Badge>
                                <Badge variant="outline">{machine.country}</Badge>
                                <Badge variant="warning">{moderationText.pending}</Badge>
                              </div>
                              <p className="text-sm text-text-muted-light dark:text-text-muted-dark mb-2">
                                {t.machines.serialNumber}: {machine.serial_number}
                              </p>
                              {machine.description && (
                                <p className="text-sm text-text-light dark:text-text-dark">
                                  {machine.description}
                                </p>
                              )}
                            </div>
                            <Button
                              size="sm"
                              onClick={() => handleApprove(machine.id)}
                              isLoading={approveMachineMutation.isPending}
                              leftIcon={<span className="material-symbols-outlined text-sm">check</span>}
                            >
                              {moderationText.approve}
                            </Button>
                          </div>
                        </div>
                      ))}
                    </div>
                  )}
                </TabsContent>
              )}
            </Tabs>
          </CardContent>
        </Card>
      </div>

      <Modal
        isOpen={showCreateModal}
        onClose={handleCloseCreateModal}
        title={createModalText.title}
        description={createModalText.description}
        size="lg"
      >
        <form onSubmit={handleCreateSubmit} className="space-y-6 p-6">
          <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
            <Input
              label={t.machines.manufacturer}
              placeholder={createModalText.manufacturerPlaceholder}
              value={createFormData.manufacturer}
              onChange={(e) => handleCreateFieldChange('manufacturer', e.target.value)}
              error={createErrors.manufacturer}
              required
            />
            <Input
              label={t.machines.country}
              placeholder={createModalText.countryPlaceholder}
              value={createFormData.country}
              onChange={(e) => handleCreateFieldChange('country', e.target.value)}
              error={createErrors.country}
              required
            />
            <Input
              label={t.machines.model}
              placeholder={createModalText.modelPlaceholder}
              value={createFormData.model}
              onChange={(e) => handleCreateFieldChange('model', e.target.value)}
              error={createErrors.model}
              required
            />
            <Input
              label={t.machines.year}
              type="number"
              min={1900}
              max={new Date().getFullYear() + 1}
              placeholder={createModalText.yearPlaceholder}
              value={createFormData.year === '' ? '' : createFormData.year.toString()}
              onChange={(e) => handleCreateFieldChange('year', e.target.value === '' ? '' : Number(e.target.value))}
              error={createErrors.year}
              required
            />
            <div className="md:col-span-2">
              <Input
                label={t.machines.serialNumber}
                placeholder={createModalText.serialPlaceholder}
                value={createFormData.serial_number}
                onChange={(e) => handleCreateFieldChange('serial_number', e.target.value)}
                error={createErrors.serial_number}
                required
              />
            </div>
          </div>

          <div>
            <label className="block text-sm font-medium text-text-light dark:text-text-dark mb-2">
              {createModalText.descriptionLabel} <span className="text-error">*</span>
            </label>
            <textarea
              rows={3}
              maxLength={1000}
              value={createFormData.description}
              onChange={(e) => handleCreateFieldChange('description', e.target.value)}
              placeholder={createModalText.descriptionPlaceholder}
              className="w-full resize-none rounded-lg border border-border-light bg-background-light px-3 py-2 text-sm text-text-light placeholder:text-text-muted-light focus:border-transparent focus:ring-2 focus:ring-primary dark:border-border-dark dark:bg-background-dark dark:text-text-dark dark:placeholder-text-muted-dark"
              required
            />
            {createErrors.description && (
              <p className="mt-1 text-sm text-error">{createErrors.description}</p>
            )}
          </div>

          <div>
            <label className="block text-sm font-medium text-text-light dark:text-text-dark mb-2">
              {createModalText.attachments}
            </label>
            <FileUpload
              files={createFormData.attachments}
              onFilesChange={(files) => handleCreateFieldChange('attachments', files)}
              maxFiles={10}
              maxSize={10}
              acceptedTypes={['image/*', 'application/pdf', '.doc', '.docx', '.txt']}
            />
          </div>

          <div className="flex justify-end gap-3 border-t border-border-light dark:border-border-dark pt-4">
            <Button
              type="button"
              variant="outline"
              onClick={handleCloseCreateModal}
              disabled={createMachineMutation.isPending}
            >
              {createModalText.cancel}
            </Button>
            <Button
              type="submit"
              isLoading={createMachineMutation.isPending}
              leftIcon={<span className="material-symbols-outlined text-sm">send</span>}
            >
              {createModalText.submit}
            </Button>
          </div>
        </form>
      </Modal>
    </Layout>
  );
}
