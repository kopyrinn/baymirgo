import {
  RepairHistoryPriority,
  RepairHistoryRecord,
  RepairHistoryStatus,
} from '@/services/repairHistories';

export type RepairHistoryTab = 'all' | 'completed' | 'failed' | 'cancelled';

export function isArchivedRepairHistory(history: RepairHistoryRecord): boolean {
  return history.status !== 'in_progress';
}

export function getRepairHistoryStatusLabel(status: RepairHistoryStatus): string {
  switch (status) {
    case 'completed':
      return 'Завершено';
    case 'failed':
      return 'Неуспешно';
    case 'cancelled':
      return 'Отменено';
    case 'in_progress':
      return 'В работе';
    default:
      return status;
  }
}

export function getRepairHistoryStatusVariant(
  status: RepairHistoryStatus
): 'default' | 'success' | 'error' | 'info' {
  switch (status) {
    case 'completed':
      return 'success';
    case 'failed':
      return 'error';
    case 'cancelled':
      return 'default';
    case 'in_progress':
      return 'info';
    default:
      return 'default';
  }
}

export function getRepairHistoryPriorityLabel(priority: RepairHistoryPriority): string {
  switch (priority) {
    case 'critical':
      return 'Критичный';
    case 'high':
      return 'Высокий';
    case 'medium':
      return 'Средний';
    case 'low':
      return 'Низкий';
    default:
      return priority;
  }
}

export function getRepairHistoryPriorityVariant(
  priority: RepairHistoryPriority
): 'default' | 'warning' | 'error' | 'info' {
  switch (priority) {
    case 'critical':
      return 'error';
    case 'high':
      return 'warning';
    case 'medium':
      return 'info';
    case 'low':
      return 'default';
    default:
      return 'default';
  }
}

export function formatRepairHistoryCurrency(cost?: number): string {
  if (!cost) {
    return 'Не указана';
  }

  return `₸${cost.toLocaleString('ru-RU')}`;
}

export function formatRepairHistoryDuration(hours?: number): string {
  if (!hours || hours <= 0) {
    return 'Не указана';
  }

  if (hours % 24 === 0) {
    const days = Math.round(hours / 24);
    return `${days} дн.`;
  }

  return `${hours} ч`;
}

export function formatRepairHistoryDateRange(startDate?: string, endDate?: string): string {
  if (!startDate && !endDate) {
    return 'Даты не указаны';
  }

  const formatDate = (value?: string) => {
    if (!value) {
      return '—';
    }

    return new Date(value).toLocaleDateString('ru-RU', {
      day: '2-digit',
      month: 'long',
      year: 'numeric',
    });
  };

  const start = formatDate(startDate);
  const end = formatDate(endDate);

  if (!endDate || start === end) {
    return start;
  }

  return `${start} - ${end}`;
}

export function buildRepairHistorySearchIndex(
  history: RepairHistoryRecord,
  machineLabel: string,
  engineerLabel: string,
  locationLabel = ''
): string {
  return [
    history.title,
    history.description,
    history.work_performed,
    history.issues,
    history.resolution,
    history.customer_feedback,
    machineLabel,
    engineerLabel,
    locationLabel,
    history.engineer_phone,
    history.customer_phone,
    history.parts_used.join(' '),
  ]
    .filter(Boolean)
    .join(' ')
    .toLowerCase();
}
