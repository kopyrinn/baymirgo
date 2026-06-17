'use client';

import React, { useState } from 'react';
import { useCreateOfferWithFiles } from '@/hooks/useOffers';
import { useAuth } from '@/contexts/AuthContext';
import { useToast } from '@/contexts/ToastContext';
import { useLanguage } from '@/contexts/LanguageContext';
import { CreateOfferData } from '@/types';
import { Modal, ModalContent, ModalFooter, FileUpload } from '@/components/ui';

interface CreateOfferModalProps {
  isOpen: boolean;
  onClose: () => void;
  requestId: number;
  onSuccess?: () => void;
}

interface CreateOfferForm {
  price: string;
  description: string;
  estimated_duration: string;
  start_date: string;
  attachments: File[];
}

type CreateOfferErrors = Partial<Record<keyof CreateOfferForm, string>>;

const DESCRIPTION_MIN_LENGTH = 10;
const DESCRIPTION_MAX_LENGTH = 2000;
const DURATION_MAX_HOURS = 8760;

const normalizeDecimalInput = (value: string) => value.trim().replace(/\s/g, '').replace(',', '.');

const parsePositivePrice = (value: string) => {
  const normalized = normalizeDecimalInput(value);
  if (!/^\d+(\.\d+)?$/.test(normalized)) return NaN;
  return Number(normalized);
};

const parsePositiveInteger = (value: string) => {
  const normalized = value.trim();
  if (!/^\d+$/.test(normalized)) return NaN;
  return Number(normalized);
};

