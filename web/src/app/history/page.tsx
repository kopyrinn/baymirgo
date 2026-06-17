'use client';

import Link from 'next/link';
import { useEffect, useMemo, useState } from 'react';
import { Layout } from '@/components/layout';
import {
  Badge,
  Button,
  Card,
  CardContent,
  CardHeader,
  Input,
  Tabs,
  TabsList,
  TabsTrigger,
} from '@/components/ui';
import { useAuth } from '@/contexts/AuthContext';
import { useLanguage } from '@/contexts/LanguageContext';
import { useRepairHistories, useRepairHistoryStats } from '@/hooks';
import { RepairHistoryRecord } from '@/services/repairHistories';
import { MachineService } from '@/services/machines';
import { RequestService } from '@/services/requests';
import { UserService } from '@/services/users';
import {
  RepairHistoryTab,
  buildRepairHistorySearchIndex,
  getRepairHistoryPriorityVariant,
  getRepairHistoryStatusVariant,
  isArchivedRepairHistory,
} from '@/lib/repair-history';

type MachineLabelMap = Record<number, string>;
type EngineerLabelMap = Record<number, string>;
type RequestLocationMap = Record<number, string>;
type HistoryRole = 'customer' | 'engineer' | string | undefined;

const HISTORY_COPY = {
  ru: {
    titles: {
      customer: 'История ремонтов',
      engineer: 'История работ',
      default: 'История',
    },
    subtitles: {
      customer:
        'Здесь хранится архив закрытых кейсов по вашим заявкам: что было сломано, что сделали, сколько стоило и как завершился ремонт.',
      engineer:
        'Здесь собираются ваши завершённые и закрытые кейсы. Это архив работ, который можно показывать как подтверждение опыта.',
      default: 'Архив закрытых ремонтных кейсов по системе.',
    },
    emptyTitles: {
      customer: 'История ремонтов пока пуста',
      engineer: 'Закрытых работ пока нет',
      default: 'История пока пуста',
    },
    emptyDescriptions: {
      customer:
        'Когда по вашим заявкам начнут закрываться реальные ремонты, здесь появится полный архив выполненных кейсов.',
      engineer:
        'Когда вы завершите первые ремонты, они автоматически попадут в историю и будут усиливать ваш профессиональный профиль.',
      default: 'Когда в системе появятся закрытые кейсы, они будут собраны здесь.',
    },
    metrics: {
      inHistory: 'В истории',
      closedDescription: 'Закрытых кейсов и завершённых ремонтов.',
      completed: 'Успешно завершено',
      completedDescription: 'Кейсов закрыто без отмены и провала.',
      averageRating: 'Средняя оценка',
      ratingDescription: 'По отзывам после завершённых ремонтов.',
      totalSpent: 'Потрачено всего',
      averageCheck: 'Средний чек',
      costDescription: 'По кейсам, уже попавшим в историю.',
    },
    filters: {
      title: 'Фильтры истории',
      subtitle:
        'Можно быстро смотреть только завершённые кейсы, неуспешные ремонты или отменённые случаи.',
      all: 'Все',
      completed: 'Завершённые',
      failed: 'Неуспешные',
      cancelled: 'Отменённые',
      searchLabel: 'Поиск по кейсам',
      searchPlaceholder: 'Название работ, проблема, результат, машина, инженер...',
      shown: 'Показано:',
      reset: 'Сбросить',
      resetFilters: 'Сбросить фильтры',
    },
    archive: {
      emptyBadge: 'Архив пуст',
      cases: 'кейсов',
      hiddenInProgressPrefix: 'активных кейсов ещё в работе и не попали в архив.',
      hiddenInProgressSuffix: 'История показывает только закрытые случаи.',
      title: 'Архив кейсов',
      subtitle:
        'Карточки ниже отражают уже закрытые ремонты и остаются в системе как история выполненных работ.',
      loading: 'Загружаем историю ремонтов...',
      loadError: 'Не удалось загрузить историю ремонтов.',
      nothingFound: 'Ничего не найдено',
      nothingFoundDescription:
        'По текущим фильтрам и поиску в истории ничего не нашлось. Сбросьте фильтры или введите другой запрос.',
    },
    card: {
      caseFallback: 'Кейс',
      request: 'Заявка',
      descriptionFallback: 'Описание кейса не заполнено.',
      openRequest: 'Открыть заявку',
      engineer: 'Инженер',
      engineerPhone: 'Телефон исполнителя',
      customerPhone: 'Телефон заказчика',
      location: 'Где было сделано',
      period: 'Период работ',
      duration: 'Длительность',
      cost: 'Стоимость',
      rating: 'Оценка',
      noRating: 'Без оценки',
      issue: 'Какая была проблема',
      issueFallback: 'Описание причины неисправности не заполнено.',
      workDone: 'Что было сделано',
      workDoneFallback: 'Описание выполненных работ не заполнено.',
      resolution: 'Итог ремонта',
      resolutionFallback: 'Итог и восстановление не заполнены.',
      feedback: 'Отзыв заказчика',
      feedbackFallback: 'Отзыв пока не оставлен.',
      partsUsed: 'Использованные детали',
    },
    actions: {
      findRequest: 'Найти заявку',
      openAvailability: 'Открыть свободные даты',
      createRequest: 'Создать заявку',
      openMyRequests: 'Открыть мои заявки',
      backToRequests: 'Вернуться к заявкам',
      backToProfile: 'Вернуться в профиль',
    },
    labels: {
      home: 'Главная',
      machineFallback: 'Оборудование',
      engineerFallback: 'Инженер',
      notSpecified: 'Не указана',
      datesNotSpecified: 'Даты не указаны',
      dayShort: 'дн.',
      hourShort: 'ч',
      dash: '—',
    },
    statuses: {
      completed: 'Завершено',
      failed: 'Неуспешно',
      cancelled: 'Отменено',
      in_progress: 'В работе',
    },
    priorities: {
      critical: 'Критичный',
      high: 'Высокий',
      medium: 'Средний',
      low: 'Низкий',
    },
  },
  kz: {
    titles: {
      customer: 'Жөндеу тарихы',
      engineer: 'Жұмыс тарихы',
      default: 'Тарих',
    },
    subtitles: {
      customer:
        'Мұнда өтінімдеріңіз бойынша жабылған кейстердің архиві сақталады: не бұзылды, не істелді, қанша тұрды және жөндеу қалай аяқталды.',
      engineer:
        'Мұнда сіздің аяқталған және жабылған кейстеріңіз жиналады. Бұл тәжірибені растауға болатын жұмыс архиві.',
      default: 'Жүйедегі жабылған жөндеу кейстерінің архиві.',
    },
    emptyTitles: {
      customer: 'Жөндеу тарихы әзірге бос',
      engineer: 'Жабылған жұмыстар әзірге жоқ',
      default: 'Тарих әзірге бос',
    },
    emptyDescriptions: {
      customer:
        'Өтінімдеріңіз бойынша нақты жөндеулер жабыла бастағанда, мұнда орындалған кейстердің толық архиві пайда болады.',
      engineer:
        'Алғашқы жөндеулерді аяқтағаннан кейін олар автоматты түрде тарихқа түсіп, кәсіби профиліңізді толықтырады.',
      default: 'Жүйеде жабылған кейстер пайда болғанда, олар осы жерде жиналады.',
    },
    metrics: {
      inHistory: 'Тарихта',
      closedDescription: 'Жабылған кейстер және аяқталған жөндеулер.',
      completed: 'Сәтті аяқталды',
      completedDescription: 'Бас тартусыз және сәтсіздіксіз жабылған кейстер.',
      averageRating: 'Орташа баға',
      ratingDescription: 'Аяқталған жөндеулерден кейінгі пікірлер бойынша.',
      totalSpent: 'Жалпы жұмсалды',
      averageCheck: 'Орташа чек',
      costDescription: 'Тарихқа түскен кейстер бойынша.',
    },
    filters: {
      title: 'Тарих сүзгілері',
      subtitle:
        'Тек аяқталған кейстерді, сәтсіз жөндеулерді немесе тоқтатылған жағдайларды жылдам көруге болады.',
      all: 'Барлығы',
      completed: 'Аяқталған',
      failed: 'Сәтсіз',
      cancelled: 'Тоқтатылған',
      searchLabel: 'Кейстер бойынша іздеу',
      searchPlaceholder: 'Жұмыс атауы, мәселе, нәтиже, машина, инженер...',
      shown: 'Көрсетілді:',
      reset: 'Қалпына келтіру',
      resetFilters: 'Сүзгілерді қалпына келтіру',
    },
    archive: {
      emptyBadge: 'Архив бос',
      cases: 'кейс',
      hiddenInProgressPrefix: 'белсенді кейс әлі жұмыста және архивке түскен жоқ.',
      hiddenInProgressSuffix: 'Тарих тек жабылған жағдайларды көрсетеді.',
      title: 'Кейстер архиві',
      subtitle:
        'Төмендегі карточкалар жабылған жөндеулерді көрсетеді және жүйеде орындалған жұмыстар тарихы ретінде сақталады.',
      loading: 'Жөндеу тарихы жүктелуде...',
      loadError: 'Жөндеу тарихын жүктеу мүмкін болмады.',
      nothingFound: 'Ештеңе табылмады',
      nothingFoundDescription:
        'Ағымдағы сүзгілер мен іздеу бойынша тарихта ештеңе табылмады. Сүзгілерді қалпына келтіріңіз немесе басқа сұрау енгізіңіз.',
    },
    card: {
      caseFallback: 'Кейс',
      request: 'Өтінім',
      descriptionFallback: 'Кейс сипаттамасы толтырылмаған.',
      openRequest: 'Өтінімді ашу',
      engineer: 'Инженер',
      engineerPhone: 'Орындаушы телефоны',
      customerPhone: 'Тапсырыс беруші телефоны',
      location: 'Қай жерде жасалды',
      period: 'Жұмыс кезеңі',
      duration: 'Ұзақтығы',
      cost: 'Құны',
      rating: 'Баға',
      noRating: 'Баға жоқ',
      issue: 'Қандай мәселе болды',
      issueFallback: 'Ақау себебінің сипаттамасы толтырылмаған.',
      workDone: 'Не істелді',
      workDoneFallback: 'Орындалған жұмыстар сипаттамасы толтырылмаған.',
      resolution: 'Жөндеу нәтижесі',
      resolutionFallback: 'Нәтиже және қалпына келтіру толтырылмаған.',
      feedback: 'Тапсырыс берушінің пікірі',
      feedbackFallback: 'Пікір әлі қалдырылмаған.',
      partsUsed: 'Қолданылған бөлшектер',
    },
    actions: {
      findRequest: 'Өтінім табу',
      openAvailability: 'Бос күндерді ашу',
      createRequest: 'Өтінім жасау',
      openMyRequests: 'Менің өтінімдерімді ашу',
      backToRequests: 'Өтінімдерге оралу',
      backToProfile: 'Профильге оралу',
    },
    labels: {
      home: 'Басты бет',
      machineFallback: 'Жабдық',
      engineerFallback: 'Инженер',
      notSpecified: 'Көрсетілмеген',
      datesNotSpecified: 'Күндер көрсетілмеген',
      dayShort: 'күн',
      hourShort: 'сағ',
      dash: '—',
    },
    statuses: {
      completed: 'Аяқталды',
      failed: 'Сәтсіз',
      cancelled: 'Тоқтатылды',
      in_progress: 'Жұмыста',
    },
    priorities: {
      critical: 'Өте шұғыл',
      high: 'Жоғары',
      medium: 'Орташа',
      low: 'Төмен',
    },
  },
} as const;

