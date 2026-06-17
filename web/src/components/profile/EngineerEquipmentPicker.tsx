'use client';

import { useMemo, useState } from 'react';
import Button from '@/components/ui/Button';
import Input from '@/components/ui/Input';
import { useSearchMachines } from '@/hooks/useMachines';
import {
  formatMachineEquipmentLabel,
  parseEngineerEquipment,
  serializeEngineerEquipment,
} from '@/lib/engineer-equipment';

interface EngineerEquipmentPickerProps {
  value: string;
  onChange: (value: string) => void;
  suggestedItems?: string[];
}

function normalize(value: string): string {
  return value.replace(/\s+/g, ' ').trim().toLowerCase();
}

export default function EngineerEquipmentPicker({
  value,
  onChange,
  suggestedItems = [],
}: EngineerEquipmentPickerProps) {
  const [query, setQuery] = useState('');
  const selectedItems = useMemo(() => parseEngineerEquipment(value), [value]);
  const selectedKeys = useMemo(
    () => new Set(selectedItems.map(item => normalize(item))),
    [selectedItems]
  );
  const normalizedQuery = query.replace(/\s+/g, ' ').trim();
  const { data: searchResults, isLoading } = useSearchMachines(normalizedQuery, 1, 8);

  const machineSuggestions = useMemo(() => {
    const machines = searchResults?.items ?? searchResults?.data ?? [];

    return machines
      .map(machine => formatMachineEquipmentLabel(machine))
      .filter(label => !selectedKeys.has(normalize(label)))
      .slice(0, 6);
  }, [searchResults?.data, searchResults?.items, selectedKeys]);

  const historySuggestions = useMemo(
    () =>
      suggestedItems
        .map(item => item.replace(/\s+/g, ' ').trim())
        .filter(item => item && !selectedKeys.has(normalize(item)))
        .slice(0, 6),
    [selectedKeys, suggestedItems]
  );

  const exactSuggestionExists = machineSuggestions.some(
    suggestion => normalize(suggestion) === normalize(normalizedQuery)
  );
  const canAddCustom =
    normalizedQuery.length >= 2 &&
    !selectedKeys.has(normalize(normalizedQuery)) &&
    !exactSuggestionExists;

  const addItem = (item: string) => {
    const normalizedItem = item.replace(/\s+/g, ' ').trim();
    if (!normalizedItem || selectedKeys.has(normalize(normalizedItem))) {
      return;
    }

    onChange(serializeEngineerEquipment([...selectedItems, normalizedItem]));
    setQuery('');
  };

  const removeItem = (item: string) => {
    onChange(serializeEngineerEquipment(selectedItems.filter(current => current !== item)));
  };

  return (
    <div className="space-y-3">
      {selectedItems.length > 0 ? (
        <div className="flex flex-wrap gap-2">
          {selectedItems.map(item => (
            <button
              key={item}
              type="button"
              onClick={() => removeItem(item)}
              className="border-primary/30 bg-primary/10 text-primary hover:bg-primary hover:text-white inline-flex items-center gap-1.5 rounded-full border px-3 py-1.5 text-sm font-medium transition-colors"
              title="Убрать из профиля"
            >
              {item}
              <span className="material-symbols-outlined text-sm">close</span>
            </button>
          ))}
        </div>
      ) : (
        <div className="text-text-muted-dark rounded-xl border border-dashed border-white/10 bg-white/5 p-4 text-sm">
          Пока ничего не выбрано. Начните вводить производителя, модель или тип оборудования.
        </div>
      )}

      <div className="relative">
        <Input
          value={query}
          onChange={event => setQuery(event.target.value)}
          placeholder="Например: Bodor A-1500, HAAS VF-2, пресс, CNC"
        />

        {normalizedQuery && (
          <div className="border-border-dark bg-surface-dark absolute z-20 mt-2 max-h-72 w-full overflow-y-auto rounded-xl border shadow-xl">
            <div className="p-2">
              {isLoading && (
                <div className="text-text-muted-dark px-3 py-2 text-sm">Ищем в базе...</div>
              )}

              {!isLoading && machineSuggestions.length === 0 && !canAddCustom && (
                <div className="text-text-muted-dark px-3 py-2 text-sm">
                  Совпадений в базе не найдено.
                </div>
              )}

              {machineSuggestions.map(suggestion => (
                <button
                  key={suggestion}
                  type="button"
                  onClick={() => addItem(suggestion)}
                  className="hover:bg-primary/10 flex w-full items-center gap-2 rounded-lg px-3 py-2 text-left text-sm text-text-dark transition-colors"
                >
                  <span className="material-symbols-outlined text-primary text-base">
                    precision_manufacturing
                  </span>
                  <span>{suggestion}</span>
                </button>
              ))}

              {canAddCustom && (
                <button
                  type="button"
                  onClick={() => addItem(normalizedQuery)}
                  className="hover:bg-primary/10 flex w-full items-center gap-2 rounded-lg px-3 py-2 text-left text-sm text-text-dark transition-colors"
                >
                  <span className="material-symbols-outlined text-primary text-base">add</span>
                  <span>Добавить свое: {normalizedQuery}</span>
                </button>
              )}
            </div>
          </div>
        )}
      </div>

      {historySuggestions.length > 0 && (
        <div>
          <p className="text-text-muted-dark mb-2 text-xs font-medium tracking-wider uppercase">
            Из истории ремонтов
          </p>
          <div className="flex flex-wrap gap-2">
            {historySuggestions.map(item => (
              <Button key={item} type="button" size="sm" variant="outline" onClick={() => addItem(item)}>
                {item}
              </Button>
            ))}
          </div>
        </div>
      )}

      <p className="text-text-muted-dark text-xs">
        Эти позиции будут видны заказчикам в публичном профиле инженера.
      </p>
    </div>
  );
}
