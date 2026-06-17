'use client';

import { FormEvent, useEffect, useMemo, useState } from 'react';
import { Button, Input, Modal, ModalContent, ModalFooter } from '@/components/ui';
import { CompleteWorkData, RepairRequest } from '@/types';

interface CompleteWorkModalProps {
  isOpen: boolean;
  request?: RepairRequest | null;
  isLoading?: boolean;
  error?: string;
  onClose: () => void;
  onSubmit: (data: CompleteWorkData) => Promise<void>;
}

const textareaClassName =
  'min-h-[86px] w-full resize-y rounded-lg border border-border-light bg-surface-light px-3 py-2 text-sm text-text-light placeholder:text-text-muted-light transition-colors focus:border-transparent focus:outline-none focus:ring-2 focus:ring-primary dark:border-border-dark dark:bg-surface-dark dark:text-text-dark dark:placeholder:text-text-muted-dark';

function splitParts(value: string) {
  return value
    .split(',')
    .map(part => part.trim())
    .filter(Boolean);
}

function getInitialCost(request?: RepairRequest | null) {
  const value = request?.engineer_proposed_price ?? request?.budget;
  return value != null ? String(value) : '0';
}

export default function CompleteWorkModal({
  isOpen,
  request,
  isLoading = false,
  error,
  onClose,
  onSubmit,
}: CompleteWorkModalProps) {
  const [issues, setIssues] = useState('');
  const [workPerformed, setWorkPerformed] = useState('');
  const [resolution, setResolution] = useState('');
  const [partsUsed, setPartsUsed] = useState('');
  const [actualDuration, setActualDuration] = useState('1');
  const [cost, setCost] = useState('');
  const [localError, setLocalError] = useState('');

  useEffect(() => {
    if (!isOpen) {
      return;
    }

    setIssues(request?.description?.trim() || '');
    setWorkPerformed('');
    setResolution('');
    setPartsUsed('');
    setActualDuration('1');
    setCost(getInitialCost(request));
    setLocalError('');
  }, [isOpen, request]);

  const validationMessages = useMemo(() => {
    const messages: string[] = [];
    const durationValue = Number(actualDuration);
    const costValue = Number(cost);

    if (issues.trim().length < 10) {
      messages.push('что было неисправно: минимум 10 символов');
    }
    if (workPerformed.trim().length < 10) {
      messages.push('что сделали: минимум 10 символов');
    }
    if (resolution.trim().length < 10) {
      messages.push('как решено: минимум 10 символов');
    }
    if (Number.isNaN(durationValue) || durationValue <= 0) {
      messages.push('фактические часы должны быть больше 0');
    }
    if (Number.isNaN(costValue) || costValue < 0) {
      messages.push('стоимость должна быть 0 или больше');
    }

    return messages;
  }, [actualDuration, cost, issues, resolution, workPerformed]);

  const canSubmit = validationMessages.length === 0;

  const handleSubmit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    setLocalError('');

    const durationValue = Number(actualDuration);
    const costValue = Number(cost);

    if (!canSubmit || Number.isNaN(durationValue) || Number.isNaN(costValue)) {
      setLocalError(`Дописать нужно: ${validationMessages.join('; ')}.`);
      return;
    }

    await onSubmit({
      issues: issues.trim(),
      work_performed: workPerformed.trim(),
      resolution: resolution.trim(),
      parts_used: splitParts(partsUsed),
      actual_duration: durationValue,
      cost: costValue,
      attachments: [],
    });
  };

  return (
    <Modal
      isOpen={isOpen}
      onClose={onClose}
      title="Завершить работу"
      description={request ? request.title : undefined}
      size="lg"
      closeOnOverlayClick={!isLoading}
    >
      <form onSubmit={handleSubmit}>
        <ModalContent className="space-y-4">
          {(localError || error) && (
            <div className="rounded-lg border border-error/30 bg-error/10 px-4 py-3 text-sm text-error">
              {localError || error}
            </div>
          )}

          <div className="grid gap-4 md:grid-cols-2">
            <Input
              label="Фактические часы"
              type="number"
              min={1}
              step={1}
              required
              value={actualDuration}
              onChange={event => setActualDuration(event.target.value)}
            />
            <Input
              label="Итоговая стоимость"
              type="number"
              min={0}
              step={0.01}
              required
              value={cost}
              onChange={event => setCost(event.target.value)}
            />
          </div>

          <div>
            <label className="mb-1 block text-sm font-medium text-text-light dark:text-text-dark">
              Что было неисправно <span className="text-error">*</span>
            </label>
            <textarea
              className={textareaClassName}
              required
              value={issues}
              onChange={event => setIssues(event.target.value)}
              placeholder="Например: не запускался узел подачи, ошибка датчика давления..."
            />
          </div>

          <div>
            <label className="mb-1 block text-sm font-medium text-text-light dark:text-text-dark">
              Что сделали <span className="text-error">*</span>
            </label>
            <textarea
              className={textareaClassName}
              required
              value={workPerformed}
              onChange={event => setWorkPerformed(event.target.value)}
              placeholder="Опишите выполненные работы"
            />
          </div>

          <div>
            <label className="mb-1 block text-sm font-medium text-text-light dark:text-text-dark">
              Как решено <span className="text-error">*</span>
            </label>
            <textarea
              className={textareaClassName}
              required
              value={resolution}
              onChange={event => setResolution(event.target.value)}
              placeholder="Итог ремонта и рекомендации"
            />
          </div>

          <Input
            label="Запчасти"
            helperText="Через запятую, если использовались"
            value={partsUsed}
            onChange={event => setPartsUsed(event.target.value)}
            placeholder="Фильтр, датчик, ремень"
          />

          {validationMessages.length > 0 && (
            <div className="rounded-lg border border-yellow-400/20 bg-yellow-400/10 px-4 py-3 text-sm text-yellow-200">
              Чтобы завершить: {validationMessages.join('; ')}.
            </div>
          )}
        </ModalContent>

        <ModalFooter>
          <Button type="button" variant="ghost" onClick={onClose} disabled={isLoading}>
            Отмена
          </Button>
          <Button
            type="submit"
            disabled={isLoading}
            isLoading={isLoading}
            leftIcon={<span className="material-symbols-outlined text-sm">task_alt</span>}
          >
            Завершить
          </Button>
        </ModalFooter>
      </form>
    </Modal>
  );
}