type HistoryCopy = (typeof HISTORY_COPY)[keyof typeof HISTORY_COPY];

function roleKey(role: HistoryRole): 'customer' | 'engineer' | 'default' {
  if (role === 'customer' || role === 'engineer') return role;
  return 'default';
}

function getRolePageTitle(role: HistoryRole, copy: HistoryCopy): string {
  return copy.titles[roleKey(role)];
}

function getRolePageSubtitle(role: HistoryRole, copy: HistoryCopy): string {
  return copy.subtitles[roleKey(role)];
}

function getEmptyStateTitle(role: HistoryRole, copy: HistoryCopy): string {
  return copy.emptyTitles[roleKey(role)];
}

function getEmptyStateDescription(role: HistoryRole, copy: HistoryCopy): string {
  return copy.emptyDescriptions[roleKey(role)];
}

function getMachineFallbackLabel(machineId: number, copy: HistoryCopy): string {
  return `${copy.labels.machineFallback} #${machineId}`;
}

function getEngineerFallbackLabel(engineerId: number, copy: HistoryCopy): string {
  return `${copy.labels.engineerFallback} #${engineerId}`;
}

function statusLabel(status: string, copy: HistoryCopy): string {
  return copy.statuses[status as keyof typeof copy.statuses] ?? status;
}

