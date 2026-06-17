export type AppLanguage = 'ru' | 'kz';

export type StartPage =
  | '/dashboard'
  | '/requests'
  | '/machines'
  | '/requests/browse'
  | '/availability'
  | '/history'
  | '/offers/my'
  | '/profile'
  | '/settings';

export interface AppSettingsState {
  preferredLanguage: AppLanguage;
  startPage: StartPage;
  emailNotifications: boolean;
  browserNotifications: boolean;
  soundEffects: boolean;
  compactLayout: boolean;
}

export const APP_SETTINGS_STORAGE_KEY = 'baimir_local_settings';

function getAllowedStartPages(role?: string): StartPage[] {
  if (role === 'engineer') {
    return [
      '/dashboard',
      '/requests/browse',
      '/availability',
      '/history',
      '/offers/my',
      '/profile',
    ];
  }

  if (role === 'admin') {
    return ['/dashboard', '/requests', '/machines', '/settings'];
  }

  return ['/dashboard', '/requests', '/machines', '/history', '/profile'];
}

export function getDefaultStartPage(role?: string): StartPage {
  return getAllowedStartPages(role)[0] ?? '/dashboard';
}

export function createDefaultAppSettings(
  language: AppLanguage = 'ru',
  role?: string
): AppSettingsState {
  return {
    preferredLanguage: language,
    startPage: getDefaultStartPage(role),
    emailNotifications: true,
    browserNotifications: true,
    soundEffects: false,
    compactLayout: false,
  };
}

export function readStoredAppSettings(
  role?: string,
  fallbackLanguage: AppLanguage = 'ru'
): AppSettingsState {
  const defaults = createDefaultAppSettings(fallbackLanguage, role);

  if (typeof window === 'undefined') {
    return defaults;
  }

  try {
    const raw = window.localStorage.getItem(APP_SETTINGS_STORAGE_KEY);
    if (!raw) {
      return defaults;
    }

    const parsed = JSON.parse(raw) as Partial<AppSettingsState>;
    const allowedStartPages = getAllowedStartPages(role);
    const safeStartPage = allowedStartPages.includes(parsed.startPage as StartPage)
      ? (parsed.startPage as StartPage)
      : defaults.startPage;

    return {
      ...defaults,
      ...parsed,
      preferredLanguage:
        parsed.preferredLanguage === 'ru' || parsed.preferredLanguage === 'kz'
          ? parsed.preferredLanguage
          : defaults.preferredLanguage,
      startPage: safeStartPage,
      emailNotifications:
        typeof parsed.emailNotifications === 'boolean'
          ? parsed.emailNotifications
          : defaults.emailNotifications,
      browserNotifications:
        typeof parsed.browserNotifications === 'boolean'
          ? parsed.browserNotifications
          : defaults.browserNotifications,
      soundEffects:
        typeof parsed.soundEffects === 'boolean' ? parsed.soundEffects : defaults.soundEffects,
      compactLayout:
        typeof parsed.compactLayout === 'boolean' ? parsed.compactLayout : defaults.compactLayout,
    };
  } catch {
    return defaults;
  }
}

export function saveStoredAppSettings(settings: AppSettingsState): void {
  if (typeof window === 'undefined') {
    return;
  }

  window.localStorage.setItem(APP_SETTINGS_STORAGE_KEY, JSON.stringify(settings));
}

export function applyAppSettingsToDocument(
  settings: Pick<AppSettingsState, 'compactLayout'>
): void {
  if (typeof document === 'undefined') {
    return;
  }

  document.documentElement.dataset.uiDensity = settings.compactLayout ? 'compact' : 'comfortable';
}

export function getStoredStartPage(role?: string, fallbackLanguage: AppLanguage = 'ru'): StartPage {
  return readStoredAppSettings(role, fallbackLanguage).startPage;
}
