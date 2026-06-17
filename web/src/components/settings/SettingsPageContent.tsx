'use client';

import { useEffect, useMemo, useState } from 'react';
import { Layout } from '@/components/layout';
import { Badge, Button, Card, CardContent, CardHeader } from '@/components/ui';
import { useAuth } from '@/contexts/AuthContext';
import { useLanguage } from '@/contexts/LanguageContext';
import {
  AppSettingsState,
  StartPage,
  applyAppSettingsToDocument,
  createDefaultAppSettings,
  readStoredAppSettings,
  saveStoredAppSettings,
} from '@/lib/app-settings';

interface StartPageOption {
  value: StartPage;
  label: string;
}

interface SettingsPageContentProps {
  adminMode?: boolean;
}

function getStartPageOptions(role?: string): StartPageOption[] {
  if (role === 'engineer') {
    return [
      { value: '/dashboard', label: 'Главная' },
      { value: '/requests/browse', label: 'Доступные заявки' },
      { value: '/availability', label: 'Свободные даты' },
      { value: '/history', label: 'История' },
      { value: '/offers/my', label: 'Заявки от клиентов' },
      { value: '/profile', label: 'Профиль' },
    ];
  }

  if (role === 'admin') {
    return [
      { value: '/dashboard', label: 'Главная' },
      { value: '/requests', label: 'Заявки' },
      { value: '/machines', label: 'Оборудование' },
      { value: '/settings', label: 'Настройки' },
    ];
  }

  return [
    { value: '/dashboard', label: 'Главная' },
    { value: '/requests', label: 'Мои заявки' },
    { value: '/machines', label: 'Оборудование' },
    { value: '/history', label: 'История' },
    { value: '/profile', label: 'Профиль' },
  ];
}

function ToggleRow({
  title,
  description,
  enabled,
  onToggle,
}: {
  title: string;
  description: string;
  enabled: boolean;
  onToggle: () => void;
}) {
  return (
    <div className="flex items-center justify-between gap-4 rounded-xl border border-white/10 bg-white/5 p-4">
      <div>
        <p className="text-text-dark text-sm font-semibold">{title}</p>
        <p className="text-text-muted-dark mt-1 text-sm">{description}</p>
      </div>
      <Button variant={enabled ? 'primary' : 'outline'} size="sm" onClick={onToggle}>
        {enabled ? 'Включено' : 'Выключено'}
      </Button>
    </div>
  );
}

