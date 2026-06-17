'use client';

import { useEffect, useMemo, useState } from 'react';
import { useRespondToAvailabilityRequest } from '@/hooks/useRequests';
import { AvailabilityRequestResponseData, RepairRequest, RequestStatus } from '@/types';
import { Button, Input, Modal, ModalContent, ModalFooter } from '@/components/ui';

type DecisionMode = Extract<RequestStatus, 'active' | 'cancelled' | 'rejected'>;

interface LinkedSlotSummary {
  startDate: string;
  endDate: string;
}

interface AvailabilityRequestDecisionModalProps {
  isOpen: boolean;
  mode: DecisionMode | null;
  request: RepairRequest | null;
  linkedSlot?: LinkedSlotSummary | null;
  onClose: () => void;
  onSuccess?: (message: string) => void;
}

interface FormState {
  message: string;
  proposedPrice: number | '';
  estimatedDurationHours: number | '';
  proposedStartDate: string;
}

function formatDateRange(linkedSlot?: LinkedSlotSummary | null) {
  if (!linkedSlot) {
    return 'Окно не найдено';
  }

  const start = new Date(linkedSlot.startDate).toLocaleDateString('ru-RU');
  const end = new Date(linkedSlot.endDate).toLocaleDateString('ru-RU');
  return `${start} - ${end}`;
}

function getInitialMessage(mode: DecisionMode | null) {
  switch (mode) {
    case 'active':
      return 'Готов взять задачу в пределах этого окна. Ниже указал цену и ориентировочные сроки выполнения.';
    case 'cancelled':
      return 'Сейчас не смогу взять эту задачу в заявленные даты.';
    case 'rejected':
      return 'Оценил объём работ и понимаю, что задача не помещается в выбранное окно по срокам.';
    default:
      return '';
  }
}

function getAvailabilityDecisionMessage(mode: DecisionMode | null, request?: RepairRequest | null) {
  const isAcceptedRequest = request?.status === 'active';

  if (mode === 'active' && isAcceptedRequest) {
    return '\u041e\u0431\u043d\u043e\u0432\u043b\u044f\u044e \u0441\u0432\u043e\u0438 \u0443\u0441\u043b\u043e\u0432\u0438\u044f \u043f\u043e \u044d\u0442\u043e\u043c\u0443 \u0437\u0430\u043a\u0430\u0437\u0443. \u041d\u0438\u0436\u0435 \u0430\u043a\u0442\u0443\u0430\u043b\u0438\u0437\u0438\u0440\u043e\u0432\u0430\u043b \u0446\u0435\u043d\u0443, \u0441\u0440\u043e\u043a\u0438 \u0438 \u0434\u0430\u0442\u0443 \u0441\u0442\u0430\u0440\u0442\u0430.';
  }

  if (mode === 'cancelled' && isAcceptedRequest) {
    return '\u0412\u044b\u043d\u0443\u0436\u0434\u0435\u043d \u0441\u043d\u044f\u0442\u044c \u0441\u0432\u043e\u0435 \u043f\u043e\u0434\u0442\u0432\u0435\u0440\u0436\u0434\u0435\u043d\u0438\u0435 \u043f\u043e \u044d\u0442\u043e\u043c\u0443 \u0437\u0430\u043a\u0430\u0437\u0443. \u041d\u0438\u0436\u0435 \u043e\u0441\u0442\u0430\u0432\u0438\u043b \u043a\u043e\u043c\u043c\u0435\u043d\u0442\u0430\u0440\u0438\u0439 \u0434\u043b\u044f \u043a\u043b\u0438\u0435\u043d\u0442\u0430.';
  }

  return getInitialMessage(mode);
}

function shouldReuseExistingTerms(mode: DecisionMode | null) {
  return mode === 'active';
}

