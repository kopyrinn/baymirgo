'use client';

import React, { useState, useEffect } from 'react';
import { cn } from '@/lib/utils';

interface SearchInputProps extends Omit<React.InputHTMLAttributes<HTMLInputElement>, 'onChange'> {
  onSearch?: (value: string) => void;
  onClear?: () => void;
  debounceMs?: number;
  showClearButton?: boolean;
  isLoading?: boolean;
}

const SearchInput = React.forwardRef<HTMLInputElement, SearchInputProps>(
  (
    {
      className,
      onSearch,
      onClear,
      debounceMs = 300,
      showClearButton = true,
      isLoading = false,
      placeholder = 'Search...',
      value: controlledValue,
      ...props
    },
    ref
  ) => {
    const [internalValue, setInternalValue] = useState('');
    const value = controlledValue ?? internalValue;

    useEffect(() => {
      if (!onSearch) return;

      const timer = setTimeout(() => {
        onSearch(value as string);
      }, debounceMs);

      return () => clearTimeout(timer);
    }, [value, onSearch, debounceMs]);

    const handleChange = (e: React.ChangeEvent<HTMLInputElement>) => {
      const newValue = e.target.value;
      if (controlledValue === undefined) {
        setInternalValue(newValue);
      }
    };

    const handleClear = () => {
      if (controlledValue === undefined) {
        setInternalValue('');
      }
      onClear?.();
    };

    const inputClasses = cn(
      'flex w-full rounded-lg border bg-surface-light dark:bg-surface-dark pl-10 pr-4 py-2 text-sm',
      'text-text-light dark:text-text-dark placeholder:text-text-muted-light dark:placeholder:text-text-muted-dark',
      'border-border-light dark:border-border-dark',
      'focus:outline-none focus:ring-2 focus:ring-primary focus:border-transparent',
      'transition-colors duration-200',
      'disabled:cursor-not-allowed disabled:opacity-50',
      showClearButton && value && 'pr-10',
      className
    );

    return (
      <div className="relative">
        <div className="absolute left-3 top-1/2 -translate-y-1/2 text-text-muted-light dark:text-text-muted-dark">
          {isLoading ? (
            <div className="h-4 w-4 animate-spin rounded-full border-2 border-primary border-t-transparent" />
          ) : (
            <span className="material-symbols-outlined text-sm">search</span>
          )}
        </div>
        
        <input
          ref={ref}
          type="text"
          className={inputClasses}
          placeholder={placeholder}
          value={value}
          onChange={handleChange}
          {...props}
        />
        
        {showClearButton && value && (
          <button
            type="button"
            onClick={handleClear}
            className="absolute right-3 top-1/2 -translate-y-1/2 text-text-muted-light dark:text-text-muted-dark hover:text-text-light dark:hover:text-text-dark transition-colors"
          >
            <span className="material-symbols-outlined text-sm">close</span>
          </button>
        )}
      </div>
    );
  }
);

SearchInput.displayName = 'SearchInput';

export default SearchInput;
