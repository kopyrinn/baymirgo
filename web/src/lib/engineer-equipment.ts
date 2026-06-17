import { Machine } from '@/types';

export function parseEngineerEquipment(value?: string | null): string[] {
  if (!value) {
    return [];
  }

  const seen = new Set<string>();

  return value
    .split(/[\n;,]+/)
    .map(item => item.replace(/\s+/g, ' ').trim())
    .filter(item => {
      if (!item) return false;

      const key = item.toLowerCase();
      if (seen.has(key)) return false;

      seen.add(key);
      return true;
    });
}

export function serializeEngineerEquipment(items: string[]): string {
  const seen = new Set<string>();

  return items
    .map(item => item.replace(/\s+/g, ' ').trim())
    .filter(item => {
      if (!item) return false;

      const key = item.toLowerCase();
      if (seen.has(key)) return false;

      seen.add(key);
      return true;
    })
    .join('\n');
}

export function formatMachineEquipmentLabel(machine: Machine): string {
  const title = [machine.manufacturer, machine.model].filter(Boolean).join(' ').trim();
  const year = machine.year ? `(${machine.year})` : '';
  const country = machine.country ? `, ${machine.country}` : '';

  return `${title || `Оборудование #${machine.id}`} ${year}${country}`.trim();
}