function priorityLabel(priority: string, copy: HistoryCopy): string {
  return copy.priorities[priority as keyof typeof copy.priorities] ?? priority;
}

function formatCurrency(cost: number | undefined, copy: HistoryCopy, locale: string): string {
  if (!cost) return copy.labels.notSpecified;
  return `₸${cost.toLocaleString(locale)}`;
}

function formatDuration(hours: number | undefined, copy: HistoryCopy): string {
  if (!hours || hours <= 0) return copy.labels.notSpecified;
  if (hours % 24 === 0) return `${Math.round(hours / 24)} ${copy.labels.dayShort}`;
  return `${hours} ${copy.labels.hourShort}`;
}

function formatDateRange(
  startDate: string | undefined,
  endDate: string | undefined,
  copy: HistoryCopy,
  locale: string
): string {
  if (!startDate && !endDate) return copy.labels.datesNotSpecified;

  const formatDate = (value?: string) => {
    if (!value) return copy.labels.dash;
    return new Date(value).toLocaleDateString(locale, {
      day: '2-digit',
      month: 'long',
      year: 'numeric',
    });
  };

  const start = formatDate(startDate);
  const end = formatDate(endDate);
  if (!endDate || start === end) return start;
  return `${start} - ${end}`;
}

function getPhoneHref(phone: string): string {
  const normalized = phone.trim().replace(/[^\d+]/g, '');
  return normalized ? `tel:${normalized}` : '#';
}

