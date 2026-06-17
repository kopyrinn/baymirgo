'use client';

import { type ChangeEvent, useEffect, useRef, useState } from 'react';
import { useAuth } from '@/contexts/AuthContext';
import { useLanguage } from '@/contexts/LanguageContext';
import { Layout } from '@/components/layout';
import { Card, CardHeader, CardContent, Badge, Button, Input } from '@/components/ui';
import EngineerPortfolioGallery, {
  PendingPortfolioPhoto,
} from '@/components/profile/EngineerPortfolioGallery';
import EngineerEquipmentPicker from '@/components/profile/EngineerEquipmentPicker';
import { AuthService } from '@/services/auth';
import {
  RepairHistoryRecord,
  RepairHistoryService,
  RepairHistoryStats,
} from '@/services/repairHistories';
import { MachineService } from '@/services/machines';
import {
  useDeleteEngineerPortfolioFile,
  useEngineerPortfolioFiles,
  useUploadEngineerPortfolioFiles,
} from '@/hooks/useEngineerPortfolioFiles';
import { User } from '@/types';
import { parseEngineerEquipment } from '@/lib/engineer-equipment';

interface EngineerInsights {
  stats: RepairHistoryStats | null;
  recentRepairs: RepairHistoryRecord[];
  repairedMachines: string[];
}

interface ProfileFormState {
  firstName: string;
  lastName: string;
  phone: string;
  company: string;
  experienceYears: string;
  specialization: string;
  primaryEquipment: string;
  workTypes: string;
  knownMachines: string;
}

const emptyEngineerInsights: EngineerInsights = {
  stats: null,
  recentRepairs: [],
  repairedMachines: [],
};