const CreateOfferModal: React.FC<CreateOfferModalProps> = ({
  isOpen,
  onClose,
  requestId,
  onSuccess
}) => {
  const { user } = useAuth();
  const { t } = useLanguage();
  const { showSuccess, showError } = useToast();
  const createOfferMutation = useCreateOfferWithFiles();

  const [formData, setFormData] = useState<CreateOfferForm>({
    price: '',
    description: '',
    estimated_duration: '',
    start_date: '',
    attachments: []
  });

  const [errors, setErrors] = useState<CreateOfferErrors>({});

  const handleChange = (e: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement>) => {
    const { name, value } = e.target;
    setFormData(prev => ({
      ...prev,
      [name]: value
    }));
    
    // Clear error when user starts typing
    if (errors[name as keyof CreateOfferForm]) {
      setErrors(prev => ({ ...prev, [name]: undefined }));
    }
  };

  const handleFilesChange = (files: File[]) => {
    setFormData(prev => ({ ...prev, attachments: files }));
  };

  const validateForm = (): boolean => {
    const newErrors: CreateOfferErrors = {};
    const price = parsePositivePrice(formData.price);
    const description = formData.description.trim();
    const estimatedDuration = parsePositiveInteger(formData.estimated_duration);

    if (!Number.isFinite(price) || price <= 0) {
      newErrors.price = t.offerForm.validation.priceRequired;
    }
    if (!description) {
      newErrors.description = t.offerForm.validation.descriptionRequired;
    } else if (
      description.length < DESCRIPTION_MIN_LENGTH ||
      description.length > DESCRIPTION_MAX_LENGTH
    ) {
      newErrors.description = t.offerForm.validation.descriptionLength;
    }
    if (
      !Number.isFinite(estimatedDuration) ||
      estimatedDuration <= 0 ||
      estimatedDuration > DURATION_MAX_HOURS
    ) {
      newErrors.estimated_duration = t.offerForm.validation.durationRange;
    }
    if (!formData.start_date) {
      newErrors.start_date = t.offerForm.validation.startDateRequired;
    }

    setErrors(newErrors);
    return Object.keys(newErrors).length === 0;
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    
    if (!validateForm()) return;

    try {
      const price = parsePositivePrice(formData.price);
      const estimatedDuration = parsePositiveInteger(formData.estimated_duration);
      const offerData: CreateOfferData = {
        request_id: requestId,
        price,
        description: formData.description.trim(),
        estimated_duration: estimatedDuration,
        start_date: formData.start_date,
      };

      const response = await createOfferMutation.mutateAsync({
        data: offerData,
        files: formData.attachments
      });

      showSuccess(
        `${t.offerForm.successMessage}${
          response.data?.files_count
            ? ` ${response.data.files_count} ${t.offerForm.filesUploaded}`
            : ''
        }`,
        t.offerForm.successTitle
      );

      // Reset form
      setFormData({
        price: '',
        description: '',
        estimated_duration: '',
        start_date: '',
        attachments: []
      });
      setErrors({});

      onSuccess?.();
      onClose();
    } catch (error: unknown) {
      console.error('Failed to create offer:', error);
      showError(
        error instanceof Error ? error.message : t.offerForm.errorMessage,
        t.offerForm.errorTitle
      );
    }
  };

  const handleClose = () => {
    setFormData({
      price: '',
      description: '',
      estimated_duration: '',
      start_date: '',
      attachments: []
    });
    setErrors({});
    onClose();
  };

  if (!user || user.role !== 'engineer') {
    return null;
  }

  return (
    <Modal isOpen={isOpen} onClose={handleClose} size="lg">
      <ModalContent>
        <div className="p-6">
          <h2 className="text-2xl font-bold text-gray-900 dark:text-white mb-6">
            {t.offerForm.title}
          </h2>

          <form onSubmit={handleSubmit} className="space-y-6">
            {/* Price */}
            <div>
              <label htmlFor="price" className="block text-sm font-medium text-gray-700 dark:text-gray-300">
                {t.offerForm.price} <span className="text-red-500">*</span>
              </label>
              <div className="relative mt-1">
                <div className="pointer-events-none absolute inset-y-0 left-0 flex items-center pl-3">
                  <span className="text-gray-500 dark:text-gray-400 sm:text-sm">₸</span>
                </div>
                <input
                  type="text"
                  inputMode="decimal"
                  id="price"
                  name="price"
                  value={formData.price}
                  onChange={handleChange}
                  min="1"
                  placeholder="150000"
                  className="block w-full pl-7 pr-3 py-2 bg-gray-100 dark:bg-gray-800 border-0 rounded-md text-gray-900 dark:text-white placeholder-gray-400 dark:placeholder-gray-500 focus:ring-2 focus:ring-primary focus:bg-white dark:focus:bg-gray-700"
                  required
                />
              </div>
              {errors.price && (
                <p className="mt-1 text-sm text-red-500">{errors.price}</p>
              )}
            </div>

            {/* Description */}
            <div>
              <label htmlFor="description" className="block text-sm font-medium text-gray-700 dark:text-gray-300">
                {t.offerForm.workDescription} <span className="text-red-500">*</span>
              </label>
              <textarea
                id="description"
                name="description"
                value={formData.description}
                onChange={handleChange}
                rows={4}
                minLength={DESCRIPTION_MIN_LENGTH}
                maxLength={DESCRIPTION_MAX_LENGTH}
                placeholder={t.offerForm.workDescriptionPlaceholder}
                className="mt-1 block w-full px-3 py-2 bg-gray-100 dark:bg-gray-800 border-0 rounded-md text-gray-900 dark:text-white placeholder-gray-400 dark:placeholder-gray-500 focus:ring-2 focus:ring-primary focus:bg-white dark:focus:bg-gray-700"
                required
              />
              {errors.description && (
                <p className="mt-1 text-sm text-red-500">{errors.description}</p>
              )}
            </div>

            {/* Duration and Start Date */}
            <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
              <div>
                <label htmlFor="estimated_duration" className="block text-sm font-medium text-gray-700 dark:text-gray-300">
                  {t.offerForm.estimatedDuration} <span className="text-red-500">*</span>
                </label>
                <input
                  type="number"
                  id="estimated_duration"
                  name="estimated_duration"
                  value={formData.estimated_duration}
                  onChange={handleChange}
                  min="1"
                  max={DURATION_MAX_HOURS}
                  step="1"
                  placeholder="4"
                  className="mt-1 block w-full px-3 py-2 bg-gray-100 dark:bg-gray-800 border-0 rounded-md text-gray-900 dark:text-white placeholder-gray-400 dark:placeholder-gray-500 focus:ring-2 focus:ring-primary focus:bg-white dark:focus:bg-gray-700"
                  required
                />
                {errors.estimated_duration && (
                  <p className="mt-1 text-sm text-red-500">{errors.estimated_duration}</p>
                )}
              </div>

              <div>
                <label htmlFor="start_date" className="block text-sm font-medium text-gray-700 dark:text-gray-300">
                  {t.offerForm.startDate} <span className="text-red-500">*</span>
                </label>
                <input
                  type="datetime-local"
                  id="start_date"
                  name="start_date"
                  value={formData.start_date}
                  onChange={handleChange}
                  className="mt-1 block w-full px-3 py-2 bg-gray-100 dark:bg-gray-800 border-0 rounded-md text-gray-900 dark:text-white placeholder-gray-400 dark:placeholder-gray-500 focus:ring-2 focus:ring-primary focus:bg-white dark:focus:bg-gray-700"
                  required
                />
                {errors.start_date && (
                  <p className="mt-1 text-sm text-red-500">{errors.start_date}</p>
                )}
              </div>
            </div>

            {/* File Upload */}
            <div>
              <label className="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                {t.offerForm.attachmentsLabel}{' '}
                <span className="text-sm font-normal text-gray-500 dark:text-gray-400">
                  {t.offerForm.attachmentsOptional}
                </span>
              </label>
              <FileUpload
                files={formData.attachments}
                onFilesChange={handleFilesChange}
                maxFiles={5}
                maxSize={10}
                acceptedTypes={['image/*', 'application/pdf', '.doc', '.docx', '.txt']}
              />
            </div>
          </form>
        </div>
      </ModalContent>

      <ModalFooter>
        <button
          type="button"
          onClick={handleClose}
          className="px-4 py-2 text-sm font-medium rounded-md border border-gray-300 dark:border-gray-700 text-gray-700 dark:text-gray-300 bg-white dark:bg-gray-800 hover:bg-gray-50 dark:hover:bg-gray-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary"
        >
          {t.offerForm.cancel}
        </button>
        <button
          type="submit"
          onClick={handleSubmit}
          disabled={createOfferMutation.isPending}
          className="inline-flex justify-center items-center py-2 px-4 border border-transparent shadow-sm text-sm font-medium rounded-md text-white bg-primary hover:bg-primary/90 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary disabled:opacity-50"
        >
          {createOfferMutation.isPending && (
            <svg className="animate-spin -ml-1 mr-3 h-5 w-5 text-white" fill="none" viewBox="0 0 24 24" xmlns="http://www.w3.org/2000/svg">
              <circle className="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" strokeWidth="4"></circle>
              <path className="opacity-75" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z" fill="currentColor"></path>
            </svg>
          )}
          {createOfferMutation.isPending ? t.common.loading : t.offerForm.submitOffer}
        </button>
      </ModalFooter>
    </Modal>
  );
};

export default CreateOfferModal;