function HistoryMetrics({
  closedCount,
  completedCount,
  averageRating,
  costValue,
  costLabel,
  copy,
  locale,
}: {
  closedCount: number;
  completedCount: number;
  averageRating?: number;
  costValue?: number;
  costLabel: string;
  copy: HistoryCopy;
  locale: string;
}) {
  return (
    <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-4">
      <div className="rounded-2xl border border-white/10 bg-white/5 p-5">
        <p className="text-text-muted-dark text-xs tracking-[0.18em] uppercase">
          {copy.metrics.inHistory}
        </p>
        <p className="text-text-dark mt-3 text-3xl font-bold">{closedCount}</p>
        <p className="text-text-muted-dark mt-2 text-sm">{copy.metrics.closedDescription}</p>
      </div>
      <div className="rounded-2xl border border-white/10 bg-white/5 p-5">
        <p className="text-text-muted-dark text-xs tracking-[0.18em] uppercase">
          {copy.metrics.completed}
        </p>
        <p className="text-text-dark mt-3 text-3xl font-bold">{completedCount}</p>
        <p className="text-text-muted-dark mt-2 text-sm">{copy.metrics.completedDescription}</p>
      </div>
      <div className="rounded-2xl border border-white/10 bg-white/5 p-5">
        <p className="text-text-muted-dark text-xs tracking-[0.18em] uppercase">
          {copy.metrics.averageRating}
        </p>
        <p className="text-text-dark mt-3 text-3xl font-bold">
          {typeof averageRating === 'number' && averageRating > 0
            ? averageRating.toFixed(1)
            : copy.labels.dash}
        </p>
        <p className="text-text-muted-dark mt-2 text-sm">{copy.metrics.ratingDescription}</p>
      </div>
      <div className="rounded-2xl border border-white/10 bg-white/5 p-5">
        <p className="text-text-muted-dark text-xs tracking-[0.18em] uppercase">{costLabel}</p>
        <p className="text-text-dark mt-3 text-3xl font-bold">
          {typeof costValue === 'number' && costValue > 0
            ? formatCurrency(Math.round(costValue), copy, locale)
            : copy.labels.dash}
        </p>
        <p className="text-text-muted-dark mt-2 text-sm">{copy.metrics.costDescription}</p>
      </div>
    </div>
  );
}