export default function ProfilePage() {
  const { user, updateProfile, refreshUser } = useAuth();
  const { t } = useLanguage();
  const [editMode, setEditMode] = useState(false);
  const [isSaving, setIsSaving] = useState(false);
  const [isChangingPassword, setIsChangingPassword] = useState(false);
  const [saveMessage, setSaveMessage] = useState('');
  const [saveError, setSaveError] = useState('');
  const [portfolioMessage, setPortfolioMessage] = useState('');
  const [portfolioError, setPortfolioError] = useState('');
  const [passwordMessage, setPasswordMessage] = useState('');
  const [passwordError, setPasswordError] = useState('');
  const [isLoadingEngineerInsights, setIsLoadingEngineerInsights] = useState(false);
  const [pendingPortfolioPhotos, setPendingPortfolioPhotos] = useState<PendingPortfolioPhoto[]>([]);
  const [deletingPortfolioIds, setDeletingPortfolioIds] = useState<number[]>([]);
  const [engineerInsights, setEngineerInsights] = useState<EngineerInsights>(emptyEngineerInsights);
  const [formState, setFormState] = useState<ProfileFormState>({
    firstName: '',
    lastName: '',
    phone: '',
    company: '',
    experienceYears: '0',
    specialization: '',
    primaryEquipment: '',
    workTypes: '',
    knownMachines: '',
  });
  const [passwordState, setPasswordState] = useState({
    currentPassword: '',
    newPassword: '',
    confirmPassword: '',
  });
  const pendingPortfolioPhotosRef = useRef<PendingPortfolioPhoto[]>([]);
  const uploadPortfolioMutation = useUploadEngineerPortfolioFiles();
  const deletePortfolioMutation = useDeleteEngineerPortfolioFile();

  const safeUser: User = user ?? {
    id: '',
    email: '',
    firstName: '',
    lastName: '',
    role: 'customer',
    createdAt: '',
    updatedAt: '',
  };

  const roleNames: Record<string, string> = {
    admin: t.roles.admin,
    customer: t.roles.customer,
    engineer: t.roles.engineer,
  };

  const breadcrumbs = [
    {
      label: t.common.home,
      href: '/dashboard',
      icon: <span className="material-symbols-outlined text-sm">home</span>,
    },
    { label: t.profile.title },
  ];

  const initials = `${safeUser.firstName?.[0] ?? ''}${safeUser.lastName?.[0] ?? ''}`.toUpperCase();
  const isEngineer = safeUser.role === 'engineer';
  const { data: portfolioPhotos = [], isLoading: isLoadingPortfolioPhotos } =
    useEngineerPortfolioFiles(user?.id);
  const memberSince = safeUser.createdAt
    ? new Date(safeUser.createdAt).toLocaleDateString('ru-RU', {
        year: 'numeric',
        month: 'long',
        day: 'numeric',
      })
    : t.profile.notSpecified;
  const knownMachineItems = parseEngineerEquipment(formState.knownMachines);

  useEffect(() => {
    if (!user) return;

    setFormState({
      firstName: user.firstName ?? '',
      lastName: user.lastName ?? '',
      phone: user.phone ?? '',
      company: user.company ?? '',
      experienceYears: String(user.experienceYears ?? 0),
      specialization: user.specialization ?? '',
      primaryEquipment: user.primaryEquipment ?? '',
      workTypes: user.workTypes ?? '',
      knownMachines: user.knownMachines ?? '',
    });
  }, [user]);

  useEffect(() => {
    pendingPortfolioPhotosRef.current = pendingPortfolioPhotos;
  }, [pendingPortfolioPhotos]);

  useEffect(() => {
    return () => {
      pendingPortfolioPhotosRef.current.forEach(photo => {
        URL.revokeObjectURL(photo.previewUrl);
      });
    };
  }, []);

  useEffect(() => {
    let isActive = true;

    const loadEngineerInsights = async () => {
      if (!user || !isEngineer || !safeUser.id) {
        setEngineerInsights(emptyEngineerInsights);
        return;
      }

      setIsLoadingEngineerInsights(true);

      try {
        const [statsResponse, historiesResponse] = await Promise.all([
          RepairHistoryService.getEngineerStats(safeUser.id),
          RepairHistoryService.listByEngineer(safeUser.id, 6),
        ]);

        const histories = historiesResponse.data?.items ?? [];
        const uniqueMachineIds = Array.from(
          new Set(histories.map(history => history.machine_id).filter(Boolean))
        );
        const machineResponses = await Promise.all(
          uniqueMachineIds.map(async machineId => {
            try {
              const response = await MachineService.getMachine(String(machineId));
              return response.data;
            } catch {
              return null;
            }
          })
        );

        if (!isActive) return;

        setEngineerInsights({
          stats: statsResponse.data ?? null,
          recentRepairs: histories,
          repairedMachines: machineResponses
            .filter((machine): machine is NonNullable<typeof machine> => Boolean(machine))
            .map(machine => `${machine.manufacturer} ${machine.model}`.trim()),
        });
      } catch (error) {
        if (!isActive) return;
        console.error('Failed to load engineer insights:', error);
        setEngineerInsights(emptyEngineerInsights);
      } finally {
        if (isActive) {
          setIsLoadingEngineerInsights(false);
        }
      }
    };

    loadEngineerInsights();

    return () => {
      isActive = false;
    };
  }, [isEngineer, safeUser.id, user]);

  const handleFieldChange = (field: keyof ProfileFormState, value: string) => {
    setFormState(current => ({
      ...current,
      [field]: value,
    }));
  };

  const removePendingPortfolioPhoto = (photoId: string) => {
    setPendingPortfolioPhotos(current => {
      const photoToRemove = current.find(photo => photo.id === photoId);
      if (photoToRemove) {
        URL.revokeObjectURL(photoToRemove.previewUrl);
      }

      return current.filter(photo => photo.id !== photoId);
    });
  };

  const handlePortfolioFilesSelected = (event: ChangeEvent<HTMLInputElement>) => {
    const selectedFiles = Array.from(event.target.files ?? []);
    event.target.value = '';

    if (selectedFiles.length === 0) {
      return;
    }

    const imageFiles = selectedFiles.filter(file => file.type.startsWith('image/'));

    if (imageFiles.length !== selectedFiles.length) {
      setPortfolioError('Можно загружать только изображения.');
      return;
    }

    setPortfolioError('');
    setPortfolioMessage('');

    setPendingPortfolioPhotos(current => {
      const existingKeys = new Set(
        current.map(photo =>
          photo.file
            ? `${photo.file.name}-${photo.file.size}-${photo.file.lastModified}`
            : photo.name
        )
      );
      const nextPhotos = [...current];

      for (const file of imageFiles) {
        const dedupeKey = `${file.name}-${file.size}-${file.lastModified}`;
        if (existingKeys.has(dedupeKey)) {
          continue;
        }

        existingKeys.add(dedupeKey);
        nextPhotos.push({
          id: `${dedupeKey}-${Date.now()}`,
          name: file.name,
          previewUrl: URL.createObjectURL(file),
          file,
        });
      }

      return nextPhotos.slice(0, 12);
    });
  };

  const handleUploadPortfolioPhotos = async () => {
    if (!user?.id || pendingPortfolioPhotos.length === 0) {
      return;
    }

    setPortfolioError('');
    setPortfolioMessage('');

    try {
      const filesToUpload = pendingPortfolioPhotos
        .map(photo => photo.file ?? null)
        .filter((file): file is File => Boolean(file));

      if (filesToUpload.length === 0) {
        setPortfolioError('Сначала выберите фотографии для загрузки.');
        return;
      }

      await uploadPortfolioMutation.mutateAsync({
        engineerId: user.id,
        files: filesToUpload,
      });

      pendingPortfolioPhotos.forEach(photo => {
        URL.revokeObjectURL(photo.previewUrl);
      });
      setPendingPortfolioPhotos([]);
      setPortfolioMessage('Фотографии машин добавлены в профиль и теперь видны заказчикам.');
    } catch (error: unknown) {
      setPortfolioError(
        error instanceof Error ? error.message : 'Не удалось загрузить фотографии машин.'
      );
    }
  };

  const handleDeletePortfolioPhoto = async (photoId: number) => {
    if (!user?.id) {
      return;
    }

    setPortfolioError('');
    setPortfolioMessage('');
    setDeletingPortfolioIds(current => [...current, photoId]);

    try {
      await deletePortfolioMutation.mutateAsync({
        engineerId: user.id,
        fileId: photoId,
      });
      setPortfolioMessage('Фотография удалена из портфолио инженера.');
    } catch (error: unknown) {
      setPortfolioError(
        error instanceof Error ? error.message : 'Не удалось удалить фотографию портфолио.'
      );
    } finally {
      setDeletingPortfolioIds(current => current.filter(id => id !== photoId));
    }
  };

  const handlePasswordFieldChange = (field: keyof typeof passwordState, value: string) => {
    setPasswordState(current => ({
      ...current,
      [field]: value,
    }));
  };

  const handleSaveProfile = async () => {
    setSaveError('');
    setSaveMessage('');
    setIsSaving(true);

    try {
      const payload: Partial<User> = {
        firstName: formState.firstName.trim(),
        lastName: formState.lastName.trim(),
        phone: formState.phone.trim(),
        company: formState.company.trim(),
      };

      if (isEngineer) {
        payload.experienceYears = Math.max(0, Number(formState.experienceYears) || 0);
        payload.specialization = formState.specialization.trim();
        payload.primaryEquipment = formState.primaryEquipment.trim();
        payload.workTypes = formState.workTypes.trim();
        payload.knownMachines = formState.knownMachines.trim();
      }

      await updateProfile(payload);
      await refreshUser();
      setEditMode(false);
      setSaveMessage('Профиль сохранён.');
    } catch (error: unknown) {
      setSaveError(error instanceof Error ? error.message : 'Не удалось сохранить профиль.');
    } finally {
      setIsSaving(false);
    }
  };

  const handleChangePassword = async () => {
    setPasswordError('');
    setPasswordMessage('');

    if (
      !passwordState.currentPassword ||
      !passwordState.newPassword ||
      !passwordState.confirmPassword
    ) {
      setPasswordError('Заполните все поля пароля.');
      return;
    }

    if (passwordState.newPassword !== passwordState.confirmPassword) {
      setPasswordError('Новый пароль и подтверждение не совпадают.');
      return;
    }

    setIsChangingPassword(true);

    try {
      await AuthService.changePassword(passwordState.currentPassword, passwordState.newPassword);
      setPasswordState({
        currentPassword: '',
        newPassword: '',
        confirmPassword: '',
      });
      setPasswordMessage('Пароль обновлён.');
    } catch (error: unknown) {
      setPasswordError(error instanceof Error ? error.message : 'Не удалось сменить пароль.');
    } finally {
      setIsChangingPassword(false);
    }
  };

  const renderProfileValue = (value?: string | number | null) => {
    if (value === null || value === undefined || value === '') {
      return t.profile.notSpecified;
    }

    return String(value);
  };

  const summaryStats = [
    {
      label: 'Опыт работы',
      value: `${formState.experienceYears || '0'} лет`,
      icon: 'workspace_premium',
    },
    {
      label: 'Основная техника',
      value: renderProfileValue(formState.primaryEquipment),
      icon: 'precision_manufacturing',
    },
    {
      label: 'Завершено ремонтов',
      value: String(engineerInsights.stats?.completed_repairs ?? 0),
      icon: 'task_alt',
    },
    {
      label: 'Средняя оценка',
      value: engineerInsights.stats?.average_rating
        ? engineerInsights.stats.average_rating.toFixed(1)
        : '—',
      icon: 'grade',
    },
  ];

  if (!user) return null;

  return (
    <Layout title={t.profile.title} breadcrumbs={breadcrumbs}>
      <div className="max-w-5xl space-y-6">
        <Card>
          <CardContent className="p-6">
            <div className="flex items-center gap-6">
              <div className="bg-primary flex h-20 w-20 flex-shrink-0 items-center justify-center rounded-full text-2xl font-bold text-white">
                {user.avatar ? (
                  <img
                    src={user.avatar}
                    alt={user.firstName}
                    className="h-full w-full rounded-full object-cover"
                  />
                ) : (
                  initials
                )}
              </div>
              <div className="flex-1">
                <h2 className="text-text-dark text-2xl font-bold">
                  {user.firstName || user.lastName
                    ? `${user.firstName} ${user.lastName}`.trim()
                    : user.email}
                </h2>
                <p className="text-text-muted-dark mt-1 text-sm">{user.email}</p>
                <div className="mt-2 flex items-center gap-3">
                  <Badge variant="primary">{roleNames[user.role] ?? user.role}</Badge>
                  <Badge variant={user.isActive ? 'success' : 'error'} dot />
                  <span className="text-text-muted-dark text-sm">
                    {user.isActive ? t.profile.active : t.profile.inactive}
                  </span>
                </div>
              </div>
              <Button
                variant="outline"
                size="sm"
                onClick={() => setEditMode(!editMode)}
                leftIcon={<span className="material-symbols-outlined text-sm">edit</span>}
              >
                {editMode ? 'Отменить редактирование' : t.profile.editProfile}
              </Button>
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardHeader title={t.profile.personalInfo} />
          <CardContent>
            <div className="grid grid-cols-1 gap-5 sm:grid-cols-2">
              <div>
                <p className="text-text-muted-dark mb-1 text-xs font-medium tracking-wider uppercase">
                  {t.profile.firstName}
                </p>
                {editMode ? (
                  <Input
                    value={formState.firstName}
                    onChange={e => handleFieldChange('firstName', e.target.value)}
                  />
                ) : (
                  <p className="text-text-dark text-sm">{renderProfileValue(user.firstName)}</p>
                )}
              </div>
              <div>
                <p className="text-text-muted-dark mb-1 text-xs font-medium tracking-wider uppercase">
                  {t.profile.lastName}
                </p>
                {editMode ? (
                  <Input
                    value={formState.lastName}
                    onChange={e => handleFieldChange('lastName', e.target.value)}
                  />
                ) : (
                  <p className="text-text-dark text-sm">{renderProfileValue(user.lastName)}</p>
                )}
              </div>
              <div>
                <p className="text-text-muted-dark mb-1 text-xs font-medium tracking-wider uppercase">
                  {t.profile.email}
                </p>
                <p className="text-text-dark text-sm">{renderProfileValue(user.email)}</p>
              </div>
              <div>
                <p className="text-text-muted-dark mb-1 text-xs font-medium tracking-wider uppercase">
                  {t.profile.phone}
                </p>
                {editMode ? (
                  <Input
                    value={formState.phone}
                    onChange={e => handleFieldChange('phone', e.target.value)}
                  />
                ) : (
                  <p className="text-text-dark text-sm">{renderProfileValue(user.phone)}</p>
                )}
              </div>
              <div>
                <p className="text-text-muted-dark mb-1 text-xs font-medium tracking-wider uppercase">
                  {t.profile.company}
                </p>
                {editMode ? (
                  <Input
                    value={formState.company}
                    onChange={e => handleFieldChange('company', e.target.value)}
                  />
                ) : (
                  <p className="text-text-dark text-sm">{renderProfileValue(user.company)}</p>
                )}
              </div>
              <div>
                <p className="text-text-muted-dark mb-1 text-xs font-medium tracking-wider uppercase">
                  {t.profile.memberSince}
                </p>
                <p className="text-text-dark text-sm">{memberSince}</p>
              </div>
            </div>

            {(saveMessage || saveError) && (
              <div
                className={`mt-6 rounded-lg border px-4 py-3 text-sm ${saveError ? 'border-red-500/30 bg-red-500/10 text-red-200' : 'border-emerald-500/30 bg-emerald-500/10 text-emerald-200'}`}
              >
                {saveError || saveMessage}
              </div>
            )}

            {editMode && (
              <div className="mt-6 flex gap-3 border-t border-white/10 pt-4">
                <Button size="sm" onClick={handleSaveProfile} disabled={isSaving}>
                  {isSaving ? 'Сохранение...' : t.profile.saveChanges}
                </Button>
                <Button
                  variant="outline"
                  size="sm"
                  onClick={() => setEditMode(false)}
                  disabled={isSaving}
                >
                  {t.common.cancel}
                </Button>
              </div>
            )}
          </CardContent>
        </Card>

        {isEngineer && (
          <Card>
            <CardHeader
              title="Профессиональный опыт инженера"
              subtitle={
                editMode
                  ? 'Сейчас можно редактировать опыт работы, основную технику, описание работ и добавлять фотографии машин.'
                  : 'Здесь редактируются опыт работы, основная техника, специализация и фотографии машин. Завершённые ремонты и средняя оценка считаются автоматически.'
              }
              action={
                <Button
                  variant={editMode ? 'primary' : 'outline'}
                  size="sm"
                  onClick={() => setEditMode(!editMode)}
                  leftIcon={<span className="material-symbols-outlined text-sm">edit_square</span>}
                >
                  {editMode ? 'Завершить редактирование' : 'Редактировать опыт и фото'}
                </Button>
              }
            />
            <CardContent>
              <div className="mb-6 grid grid-cols-1 gap-4 md:grid-cols-2 xl:grid-cols-4">
                {summaryStats.map(item => (
                  <div
                    key={item.label}
                    className="rounded-xl border border-white/10 bg-white/5 p-4"
                  >
                    <div className="mb-2 flex items-center gap-3">
                      <span className="material-symbols-outlined text-primary text-lg">
                        {item.icon}
                      </span>
                      <p className="text-text-muted-dark text-xs tracking-wider uppercase">
                        {item.label}
                      </p>
                    </div>
                    <p className="text-text-dark text-lg font-semibold">{item.value}</p>
                    {(item.icon === 'task_alt' || item.icon === 'grade') && (
                      <p className="text-text-muted-dark mt-2 text-xs">
                        Рассчитывается сервисом автоматически
                      </p>
                    )}
                  </div>
                ))}
              </div>

              {!editMode && (
                <div className="text-text-muted-dark border-primary/20 bg-primary/5 mb-6 rounded-2xl border px-4 py-3 text-sm">
                  Нажмите `Редактировать опыт и фото`, чтобы изменить опыт работы, основную технику
                  и добавить фотографии машин. Поля `Завершено ремонтов` и `Средняя оценка`
                  редактируются только системой.
                </div>
              )}

              <div className="grid grid-cols-1 gap-5 md:grid-cols-2">
                <div>
                  <p className="text-text-muted-dark mb-1 text-xs font-medium tracking-wider uppercase">
                    Опыт работы, лет
                  </p>
                  {editMode ? (
                    <Input
                      type="number"
                      min={0}
                      value={formState.experienceYears}
                      onChange={e => handleFieldChange('experienceYears', e.target.value)}
                    />
                  ) : (
                    <p className="text-text-dark text-sm">
                      {renderProfileValue(user.experienceYears)}
                    </p>
                  )}
                </div>
                <div>
                  <p className="text-text-muted-dark mb-1 text-xs font-medium tracking-wider uppercase">
                    Техника, в которой силён больше всего
                  </p>
                  {editMode ? (
                    <Input
                      value={formState.primaryEquipment}
                      onChange={e => handleFieldChange('primaryEquipment', e.target.value)}
                      placeholder="Например: CNC, токарные станки, прессы"
                    />
                  ) : (
                    <p className="text-text-dark text-sm">
                      {renderProfileValue(user.primaryEquipment)}
                    </p>
                  )}
                </div>
                <div className="md:col-span-2">
                  <p className="text-text-muted-dark mb-1 text-xs font-medium tracking-wider uppercase">
                    Специализация и опыт
                  </p>
                  {editMode ? (
                    <textarea
                      value={formState.specialization}
                      onChange={e => handleFieldChange('specialization', e.target.value)}
                      rows={4}
                      placeholder="Опишите специализацию, опыт на производстве, с какими задачами работаете чаще всего."
                      className="text-text-dark focus:border-primary w-full rounded-lg border border-white/10 bg-white/5 px-3 py-2 text-sm transition-colors outline-none"
                    />
                  ) : (
                    <p className="text-text-dark text-sm whitespace-pre-line">
                      {renderProfileValue(user.specialization)}
                    </p>
                  )}
                </div>
                <div className="md:col-span-2">
                  <p className="text-text-muted-dark mb-1 text-xs font-medium tracking-wider uppercase">
                    Какие работы выполнял
                  </p>
                  {editMode ? (
                    <textarea
                      value={formState.workTypes}
                      onChange={e => handleFieldChange('workTypes', e.target.value)}
                      rows={4}
                      placeholder="Например: диагностика, настройка шпинделя, замена подшипников, пусконаладка, калибровка."
                      className="text-text-dark focus:border-primary w-full rounded-lg border border-white/10 bg-white/5 px-3 py-2 text-sm transition-colors outline-none"
                    />
                  ) : (
                    <p className="text-text-dark text-sm whitespace-pre-line">
                      {renderProfileValue(user.workTypes)}
                    </p>
                  )}
                </div>
                <div className="md:col-span-2">
                  <p className="text-text-muted-dark mb-1 text-xs font-medium tracking-wider uppercase">
                    Оборудование, с которым работал
                  </p>
                  {editMode ? (
                    <EngineerEquipmentPicker
                      value={formState.knownMachines}
                      onChange={value => handleFieldChange('knownMachines', value)}
                      suggestedItems={engineerInsights.repairedMachines}
                    />
                  ) : knownMachineItems.length > 0 ? (
                    <div className="flex flex-wrap gap-2">
                      {knownMachineItems.map(machine => (
                        <span
                          key={machine}
                          className="border-primary/30 bg-primary/10 text-primary rounded-full border px-3 py-1 text-sm"
                        >
                          {machine}
                        </span>
                      ))}
                    </div>
                  ) : (
                    <p className="text-text-muted-dark text-sm">
                      Оборудование пока не добавлено.
                    </p>
                  )}
                </div>
              </div>

              <div className="mt-8 border-t border-white/10 pt-6">
                <div className="flex flex-wrap items-start justify-between gap-4">
                  <div>
                    <h3 className="text-text-dark text-lg font-semibold">
                      Фото машин из портфолио
                    </h3>
                    <p className="text-text-muted-dark mt-1 text-sm">
                      Добавьте реальные фотографии техники и узлов, с которыми уже работали. Эти
                      изображения видят заказчики при просмотре вашего профиля.
                    </p>
                  </div>
                  {isLoadingPortfolioPhotos && (
                    <span className="text-text-muted-dark text-sm">Загружаем фото...</span>
                  )}
                </div>

                {(portfolioMessage || portfolioError) && (
                  <div
                    className={`mt-4 rounded-lg border px-4 py-3 text-sm ${
                      portfolioError
                        ? 'border-red-500/30 bg-red-500/10 text-red-200'
                        : 'border-emerald-500/30 bg-emerald-500/10 text-emerald-200'
                    }`}
                  >
                    {portfolioError || portfolioMessage}
                  </div>
                )}

                <EngineerPortfolioGallery
                  photos={portfolioPhotos}
                  pendingPhotos={pendingPortfolioPhotos}
                  isLoading={isLoadingPortfolioPhotos}
                  editable={editMode}
                  deletingFileIds={deletingPortfolioIds}
                  emptyMessage="Пока нет фотографий машин в портфолио. Добавьте пару реальных кейсов, чтобы заказчику было проще выбрать инженера."
                  className="mt-4"
                  onDelete={photo => handleDeletePortfolioPhoto(photo.id)}
                  onRemovePending={removePendingPortfolioPhoto}
                />

                {editMode && (
                  <div className="mt-4 rounded-2xl border border-white/10 bg-white/5 p-4">
                    <div className="flex flex-wrap items-center gap-3">
                      <label className="border-primary/40 text-primary hover:bg-primary/10 inline-flex cursor-pointer items-center rounded-lg border px-4 py-2 text-sm font-medium transition-colors">
                        <input
                          type="file"
                          accept="image/*"
                          multiple
                          className="hidden"
                          onChange={handlePortfolioFilesSelected}
                        />
                        Выбрать фото машин
                      </label>
                      <Button
                        size="sm"
                        onClick={handleUploadPortfolioPhotos}
                        disabled={
                          pendingPortfolioPhotos.length === 0 || uploadPortfolioMutation.isPending
                        }
                      >
                        {uploadPortfolioMutation.isPending
                          ? 'Загружаем фото...'
                          : 'Загрузить в портфолио'}
                      </Button>
                    </div>
                    <p className="text-text-muted-dark mt-3 text-sm">
                      Подойдут фото станков, отдельных узлов, рабочих зон и результатов ремонта.
                    </p>
                  </div>
                )}

                {editMode && (
                  <div className="mt-6 flex gap-3 border-t border-white/10 pt-4">
                    <Button size="sm" onClick={handleSaveProfile} disabled={isSaving}>
                      {isSaving ? 'Сохранение...' : 'Сохранить профиль инженера'}
                    </Button>
                    <Button
                      variant="outline"
                      size="sm"
                      onClick={() => setEditMode(false)}
                      disabled={isSaving}
                    >
                      {t.common.cancel}
                    </Button>
                  </div>
                )}
              </div>

              <div className="mt-8 border-t border-white/10 pt-6">
                <div className="mb-4 flex items-center justify-between gap-4">
                  <div>
                    <h3 className="text-text-dark text-lg font-semibold">
                      Автоматически по истории ремонтов
                    </h3>
                    <p className="text-text-muted-dark text-sm">
                      Этот блок собирается из реальных `repair-histories` инженера.
                    </p>
                  </div>
                  {isLoadingEngineerInsights && (
                    <span className="text-text-muted-dark text-sm">Загрузка...</span>
                  )}
                </div>

                {engineerInsights.repairedMachines.length > 0 && (
                  <div className="mb-5">
                    <p className="text-text-muted-dark mb-2 text-xs font-medium tracking-wider uppercase">
                      Машины из истории ремонтов
                    </p>
                    <div className="flex flex-wrap gap-2">
                      {engineerInsights.repairedMachines.map(machine => (
                        <span
                          key={machine}
                          className="border-primary/30 bg-primary/10 text-primary rounded-full border px-3 py-1 text-sm"
                        >
                          {machine}
                        </span>
                      ))}
                    </div>
                  </div>
                )}

                {engineerInsights.recentRepairs.length > 0 ? (
                  <div className="space-y-3">
                    {engineerInsights.recentRepairs.map(repair => (
                      <div
                        key={repair.id}
                        className="rounded-xl border border-white/10 bg-white/5 p-4"
                      >
                        <div className="mb-2 flex flex-wrap items-center gap-3">
                          <h4 className="text-text-dark font-semibold">
                            {repair.title || `Ремонт #${repair.id}`}
                          </h4>
                          <Badge variant={repair.status === 'completed' ? 'success' : 'secondary'}>
                            {repair.status === 'completed'
                              ? 'Завершён'
                              : repair.status === 'in_progress'
                                ? 'В работе'
                                : repair.status === 'failed'
                                  ? 'Неуспешно'
                                  : 'Отменён'}
                          </Badge>
                        </div>
                        <p className="text-text-muted-dark text-sm whitespace-pre-line">
                          {repair.work_performed ||
                            repair.description ||
                            'Описание работ не заполнено.'}
                        </p>
                        <div className="text-text-muted-dark mt-3 flex flex-wrap gap-4 text-xs">
                          <span>Приоритет: {repair.priority}</span>
                          <span>
                            Старт:{' '}
                            {repair.start_date
                              ? new Date(repair.start_date).toLocaleDateString('ru-RU')
                              : '—'}
                          </span>
                          <span>
                            Стоимость:{' '}
                            {repair.cost ? `₸${repair.cost.toLocaleString('ru-RU')}` : '—'}
                          </span>
                        </div>
                      </div>
                    ))}
                  </div>
                ) : (
                  <div className="text-text-muted-dark rounded-xl border border-dashed border-white/10 bg-white/5 p-5 text-sm">
                    История ремонтов пока пустая. Заполните профессиональный профиль вручную, а по
                    мере завершённых работ здесь автоматически появятся реальные кейсы и машины.
                  </div>
                )}
              </div>
            </CardContent>
          </Card>
        )}

        <Card>
          <CardHeader title={t.profile.changePassword} />
          <CardContent>
            <div className="space-y-4">
              <div>
                <p className="text-text-muted-dark mb-1 text-xs font-medium tracking-wider uppercase">
                  {t.profile.currentPassword}
                </p>
                <input
                  type="password"
                  value={passwordState.currentPassword}
                  onChange={e => handlePasswordFieldChange('currentPassword', e.target.value)}
                  className="text-text-dark focus:border-primary w-full rounded-lg border border-white/10 bg-white/5 px-3 py-2 text-sm transition-colors outline-none"
                />
              </div>
              <div>
                <p className="text-text-muted-dark mb-1 text-xs font-medium tracking-wider uppercase">
                  {t.profile.newPassword}
                </p>
                <input
                  type="password"
                  value={passwordState.newPassword}
                  onChange={e => handlePasswordFieldChange('newPassword', e.target.value)}
                  className="text-text-dark focus:border-primary w-full rounded-lg border border-white/10 bg-white/5 px-3 py-2 text-sm transition-colors outline-none"
                />
              </div>
              <div>
                <p className="text-text-muted-dark mb-1 text-xs font-medium tracking-wider uppercase">
                  {t.profile.confirmPassword}
                </p>
                <input
                  type="password"
                  value={passwordState.confirmPassword}
                  onChange={e => handlePasswordFieldChange('confirmPassword', e.target.value)}
                  className="text-text-dark focus:border-primary w-full rounded-lg border border-white/10 bg-white/5 px-3 py-2 text-sm transition-colors outline-none"
                />
              </div>
              {(passwordMessage || passwordError) && (
                <div
                  className={`rounded-lg border px-4 py-3 text-sm ${passwordError ? 'border-red-500/30 bg-red-500/10 text-red-200' : 'border-emerald-500/30 bg-emerald-500/10 text-emerald-200'}`}
                >
                  {passwordError || passwordMessage}
                </div>
              )}
              <Button
                size="sm"
                className="mt-2"
                onClick={handleChangePassword}
                disabled={isChangingPassword}
              >
                {isChangingPassword ? 'Сохранение...' : t.profile.saveChanges}
              </Button>
            </div>
          </CardContent>
        </Card>
      </div>
    </Layout>
  );
}
