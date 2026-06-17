import { EngineerAvailabilitySlot } from '@/types';

export interface EngineerAvailabilityServiceOption {
  value: string;
  label: string;
  description: string;
}

export const ENGINEER_AVAILABILITY_SERVICE_OPTIONS: EngineerAvailabilityServiceOption[] = [
  {
    value: 'diagnostics',
    label: 'Диагностика',
    description: 'Первичный осмотр, поиск причины сбоя и техзаключение.',
  },
  {
    value: 'repair',
    label: 'Ремонт',
    description: 'Локальный ремонт узлов, замена деталей и запуск после работ.',
  },
  {
    value: 'restoration',
    label: 'Восстановление оборудования',
    description: 'Комплексное восстановление после аварии или долгого простоя.',
  },
  {
    value: 'calibration',
    label: 'Калибровка',
    description: 'Настройка точности, геометрии и контрольных параметров.',
  },
  {
    value: 'commissioning',
    label: 'Пуско-наладка',
    description: 'Ввод в эксплуатацию, запуск и вывод на рабочий режим.',
  },
  {
    value: 'maintenance',
    label: 'Техническое обслуживание',
    description: 'Плановый сервис, профилактика и регламентные работы.',
  },
  {
    value: 'alignment',
    label: 'Юстировка и настройка',
    description: 'Выставление шпинделя, направляющих и точная настройка узлов.',
  },
  {
    value: 'emergency_visit',
    label: 'Срочный выезд',
    description: 'Готовность быстро приехать на аварийную или срочную заявку.',
  },
];

const ENGINEER_AVAILABILITY_SERVICE_LABELS = ENGINEER_AVAILABILITY_SERVICE_OPTIONS.reduce<
  Record<string, string>
>((acc, option) => {
  acc[option.value] = option.label;
  return acc;
}, {});

export function getEngineerAvailabilityServiceLabel(value: string): string {
  return ENGINEER_AVAILABILITY_SERVICE_LABELS[value] ?? value;
}

export function formatEngineerAvailabilityRange(
  startDate: string,
  endDate: string,
  locale = 'ru-RU'
): string {
  if (!startDate && !endDate) {
    return 'Даты не указаны';
  }

  const start = startDate ? new Date(startDate) : null;
  const end = endDate ? new Date(endDate) : null;
  const formatOptions: Intl.DateTimeFormatOptions = {
    day: '2-digit',
    month: 'long',
    year: 'numeric',
  };

  if (start && end && startDate === endDate) {
    return start.toLocaleDateString(locale, formatOptions);
  }

  if (start && end) {
    return `${start.toLocaleDateString(locale, formatOptions)} - ${end.toLocaleDateString(
      locale,
      formatOptions
    )}`;
  }

  if (start) {
    return `С ${start.toLocaleDateString(locale, formatOptions)}`;
  }

  return `До ${end?.toLocaleDateString(locale, formatOptions)}`;
}

export function isEngineerAvailabilityPast(slot: EngineerAvailabilitySlot): boolean {
  const endDate = new Date(slot.endDate);
  const today = new Date();
  today.setHours(0, 0, 0, 0);
  return endDate < today;
}

export function getTodayDateInputValue(): string {
  return new Date().toISOString().slice(0, 10);
}

export function getNextDateInputValue(daysFromToday = 2): string {
  const date = new Date();
  date.setDate(date.getDate() + daysFromToday);
  return date.toISOString().slice(0, 10);
}