function getAvailabilityDecisionMeta(mode: DecisionMode | null, request?: RepairRequest | null) {
  const isAcceptedRequest = request?.status === 'active';

  if (mode === 'active' && isAcceptedRequest) {
    return {
      title:
        '\u0420\u0435\u0434\u0430\u043a\u0442\u0438\u0440\u043e\u0432\u0430\u0442\u044c \u0443\u0441\u043b\u043e\u0432\u0438\u044f \u043f\u043e \u043f\u0440\u0438\u043d\u044f\u0442\u043e\u043c\u0443 \u0437\u0430\u043a\u0430\u0437\u0443',
      description:
        '\u041e\u0431\u043d\u043e\u0432\u0438\u0442\u0435 \u043a\u043e\u043c\u043c\u0435\u043d\u0442\u0430\u0440\u0438\u0439, \u0446\u0435\u043d\u0443, \u0441\u0440\u043e\u043a \u0438 \u0434\u0430\u0442\u0443 \u0441\u0442\u0430\u0440\u0442\u0430. \u041a\u043b\u0438\u0435\u043d\u0442 \u0443\u0432\u0438\u0434\u0438\u0442 \u0432\u0430\u0448\u0438 \u0430\u043a\u0442\u0443\u0430\u043b\u044c\u043d\u044b\u0435 \u0443\u0441\u043b\u043e\u0432\u0438\u044f \u043f\u043e \u044d\u0442\u043e\u043c\u0443 \u0437\u0430\u043a\u0430\u0437\u0443.',
      submitLabel: '\u0421\u043e\u0445\u0440\u0430\u043d\u0438\u0442\u044c \u0438\u0437\u043c\u0435\u043d\u0435\u043d\u0438\u044f',
      successMessage:
        '\u0412\u0430\u0448\u0438 \u0443\u0441\u043b\u043e\u0432\u0438\u044f \u043f\u043e \u043f\u0440\u0438\u043d\u044f\u0442\u043e\u043c\u0443 \u0437\u0430\u043a\u0430\u0437\u0443 \u043e\u0431\u043d\u043e\u0432\u043b\u0435\u043d\u044b.',
    };
  }

  if (mode === 'cancelled' && isAcceptedRequest) {
    return {
      title:
        '\u041e\u0442\u043a\u0430\u0437\u0430\u0442\u044c\u0441\u044f \u043e\u0442 \u043f\u0440\u0438\u043d\u044f\u0442\u043e\u0433\u043e \u0437\u0430\u043a\u0430\u0437\u0430',
      description:
        '\u0415\u0441\u043b\u0438 \u0432\u044b \u0443\u0436\u0435 \u043f\u0440\u0438\u043d\u044f\u043b\u0438 \u0437\u0430\u043a\u0430\u0437, \u043d\u043e \u0431\u043e\u043b\u044c\u0448\u0435 \u043d\u0435 \u043c\u043e\u0436\u0435\u0442\u0435 \u0435\u0433\u043e \u0432\u0437\u044f\u0442\u044c, \u043e\u0442\u043f\u0440\u0430\u0432\u044c\u0442\u0435 \u043a\u043b\u0438\u0435\u043d\u0442\u0443 \u043f\u043e\u044f\u0441\u043d\u0435\u043d\u0438\u0435. \u0422\u0435\u043a\u0443\u0449\u0438\u0435 \u043a\u043e\u043c\u043c\u0435\u0440\u0447\u0435\u0441\u043a\u0438\u0435 \u0443\u0441\u043b\u043e\u0432\u0438\u044f \u0431\u0443\u0434\u0443\u0442 \u0441\u043d\u044f\u0442\u044b.',
      submitLabel: '\u041e\u0442\u043c\u0435\u043d\u0438\u0442\u044c \u043f\u043e\u0434\u0442\u0432\u0435\u0440\u0436\u0434\u0435\u043d\u0438\u0435',
      successMessage:
        '\u0412\u044b \u043e\u0442\u043a\u0430\u0437\u0430\u043b\u0438\u0441\u044c \u043e\u0442 \u0440\u0430\u043d\u0435\u0435 \u043f\u0440\u0438\u043d\u044f\u0442\u043e\u0433\u043e \u0437\u0430\u043a\u0430\u0437\u0430.',
    };
  }

  return null;
}

