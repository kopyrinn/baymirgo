'use client';

import { useState } from 'react';
import { Button, Input, Select } from '@/components/ui';
import { CreateMachineForm as CreateMachineFormData } from '@/types';

interface CreateMachineFormProps {
  onSubmit: (data: CreateMachineFormData) => void;
  onCancel: () => void;
  isLoading?: boolean;
}

export function CreateMachineForm({ onSubmit, onCancel, isLoading = false }: CreateMachineFormProps) {
  const [formData, setFormData] = useState<CreateMachineFormData>({
    manufacturer: '',
    country: '',
    model: '',
    year: new Date().getFullYear(),
    serial_number: '',
    description: '',
    attachments: [],
  });
  
  const [errors, setErrors] = useState<Record<string, string>>({});

  const handleInputChange = (field: keyof CreateMachineFormData, value: any) => {
    setFormData(prev => ({ ...prev, [field]: value }));
    // Clear error when user starts typing
    if (errors[field]) {
      setErrors(prev => ({ ...prev, [field]: '' }));
    }
  };

  const validateForm = (): boolean => {
    const newErrors: Record<string, string> = {};
    const currentYear = new Date().getFullYear();

    if (!formData.manufacturer.trim()) {
      newErrors.manufacturer = 'Manufacturer is required';
    } else if (formData.manufacturer.length < 2 || formData.manufacturer.length > 100) {
      newErrors.manufacturer = 'Manufacturer must be between 2 and 100 characters';
    }

    if (!formData.country.trim()) {
      newErrors.country = 'Country is required';
    } else if (formData.country.length < 2 || formData.country.length > 100) {
      newErrors.country = 'Country must be between 2 and 100 characters';
    }

    if (!formData.model.trim()) {
      newErrors.model = 'Model is required';
    } else if (formData.model.length < 1 || formData.model.length > 100) {
      newErrors.model = 'Model must be between 1 and 100 characters';
    }

    if (!formData.year) {
      newErrors.year = 'Year is required';
    } else if (formData.year < 1900 || formData.year > currentYear + 1) {
      newErrors.year = `Year must be between 1900 and ${currentYear + 1}`;
    }

    if (!formData.serial_number.trim()) {
      newErrors.serial_number = 'Serial number is required';
    } else if (formData.serial_number.length < 1 || formData.serial_number.length > 100) {
      newErrors.serial_number = 'Serial number must be between 1 and 100 characters';
    }

    if (formData.description && formData.description.length > 1000) {
      newErrors.description = 'Description must not exceed 1000 characters';
    }

    setErrors(newErrors);
    return Object.keys(newErrors).length === 0;
  };

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    
    if (!validateForm()) {
      return;
    }

    onSubmit(formData);
  };

  const currentYear = new Date().getFullYear();
  const yearOptions = Array.from({ length: currentYear - 1899 }, (_, i) => ({
    value: (currentYear - i).toString(),
    label: (currentYear - i).toString(),
  }));

  return (
    <form onSubmit={handleSubmit} className="space-y-6">
      <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
        <Input
          label="Manufacturer"
          placeholder="e.g., ACME Manufacturing"
          value={formData.manufacturer}
          onChange={(e) => handleInputChange('manufacturer', e.target.value)}
          error={errors.manufacturer}
          required
        />

        <Input
          label="Country"
          placeholder="e.g., Germany"
          value={formData.country}
          onChange={(e) => handleInputChange('country', e.target.value)}
          error={errors.country}
          required
        />

        <Input
          label="Model"
          placeholder="e.g., X1-2024"
          value={formData.model}
          onChange={(e) => handleInputChange('model', e.target.value)}
          error={errors.model}
          required
        />

        <Select
          label="Year"
          value={formData.year.toString()}
          onValueChange={(value) => handleInputChange('year', parseInt(value))}
          options={yearOptions}
          error={errors.year}
        />
      </div>

      <Input
        label="Serial Number"
        placeholder="e.g., SN123456789"
        value={formData.serial_number}
        onChange={(e) => handleInputChange('serial_number', e.target.value)}
        error={errors.serial_number}
        required
      />

      <div>
        <label className="block text-sm font-medium text-text-light dark:text-text-dark mb-2">
          Description (Optional)
        </label>
        <textarea
          className="w-full px-3 py-2 border border-border-light dark:border-border-dark rounded-lg 
                   bg-background-light dark:bg-background-dark 
                   text-text-light dark:text-text-dark
                   focus:ring-2 focus:ring-primary focus:border-transparent
                   placeholder-text-muted-light dark:placeholder-text-muted-dark
                   resize-none"
          rows={4}
          placeholder="Detailed description of the machine..."
          value={formData.description || ''}
          onChange={(e) => handleInputChange('description', e.target.value)}
          maxLength={1000}
        />
        {errors.description && (
          <p className="mt-1 text-sm text-error">{errors.description}</p>
        )}
        <p className="mt-1 text-xs text-text-muted-light dark:text-text-muted-dark">
          {formData.description?.length || 0}/1000 characters
        </p>
      </div>

      <div className="flex gap-3 justify-end pt-4 border-t border-border-light dark:border-border-dark">
        <Button
          type="button"
          variant="outline"
          onClick={onCancel}
          disabled={isLoading}
        >
          Cancel
        </Button>
        <Button
          type="submit"
          isLoading={isLoading}
          leftIcon={<span className="material-symbols-outlined text-sm">precision_manufacturing</span>}
        >
          Create Machine
        </Button>
      </div>
    </form>
  );
}