export default function SettingsPageContent({ adminMode = false }: SettingsPageContentProps) {
  const { user } = useAuth();
  const userRole = user?.role;
  const { setLanguage, t } = useLanguage();
  const [settings, setSettings] = useState<AppSettingsState>(() =>
    createDefaultAppSettings('ru', userRole)
  );
  const [saveMessage, setSaveMessage] = useState('');
  const [saveError, setSaveError] = useState('');
  const roleLabel =
    (userRole && t.roles[userRole as keyof typeof t.roles]) || userRole || 'Пользователь';

  const breadcrumbs = [
    {
      label: t.common.home,
      href: '/dashboard',
      icon: <span className="material-symbols-outlined text-sm">home</span>,
    },
    { label: t.header.settings },
  ];

  const startPageOptions = useMemo(() => getStartPageOptions(userRole), [userRole]);

  useEffect(() => {
    if (!userRole) {
      return;
    }

    setSettings(readStoredAppSettings(userRole, 'ru'));
  }, [userRole]);

  useEffect(() => {
    applyAppSettingsToDocument({ compactLayout: settings.compactLayout });
  }, [settings.compactLayout]);

  const updateSetting = <K extends keyof AppSettingsState>(key: K, value: AppSettingsState[K]) => {
    setSaveMessage('');
    setSaveError('');
    setSettings(current => ({
      ...current,
      [key]: value,
    }));

    if (key === 'preferredLanguage') {
      setLanguage(value as 'ru' | 'kz');
    }
  };

  const handleSave = async () => {
    try {
      saveStoredAppSettings(settings);
      applyAppSettingsToDocument(settings);
      setLanguage(settings.preferredLanguage);

      if (
        settings.browserNotifications &&
        typeof window !== 'undefined' &&
        'Notification' in window &&
        Notification.permission === 'default'
      ) {
        await Notification.requestPermission();
      }

      setSaveMessage(
        'Настройки применены. Язык и плотность интерфейса обновлены сейчас, стартовая страница будет использоваться при входе и при переходе на корень приложения.'
      );
    } catch {
      setSaveError('Не удалось применить настройки. Попробуйте ещё раз.');
    }
  };

  const handleReset = () => {
    const defaults = createDefaultAppSettings('ru', userRole);
    setSettings(defaults);
    applyAppSettingsToDocument(defaults);
    setLanguage(defaults.preferredLanguage);
    saveStoredAppSettings(defaults);
    setSaveError('');
    setSaveMessage('Настройки сброшены к значениям по умолчанию и сразу применены.');
  };

  const openPath = (path: string) => {
    window.location.href = path;
  };

  if (!user) {
    return null;
  }

  if (adminMode && user.role !== 'admin') {
    return (
      <Layout title={t.header.settings} breadcrumbs={breadcrumbs}>
        <Card>
          <CardHeader
            title="Доступ запрещён"
            subtitle="Этот раздел настроек доступен только администраторам."
          />
        </Card>
      </Layout>
    );
  }

  return (
    <Layout title={t.header.settings} breadcrumbs={breadcrumbs}>
      <div className="max-w-5xl space-y-6">
        <Card>
          <CardHeader
            title="Настройки рабочего пространства"
            subtitle="Здесь можно настроить поведение интерфейса, уведомления и стартовую страницу."
            action={<Badge variant="primary">{roleLabel}</Badge>}
          />
          <CardContent className="space-y-4">
            <div className="grid gap-4 md:grid-cols-3">
              <div className="rounded-xl border border-white/10 bg-white/5 p-4">
                <p className="text-text-muted-dark text-xs tracking-[0.18em] uppercase">Аккаунт</p>
                <p className="text-text-dark mt-2 text-base font-semibold">
                  {user.firstName || user.lastName
                    ? `${user.firstName} ${user.lastName}`.trim()
                    : user.email}
                </p>
                <p className="text-text-muted-dark mt-1 text-sm">{user.email}</p>
              </div>
              <div className="rounded-xl border border-white/10 bg-white/5 p-4">
                <p className="text-text-muted-dark text-xs tracking-[0.18em] uppercase">Роль</p>
                <p className="text-text-dark mt-2 text-base font-semibold">{roleLabel}</p>
                <p className="text-text-muted-dark mt-1 text-sm">
                  Текущая роль и область доступа в системе.
                </p>
              </div>
              <div className="rounded-xl border border-white/10 bg-white/5 p-4">
                <p className="text-text-muted-dark text-xs tracking-[0.18em] uppercase">
                  Состояние
                </p>
                <p className="text-text-dark mt-2 text-base font-semibold">Локальные настройки</p>
                <p className="text-text-muted-dark mt-1 text-sm">
                  Предпочтения сохраняются в браузере на этом устройстве.
                </p>
              </div>
            </div>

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
          </CardContent>
        </Card>

        <Card>
          <CardHeader
            title="Интерфейс"
            subtitle="Эти параметры влияют на язык приложения, стартовую страницу и плотность интерфейса."
          />
          <CardContent className="space-y-5">
            <div>
              <p className="text-text-muted-dark mb-3 text-xs font-medium tracking-[0.18em] uppercase">
                Язык
              </p>
              <div className="flex flex-wrap gap-3">
                <Button
                  size="sm"
                  variant={settings.preferredLanguage === 'ru' ? 'primary' : 'outline'}
                  onClick={() => updateSetting('preferredLanguage', 'ru')}
                >
                  Русский
                </Button>
                <Button
                  size="sm"
                  variant={settings.preferredLanguage === 'kz' ? 'primary' : 'outline'}
                  onClick={() => updateSetting('preferredLanguage', 'kz')}
                >
                  Қазақша
                </Button>
              </div>
            </div>

            <div>
              <p className="text-text-muted-dark mb-3 text-xs font-medium tracking-[0.18em] uppercase">
                Стартовая страница
              </p>
              <div className="flex flex-wrap gap-3">
                {startPageOptions.map(option => (
                  <Button
                    key={option.value}
                    size="sm"
                    variant={settings.startPage === option.value ? 'primary' : 'outline'}
                    onClick={() => updateSetting('startPage', option.value)}
                  >
                    {option.label}
                  </Button>
                ))}
              </div>
              <p className="text-text-muted-dark mt-2 text-sm">
                Эта страница будет открываться после входа и при переходе на `/`.
              </p>
            </div>

            <ToggleRow
              title="Компактный интерфейс"
              description="Уменьшает базовый размер интерфейса и делает рабочие экраны плотнее на этом устройстве."
              enabled={settings.compactLayout}
              onToggle={() => updateSetting('compactLayout', !settings.compactLayout)}
            />
          </CardContent>
        </Card>

        <Card>
          <CardHeader
            title="Уведомления"
            subtitle="Эти параметры управляют уведомлениями в браузере и будущими каналами оповещений."
          />
          <CardContent className="space-y-4">
            <ToggleRow
              title="Email-уведомления"
              description="Сохраняет предпочтение для писем по заявкам и изменениям статусов."
              enabled={settings.emailNotifications}
              onToggle={() => updateSetting('emailNotifications', !settings.emailNotifications)}
            />
            <ToggleRow
              title="Уведомления браузера"
              description="При применении настроек браузер запросит разрешение на системные уведомления."
              enabled={settings.browserNotifications}
              onToggle={() => updateSetting('browserNotifications', !settings.browserNotifications)}
            />
            <ToggleRow
              title="Звуковые сигналы"
              description="Сохраняет предпочтение на звуковое сопровождение входящих событий."
              enabled={settings.soundEffects}
              onToggle={() => updateSetting('soundEffects', !settings.soundEffects)}
            />
          </CardContent>
        </Card>

        <Card>
          <CardHeader
            title="Быстрые действия"
            subtitle="Кнопки ниже работают сразу и ведут на реальные страницы, а не служат заглушками."
          />
          <CardContent className="flex flex-wrap gap-3">
            <Button variant="outline" size="sm" onClick={() => openPath('/profile')}>
              Открыть профиль
            </Button>
            <Button variant="outline" size="sm" onClick={() => openPath(settings.startPage)}>
              Открыть стартовую страницу
            </Button>
            <Button size="sm" onClick={handleSave}>
              Применить настройки
            </Button>
            <Button variant="outline" size="sm" onClick={handleReset}>
              Сбросить по умолчанию
            </Button>
          </CardContent>
        </Card>

        {adminMode && (
          <Card>
            <CardHeader
              title="Административные заметки"
              subtitle="Быстрые ссылки на локальные сервисы для проверки окружения."
            />
            <CardContent className="grid gap-4 md:grid-cols-2">
              <div className="rounded-xl border border-white/10 bg-white/5 p-4">
                <p className="text-text-muted-dark text-xs tracking-[0.18em] uppercase">Фронтенд</p>
                <p className="text-text-dark mt-2 text-sm">http://localhost:3000</p>
              </div>
              <div className="rounded-xl border border-white/10 bg-white/5 p-4">
                <p className="text-text-muted-dark text-xs tracking-[0.18em] uppercase">
                  API сервера
                </p>
                <p className="text-text-dark mt-2 text-sm">http://localhost:8080/api/v1</p>
              </div>
            </CardContent>
          </Card>
        )}
      </div>
    </Layout>
  );
}