function getInitialStartDate(linkedSlot?: LinkedSlotSummary | null) {
  return linkedSlot?.startDate ?? '';
}

export default function AvailabilityRequestDecisionModal({
  isOpen,
  mode,
  request,
  linkedSlot,
  onClose,
  onSuccess,
}: AvailabilityRequestDecisionModalProps) {
  const respondMutation = useRespondToAvailabilityRequest();
  const [error, setError] = useState('');
  const [formState, setFormState] = useState<FormState>({
    message: '',
    proposedPrice: '',
    estimatedDurationHours: '',
    proposedStartDate: '',
  });

  useEffect(() => {
    if (!isOpen) {
      return;
    }

    const reuseExistingTerms = shouldReuseExistingTerms(mode);

    setError('');
    setFormState({
      message:
        reuseExistingTerms && request?.engineer_response_message?.trim()
          ? request.engineer_response_message
          : getAvailabilityDecisionMessage(mode, request),
      proposedPrice: reuseExistingTerms ? request?.engineer_proposed_price ?? '' : '',
      estimatedDurationHours: reuseExistingTerms
        ? request?.engineer_estimated_duration_hours ?? ''
        : '',
      proposedStartDate: reuseExistingTerms
        ? request?.engineer_proposed_start_date?.slice(0, 10) ?? getInitialStartDate(linkedSlot)
        : '',
    });
  }, [isOpen, linkedSlot, mode, request]);

  const modalMeta = useMemo(() => {
    const managedMeta = getAvailabilityDecisionMeta(mode, request);
    if (managedMeta) {
      return managedMeta;
    }

    switch (mode) {
      case 'active':
        return {
          title: 'Подтвердить заявку по свободной дате',
          description:
            'Укажите комментарий, цену и ориентировочный срок выполнения. Это будет сохранено как ваш ответ клиенту по выбранному окну.',
          submitLabel: 'Сохранить и принять',
          successMessage: 'Вы подтвердили заявку и сохранили свои условия работы.',
        };
      case 'cancelled':
        return {
          title: 'Отказать по заявке',
          description:
            'Напишите клиенту, почему сейчас не сможете взять задачу. При желании можно оставить ориентировочные условия как комментарий.',
          submitLabel: 'Сохранить отказ',
          successMessage: 'Вы отправили отказ по этой заявке.',
        };
      case 'rejected':
        return {
          title: 'Заявка не помещается в даты',
          description:
            'Объясните, что задача не помещается в выбранное окно, и при желании предложите ориентировочные условия или срок старта.',
          submitLabel: 'Сохранить комментарий',
          successMessage: 'Вы отметили, что задача не помещается в выбранные даты.',
        };
      default:
        return {
          title: 'Ответ на заявку',
          description: '',
          submitLabel: 'Сохранить',
          successMessage: 'Ответ сохранён.',
        };
    }
  }, [mode, request]);

  const handleChange =
    (field: keyof FormState) =>
    (event: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement>) => {
      const { value } = event.target;
      setError('');
      setFormState(current => ({
        ...current,
        [field]:
          field === 'proposedPrice' || field === 'estimatedDurationHours'
            ? value === ''
              ? ''
              : Number(value)
            : value,
      }));
    };

  const submitResponse = async () => {
    if (!request || !mode) {
      return;
    }

    const message = formState.message.trim();
    if (!message) {
      setError('Напишите комментарий для клиента.');
      return;
    }

    if (mode === 'active') {
      if (!formState.proposedPrice || formState.proposedPrice <= 0) {
        setError('Укажите ваш ценник по работе.');
        return;
      }
      if (!formState.estimatedDurationHours || formState.estimatedDurationHours <= 0) {
        setError('Укажите срок выполнения в часах.');
        return;
      }
    }

    const payload: AvailabilityRequestResponseData = {
      status: mode,
      message,
      proposed_price: formState.proposedPrice === '' ? undefined : Number(formState.proposedPrice),
      estimated_duration_hours:
        formState.estimatedDurationHours === ''
          ? undefined
          : Number(formState.estimatedDurationHours),
      proposed_start_date: formState.proposedStartDate
        ? `${formState.proposedStartDate}T09:00:00Z`
        : undefined,
    };

    try {
      await respondMutation.mutateAsync({
        id: String(request.id),
        data: payload,
      });
      onSuccess?.(modalMeta.successMessage);
      onClose();
    } catch (mutationError) {
      setError(
        mutationError instanceof Error
          ? mutationError.message
          : 'Не удалось сохранить ответ по заявке.'
      );
    }
  };

  const handleSubmit = async (event: React.FormEvent) => {
    event.preventDefault();
    await submitResponse();
  };

  return (
    <Modal isOpen={isOpen} onClose={onClose} size="lg">
      <ModalContent>
        <div className="p-6">
          <h2 className="text-text-dark text-2xl font-bold">{modalMeta.title}</h2>
          <p className="text-text-muted-dark mt-2 text-sm leading-6">{modalMeta.description}</p>

          {request && (
            <div className="mt-4 rounded-xl border border-white/10 bg-white/5 px-4 py-3 text-sm">
              <p className="text-text-muted-dark text-xs tracking-wider uppercase">Заявка и окно</p>
              <p className="text-text-dark mt-2 font-semibold">{request.title}</p>
              <p className="text-text-muted-dark mt-1">
                Привязка к окну: {formatDateRange(linkedSlot)}
              </p>
            </div>
          )}

          <form onSubmit={handleSubmit} className="mt-6 space-y-5">
            {error && (
              <div className="rounded-xl border border-red-500/30 bg-red-500/10 px-4 py-3 text-sm text-red-200">
                {error}
              </div>
            )}

            <div>
              <label className="text-text-dark mb-2 block text-sm font-semibold">
                Комментарий инженера
              </label>
              <textarea
                rows={5}
                value={formState.message}
                onChange={handleChange('message')}
                placeholder="Опишите ваши условия, ограничения или причину отказа."
                className="text-text-dark focus:ring-primary w-full rounded-lg border border-white/10 bg-white/5 px-3 py-3 text-sm placeholder:text-white/30 focus:border-transparent focus:ring-2 focus:outline-none"
              />
            </div>

            <div className="grid gap-4 md:grid-cols-2">
              <Input
                label="Ваш ценник, ₸"
                type="number"
                min="0"
                value={formState.proposedPrice}
                onChange={handleChange('proposedPrice')}
                helperText={
                  mode === 'active'
                    ? 'Обязательное поле при подтверждении.'
                    : 'Необязательно. Можно оставить альтернативную цену.'
                }
              />
              <Input
                label="Срок выполнения, часов"
                type="number"
                min="1"
                value={formState.estimatedDurationHours}
                onChange={handleChange('estimatedDurationHours')}
                helperText={
                  mode === 'active'
                    ? 'Обязательное поле при подтверждении.'
                    : 'Необязательно. Можно указать оценку по времени.'
                }
              />
            </div>

            <Input
              label="Предлагаемая дата старта"
              type="date"
              value={formState.proposedStartDate}
              onChange={handleChange('proposedStartDate')}
              helperText="Необязательно. Если укажете дату, она должна попадать в опубликованное окно."
            />
          </form>
        </div>
      </ModalContent>

      <ModalFooter>
        <Button variant="outline" onClick={onClose}>
          Закрыть
        </Button>
        <Button onClick={() => void submitResponse()} isLoading={respondMutation.isPending}>
          {modalMeta.submitLabel}
        </Button>
      </ModalFooter>
    </Modal>
  );
}