function HistoryCard({
  history,
  machineLabel,
  engineerLabel,
  locationLabel,
  isCustomerView,
  copy,
  locale,
}: {
  history: RepairHistoryRecord;
  machineLabel: string;
  engineerLabel?: string;
  locationLabel: string;
  isCustomerView: boolean;
  copy: HistoryCopy;
  locale: string;
}) {
  const duration = history.actual_duration ?? history.estimated_duration;
  const contactPhone = (isCustomerView ? history.engineer_phone : history.customer_phone)?.trim();
  const contactPhoneLabel = isCustomerView ? copy.card.engineerPhone : copy.card.customerPhone;

  return (
    <div className="rounded-2xl border border-white/10 bg-white/5 p-5">
      <div className="flex flex-col gap-4 lg:flex-row lg:items-start lg:justify-between">
        <div className="space-y-3">
          <div className="flex flex-wrap items-center gap-2">
            <h3 className="text-text-dark text-lg font-semibold">
              {history.title || `${copy.card.caseFallback} #${history.id}`}
            </h3>
            <Badge variant={getRepairHistoryStatusVariant(history.status)}>
              {statusLabel(history.status, copy)}
            </Badge>
            <Badge variant={getRepairHistoryPriorityVariant(history.priority)}>
              {priorityLabel(history.priority, copy)}
            </Badge>
          </div>

          <div className="text-text-muted-dark flex flex-wrap gap-x-5 gap-y-2 text-sm">
            <span>{machineLabel}</span>
            <span>
              {copy.card.request} #{history.request_id}
            </span>
            {isCustomerView && engineerLabel && (
              <span>
                {copy.card.engineer}:{' '}
                <Link
                  href={`/engineers/${history.engineer_id}`}
                  className="text-primary hover:underline"
                >
                  {engineerLabel}
                </Link>
              </span>
            )}
          </div>

          <p className="text-text-muted-dark max-w-4xl text-sm">
            {history.description || copy.card.descriptionFallback}
          </p>
        </div>

        <Button
          variant="outline"
          size="sm"
          onClick={() => {
            window.location.href = `/requests/${history.request_id}`;
          }}
        >
          {copy.card.openRequest}
        </Button>
      </div>

      <div className="mt-5 grid gap-4 md:grid-cols-2 xl:grid-cols-3 2xl:grid-cols-6">
        <div className="rounded-xl border border-white/10 bg-black/10 p-4">
          <p className="text-text-muted-dark text-xs tracking-[0.16em] uppercase">
            {copy.card.location}
          </p>
          <p className="text-text-dark mt-2 text-sm font-semibold">{locationLabel}</p>
        </div>
        <div className="rounded-xl border border-white/10 bg-black/10 p-4">
          <p className="text-text-muted-dark text-xs tracking-[0.16em] uppercase">
            {contactPhoneLabel}
          </p>
          {contactPhone ? (
            <a
              href={getPhoneHref(contactPhone)}
              className="text-primary mt-2 inline-block text-sm font-semibold hover:underline"
            >
              {contactPhone}
            </a>
          ) : (
            <p className="text-text-dark mt-2 text-sm font-semibold">{copy.labels.notSpecified}</p>
          )}
        </div>
        <div className="rounded-xl border border-white/10 bg-black/10 p-4">
          <p className="text-text-muted-dark text-xs tracking-[0.16em] uppercase">
            {copy.card.period}
          </p>
          <p className="text-text-dark mt-2 text-sm font-semibold">
            {formatDateRange(history.start_date, history.end_date, copy, locale)}
          </p>
        </div>
        <div className="rounded-xl border border-white/10 bg-black/10 p-4">
          <p className="text-text-muted-dark text-xs tracking-[0.16em] uppercase">
            {copy.card.duration}
          </p>
          <p className="text-text-dark mt-2 text-sm font-semibold">
            {formatDuration(duration, copy)}
          </p>
        </div>
        <div className="rounded-xl border border-white/10 bg-black/10 p-4">
          <p className="text-text-muted-dark text-xs tracking-[0.16em] uppercase">
            {copy.card.cost}
          </p>
          <p className="text-text-dark mt-2 text-sm font-semibold">
            {formatCurrency(history.cost, copy, locale)}
          </p>
        </div>
        <div className="rounded-xl border border-white/10 bg-black/10 p-4">
          <p className="text-text-muted-dark text-xs tracking-[0.16em] uppercase">
            {copy.card.rating}
          </p>
          <p className="text-text-dark mt-2 text-sm font-semibold">
            {history.quality_rating ? `${history.quality_rating}/5` : copy.card.noRating}
          </p>
        </div>
      </div>

      <div className="mt-5 grid gap-4 xl:grid-cols-2">
        <div className="rounded-xl border border-white/10 bg-black/10 p-4">
          <p className="text-text-muted-dark text-xs tracking-[0.16em] uppercase">
            {copy.card.issue}
          </p>
          <p className="text-text-dark mt-2 text-sm whitespace-pre-line">
            {history.issues || copy.card.issueFallback}
          </p>
        </div>
        <div className="rounded-xl border border-white/10 bg-black/10 p-4">
          <p className="text-text-muted-dark text-xs tracking-[0.16em] uppercase">
            {copy.card.workDone}
          </p>
          <p className="text-text-dark mt-2 text-sm whitespace-pre-line">
            {history.work_performed || copy.card.workDoneFallback}
          </p>
        </div>
      </div>

      <div className="mt-4 grid gap-4 xl:grid-cols-2">
        <div className="rounded-xl border border-white/10 bg-black/10 p-4">
          <p className="text-text-muted-dark text-xs tracking-[0.16em] uppercase">
            {copy.card.resolution}
          </p>
          <p className="text-text-dark mt-2 text-sm whitespace-pre-line">
            {history.resolution || copy.card.resolutionFallback}
          </p>
        </div>
        <div className="rounded-xl border border-white/10 bg-black/10 p-4">
          <p className="text-text-muted-dark text-xs tracking-[0.16em] uppercase">
            {copy.card.feedback}
          </p>
          <p className="text-text-dark mt-2 text-sm whitespace-pre-line">
            {history.customer_feedback || copy.card.feedbackFallback}
          </p>
        </div>
      </div>

      {history.parts_used.length > 0 && (
        <div className="mt-4">
          <p className="text-text-muted-dark text-xs tracking-[0.16em] uppercase">
            {copy.card.partsUsed}
          </p>
          <div className="mt-3 flex flex-wrap gap-2">
            {history.parts_used.map(part => (
              <span
                key={`${history.id}-${part}`}
                className="border-primary/30 bg-primary/10 text-primary rounded-full border px-3 py-1 text-sm"
              >
                {part}
              </span>
            ))}
          </div>
        </div>
      )}
    </div>
  );
}

