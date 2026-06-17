'use client';

import React, { useState, useRef, useEffect } from 'react';
import { cn } from '@/lib/utils';

interface SelectOption {
  value: string;
  label: string;
  icon?: React.ReactNode;
  disabled?: boolean;
}

interface SelectProps {
  options: SelectOption[];
  value?: string;
  defaultValue?: string;
  placeholder?: string;
  onValueChange?: (value: string) => void;
  disabled?: boolean;
  error?: string;
  label?: string;
  className?: string;
  multiple?: boolean;
}

const Select: React.FC<SelectProps> = ({
  options,
  value: controlledValue,
  defaultValue,
  placeholder = 'Select an option...',
  onValueChange,
  disabled = false,
  error,
  label,
  className,
  multiple = false,
}) => {
  const [internalValue, setInternalValue] = useState<string | string[]>(
    multiple ? [] : (defaultValue || '')
  );
  const [isOpen, setIsOpen] = useState(false);
  const selectRef = useRef<HTMLDivElement>(null);

  const value = controlledValue ?? internalValue;

  useEffect(() => {
    const handleClickOutside = (event: MouseEvent) => {
      if (selectRef.current && !selectRef.current.contains(event.target as Node)) {
        setIsOpen(false);
      }
    };

    const handleEscape = (event: KeyboardEvent) => {
      if (event.key === 'Escape') {
        setIsOpen(false);
      }
    };

    if (isOpen) {
      document.addEventListener('mousedown', handleClickOutside);
      document.addEventListener('keydown', handleEscape);
    }

    return () => {
      document.removeEventListener('mousedown', handleClickOutside);
      document.removeEventListener('keydown', handleEscape);
    };
  }, [isOpen]);

  const handleSelect = (optionValue: string) => {
    let newValue: string | string[];

    if (multiple) {
      const currentValues = Array.isArray(value) ? value : [];
      if (currentValues.includes(optionValue)) {
        newValue = currentValues.filter(v => v !== optionValue);
      } else {
        newValue = [...currentValues, optionValue];
      }
    } else {
      newValue = optionValue;
      setIsOpen(false);
    }

    if (controlledValue === undefined) {
      setInternalValue(newValue);
    }
    
    if (multiple) {
      onValueChange?.(Array.isArray(newValue) ? newValue.join(',') : newValue);
    } else {
      onValueChange?.(newValue as string);
    }
  };

  const getDisplayValue = () => {
    if (multiple) {
      const values = Array.isArray(value) ? value : [];
      if (values.length === 0) return placeholder;
      if (values.length === 1) {
        const option = options.find(opt => opt.value === values[0]);
        return option?.label || values[0];
      }
      return `${values.length} selected`;
    } else {
      if (!value) return placeholder;
      const option = options.find(opt => opt.value === value);
      return option?.label || value;
    }
  };

  const isSelected = (optionValue: string) => {
    if (multiple) {
      return Array.isArray(value) ? value.includes(optionValue) : false;
    }
    return value === optionValue;
  };

  const triggerClasses = cn(
    'flex w-full items-center justify-between rounded-lg border px-3 py-2 text-sm',
    'bg-surface-light dark:bg-surface-dark',
    'text-text-light dark:text-text-dark',
    'transition-colors duration-200',
    'focus:outline-none focus:ring-2 focus:ring-primary focus:border-transparent',
    error
      ? 'border-error focus:ring-error'
      : 'border-border-light dark:border-border-dark',
    disabled
      ? 'cursor-not-allowed opacity-50'
      : 'cursor-pointer hover:border-primary/50',
    !value && 'text-text-muted-light dark:text-text-muted-dark',
    className
  );

  return (
    <div className="space-y-1">
      {label && (
        <label className="block text-sm font-medium text-text-light dark:text-text-dark">
          {label}
        </label>
      )}
      
      <div ref={selectRef} className="relative">
        <div
          className={triggerClasses}
          onClick={() => !disabled && setIsOpen(!isOpen)}
        >
          <span className="truncate">{getDisplayValue()}</span>
          <span
            className={cn(
              'material-symbols-outlined text-sm transition-transform duration-200',
              isOpen && 'rotate-180'
            )}
          >
            expand_more
          </span>
        </div>

        {isOpen && (
          <div className="absolute top-full mt-1 z-50 w-full rounded-lg border border-border-light dark:border-border-dark bg-surface-light dark:bg-surface-dark shadow-lg max-h-60 overflow-y-auto">
            {options.map((option) => (
              <div
                key={option.value}
                className={cn(
                  'flex items-center gap-3 px-3 py-2 text-sm cursor-pointer transition-colors',
                  'hover:bg-background-light dark:hover:bg-background-dark',
                  option.disabled && 'opacity-50 cursor-not-allowed',
                  isSelected(option.value) && 'bg-primary/10 text-primary'
                )}
                onClick={() => !option.disabled && handleSelect(option.value)}
              >
                {multiple && (
                  <div
                    className={cn(
                      'flex h-4 w-4 items-center justify-center rounded border',
                      isSelected(option.value)
                        ? 'bg-primary border-primary text-white'
                        : 'border-border-light dark:border-border-dark'
                    )}
                  >
                    {isSelected(option.value) && (
                      <span className="material-symbols-outlined text-xs">check</span>
                    )}
                  </div>
                )}
                
                {option.icon && (
                  <span className="flex-shrink-0">{option.icon}</span>
                )}
                
                <span className="truncate">{option.label}</span>
                
                {!multiple && isSelected(option.value) && (
                  <span className="material-symbols-outlined text-sm ml-auto">check</span>
                )}
              </div>
            ))}
          </div>
        )}
      </div>

      {error && (
        <p className="text-sm text-error flex items-center gap-1">
          <span className="material-symbols-outlined text-sm">error</span>
          {error}
        </p>
      )}
    </div>
  );
};

export default Select;