export default function HistoryPage() {
  const { user } = useAuth();
  const { language } = useLanguage();
  const copy = HISTORY_COPY[language];
  const locale = language === 'kz' ? 'kk-KZ' : 'ru-RU';
  const historyFilters = useMemo(() => ({ limit: 100 }), []);
  const { data: histories = [], isLoading, error } = useRepairHistories(historyFilters);
  const { data: stats, isLoading: statsLoading } = useRepairHistoryStats();

  const [activeTab, setActiveTab] = useState<RepairHistoryTab>('all');
  const [searchQuery, setSearchQuery] = useState('');
  const [machineLabels, setMachineLabels] = useState<MachineLabelMap>({});
  const [engineerLabels, setEngineerLabels] = useState<EngineerLabelMap>({});
  const [requestLocations, setRequestLocations] = useState<RequestLocationMap>({});

  const pageTitle = getRolePageTitle(user?.role, copy);
  const breadcrumbs = [
    {
      label: copy.labels.home,
      href: '/dashboard',
      icon: <span className="material-symbols-outlined text-sm">home</span>,
    },
    { label: pageTitle },
  ];

  useEffect(() => {
    let isActive = true;

    const loadRelatedLabels = async () => {
      const uniqueMachineIds = Array.from(
        new Set(histories.map(history => history.machine_id).filter(Boolean))
      );
      const uniqueRequestIds = Array.from(
        new Set(histories.map(history => history.request_id).filter(Boolean))
      );
      const uniqueEngineerIds =
        user?.role === 'customer'
          ? Array.from(new Set(histories.map(history => history.engineer_id).filter(Boolean)))
          : [];

      const [machineEntries, requestEntries, engineerEntries] = await Promise.all([
        Promise.all(
          uniqueMachineIds.map(async machineId => {
            try {
              const response = await MachineService.getMachine(machineId);
              const machine = response.data;
              const label = machine
                ? `${machine.manufacturer} ${machine.model}`.trim()
                : getMachineFallbackLabel(machineId, copy);

              return [machineId, label] as const;
            } catch {
              return [machineId, getMachineFallbackLabel(machineId, copy)] as const;
            }
          })
        ),
        Promise.all(
          uniqueRequestIds.map(async requestId => {
            try {
              const response = await RequestService.getRequest(String(requestId));
              const location = response.data?.location?.trim();

              return [requestId, location || copy.labels.notSpecified] as const;
            } catch {
              return [requestId, copy.labels.notSpecified] as const;
            }
          })
        ),
        Promise.all(
          uniqueEngineerIds.map(async engineerId => {
            try {
              const response = await UserService.getEngineerPublicProfile(String(engineerId));
              const engineer = response.data;
              const fullName = [engineer?.firstName, engineer?.lastName]
                .filter(Boolean)
                .join(' ')
                .trim();
              const label =
                fullName || engineer?.email || getEngineerFallbackLabel(engineerId, copy);

              return [engineerId, label] as const;
            } catch {
              return [engineerId, getEngineerFallbackLabel(engineerId, copy)] as const;
            }
          })
        ),
      ]);

      if (!isActive) return;

      setMachineLabels(Object.fromEntries(machineEntries));
      setRequestLocations(Object.fromEntries(requestEntries));
      setEngineerLabels(Object.fromEntries(engineerEntries));
    };

    if (histories.length === 0) {
      setMachineLabels({});
      setEngineerLabels({});
      setRequestLocations({});
      return undefined;
    }

    loadRelatedLabels();

    return () => {
      isActive = false;
    };
  }, [copy, histories, user?.role]);

  const archivedHistories = useMemo(
    () =>
      histories
        .filter(isArchivedRepairHistory)
        .slice()
        .sort((left, right) => {
          const rightDate = new Date(
            right.end_date ?? right.updated_at ?? right.created_at
          ).getTime();
          const leftDate = new Date(left.end_date ?? left.updated_at ?? left.created_at).getTime();

          return rightDate - leftDate;
        }),
    [histories]
  );

  const hiddenInProgressCount = histories.filter(
    history => history.status === 'in_progress'
  ).length;

  const filteredHistories = useMemo(() => {
    const normalizedQuery = searchQuery.trim().toLowerCase();

    return archivedHistories.filter(history => {
      if (activeTab !== 'all' && history.status !== activeTab) return false;
      if (!normalizedQuery) return true;

      const machineLabel =
        machineLabels[history.machine_id] ?? getMachineFallbackLabel(history.machine_id, copy);
      const engineerLabel =
        engineerLabels[history.engineer_id] ?? getEngineerFallbackLabel(history.engineer_id, copy);
      const locationLabel = requestLocations[history.request_id] ?? copy.labels.notSpecified;

      return buildRepairHistorySearchIndex(
        history,
        machineLabel,
        engineerLabel,
        locationLabel
      ).includes(normalizedQuery);
    });
  }, [
    activeTab,
    archivedHistories,
    copy,
    engineerLabels,
    machineLabels,
    requestLocations,
    searchQuery,
  ]);

  const countsByTab = useMemo(
    () => ({
      all: archivedHistories.length,
      completed: archivedHistories.filter(history => history.status === 'completed').length,
      failed: archivedHistories.filter(history => history.status === 'failed').length,
      cancelled: archivedHistories.filter(history => history.status === 'cancelled').length,
    }),
    [archivedHistories]
  );

  const derivedTotalCost = useMemo(
    () => archivedHistories.reduce((total, history) => total + (history.cost || 0), 0),
    [archivedHistories]
  );

  const derivedAverageCost = useMemo(() => {
    if (archivedHistories.length === 0) return undefined;
    return derivedTotalCost / archivedHistories.length;
  }, [archivedHistories.length, derivedTotalCost]);

  const derivedAverageRating = useMemo(() => {
    const ratedHistories = archivedHistories.filter(
      history => typeof history.quality_rating === 'number' && history.quality_rating > 0
    );
    if (ratedHistories.length === 0) return undefined;
    return (
      ratedHistories.reduce((sum, history) => sum + (history.quality_rating ?? 0), 0) /
      ratedHistories.length
    );
  }, [archivedHistories]);

  const handleResetFilters = () => {
    setActiveTab('all');
    setSearchQuery('');
  };

  const closedCount = Math.max(
    countsByTab.all,
    (stats?.completed_repairs ?? 0) + (stats?.failed_repairs ?? 0) + (stats?.cancelled_repairs ?? 0)
  );
  const completedCount = Math.max(countsByTab.completed, stats?.completed_repairs ?? 0);
  const isCustomerView = user?.role === 'customer';
  const averageRating =
    typeof stats?.average_rating === 'number' && stats.average_rating > 0
      ? stats.average_rating
      : derivedAverageRating;
  const costMetric = isCustomerView
    ? (stats?.total_cost ?? 0) > 0
      ? stats?.total_cost
      : derivedTotalCost
    : (stats?.average_cost ?? 0) > 0
      ? stats?.average_cost
      : derivedAverageCost;

  return (
    <Layout title={pageTitle} breadcrumbs={breadcrumbs} showSearch={false}>
      <div className="space-y-6">
        <Card>
          <CardHeader
            title={pageTitle}
            subtitle={getRolePageSubtitle(user?.role, copy)}
            action={
              <Badge variant="primary">
                {countsByTab.all > 0
                  ? `${countsByTab.all} ${copy.archive.cases}`
                  : copy.archive.emptyBadge}
              </Badge>
            }
          />
          <CardContent className="space-y-4">
            <HistoryMetrics
              closedCount={closedCount}
              completedCount={completedCount}
              averageRating={averageRating}
              costValue={costMetric}
              costLabel={isCustomerView ? copy.metrics.totalSpent : copy.metrics.averageCheck}
              copy={copy}
              locale={locale}
            />

            {hiddenInProgressCount > 0 && (
              <div className="border-primary/20 bg-primary/10 text-primary rounded-2xl border px-4 py-3 text-sm">
                {hiddenInProgressCount} {copy.archive.hiddenInProgressPrefix}{' '}
                {copy.archive.hiddenInProgressSuffix}
              </div>
            )}
          </CardContent>
        </Card>

        <Card>
          <CardHeader title={copy.filters.title} subtitle={copy.filters.subtitle} />
          <CardContent className="space-y-4">
            <Tabs
              defaultValue="all"
              value={activeTab}
              onValueChange={value => setActiveTab(value as RepairHistoryTab)}
            >
              <TabsList>
                <TabsTrigger value="all">{copy.filters.all}</TabsTrigger>
                <TabsTrigger value="completed">{copy.filters.completed}</TabsTrigger>
                <TabsTrigger value="failed">{copy.filters.failed}</TabsTrigger>
                <TabsTrigger value="cancelled">{copy.filters.cancelled}</TabsTrigger>
              </TabsList>
            </Tabs>

            <div className="grid gap-4 lg:grid-cols-[minmax(0,1fr)_auto_auto]">
              <Input
                label={copy.filters.searchLabel}
                value={searchQuery}
                onChange={event => setSearchQuery(event.target.value)}
                placeholder={copy.filters.searchPlaceholder}
                leftIcon={<span className="material-symbols-outlined text-sm">search</span>}
              />
              <div className="flex items-end">
                <div className="text-text-muted-dark rounded-xl border border-white/10 bg-white/5 px-4 py-3 text-sm">
                  {copy.filters.shown}{' '}
                  <span className="text-text-dark font-semibold">{filteredHistories.length}</span>
                </div>
              </div>
              <div className="flex items-end">
                <Button variant="outline" onClick={handleResetFilters}>
                  {copy.filters.reset}
                </Button>
              </div>
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardHeader title={copy.archive.title} subtitle={copy.archive.subtitle} />
          <CardContent className="space-y-4">
            {isLoading || statsLoading ? (
              <div className="py-10 text-center">
                <div className="border-primary mx-auto h-8 w-8 animate-spin rounded-full border-4 border-t-transparent" />
                <p className="text-text-muted-dark mt-3 text-sm">{copy.archive.loading}</p>
              </div>
            ) : error ? (
              <div className="rounded-2xl border border-red-500/30 bg-red-500/10 px-4 py-3 text-sm text-red-200">
                {error instanceof Error ? error.message : copy.archive.loadError}
              </div>
            ) : archivedHistories.length === 0 ? (
              <div className="rounded-2xl border border-white/10 bg-white/5 px-6 py-12 text-center">
                <div className="bg-primary/10 mx-auto mb-4 flex h-16 w-16 items-center justify-center rounded-full">
                  <span className="material-symbols-outlined text-primary text-3xl">history</span>
                </div>
                <h3 className="text-text-dark text-xl font-semibold">
                  {getEmptyStateTitle(user?.role, copy)}
                </h3>
                <p className="text-text-muted-dark mx-auto mt-2 max-w-2xl text-sm">
                  {getEmptyStateDescription(user?.role, copy)}
                </p>
                <div className="mt-6 flex flex-wrap justify-center gap-3">
                  {user?.role === 'engineer' ? (
                    <>
                      <Button onClick={() => (window.location.href = '/requests/browse')}>
                        {copy.actions.findRequest}
                      </Button>
                      <Button
                        variant="outline"
                        onClick={() => (window.location.href = '/availability')}
                      >
                        {copy.actions.openAvailability}
                      </Button>
                    </>
                  ) : (
                    <>
                      <Button onClick={() => (window.location.href = '/requests/create')}>
                        {copy.actions.createRequest}
                      </Button>
                      <Button variant="outline" onClick={() => (window.location.href = '/requests')}>
                        {copy.actions.openMyRequests}
                      </Button>
                    </>
                  )}
                </div>
              </div>
            ) : filteredHistories.length === 0 ? (
              <div className="rounded-2xl border border-white/10 bg-white/5 px-6 py-12 text-center">
                <div className="bg-primary/10 mx-auto mb-4 flex h-16 w-16 items-center justify-center rounded-full">
                  <span className="material-symbols-outlined text-primary text-3xl">
                    filter_alt_off
                  </span>
                </div>
                <h3 className="text-text-dark text-xl font-semibold">
                  {copy.archive.nothingFound}
                </h3>
                <p className="text-text-muted-dark mx-auto mt-2 max-w-2xl text-sm">
                  {copy.archive.nothingFoundDescription}
                </p>
                <div className="mt-6">
                  <Button variant="outline" onClick={handleResetFilters}>
                    {copy.filters.resetFilters}
                  </Button>
                </div>
              </div>
            ) : (
              filteredHistories.map(history => (
                <HistoryCard
                  key={history.id}
                  history={history}
                  machineLabel={
                    machineLabels[history.machine_id] ??
                    getMachineFallbackLabel(history.machine_id, copy)
                  }
                  engineerLabel={
                    isCustomerView
                      ? (engineerLabels[history.engineer_id] ??
                        getEngineerFallbackLabel(history.engineer_id, copy))
                      : undefined
                  }
                  locationLabel={requestLocations[history.request_id] ?? copy.labels.notSpecified}
                  isCustomerView={isCustomerView}
                  copy={copy}
                  locale={locale}
                />
              ))
            )}
          </CardContent>
        </Card>

        <div className="flex justify-end">
          <Link
            href={user?.role === 'customer' ? '/requests' : '/profile'}
            className="text-primary text-sm hover:underline"
          >
            {user?.role === 'customer' ? copy.actions.backToRequests : copy.actions.backToProfile}
          </Link>
        </div>
      </div>
    </Layout>
  );
}
