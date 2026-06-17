'use client';

import { useState } from 'react';
import { useRouter } from 'next/navigation';
import { useAuth } from '@/contexts/AuthContext';
import { useCreateMachineWithFiles } from '@/hooks/useMachines';

import { FileUpload, PageTransition } from '@/components/ui';
import Link from 'next/link';

interface CreateMachineForm {
  manufacturer: string;
  country: string;
  model: string;
  year: number | '';
  serial_number: string;
  description: string;
  attachments: File[];
}

type CreateMachineErrors = Partial<Record<keyof CreateMachineForm, string>>;

const TEXT_MIN_LENGTH = 2;
const TEXT_MAX_LENGTH = 100;
const DESCRIPTION_MAX_LENGTH = 1000;

export default function CreateMachinePage() {
  const router = useRouter();
  const { user } = useAuth();
  const createMachineMutation = useCreateMachineWithFiles();

  const [formData, setFormData] = useState<CreateMachineForm>({
    manufacturer: '',
    country: '',
    model: '',
    year: '',
    serial_number: '',
    description: '',
    attachments: []
  });

  const [errors, setErrors] = useState<CreateMachineErrors>({});

  // Only customers, admins and engineers can create machines
  if (user && user.role !== 'admin' && user.role !== 'engineer' && user.role !== 'customer') {
    return (
      <div className="flex min-h-screen items-center justify-center">
        <div className="text-center">
          <h1 className="text-2xl font-bold text-text-light dark:text-text-dark">Access Denied</h1>
          <p className="mt-2 text-text-muted-light dark:text-text-muted-dark">
            Only customers, administrators and engineers can create machines.
          </p>
        </div>
      </div>
    );
  }

  const handleChange = (e: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement | HTMLSelectElement>) => {
    const { name, value } = e.target;
    setFormData(prev => ({
      ...prev,
      [name]: name === 'year' ? (value === '' ? '' : Number(value)) : value
    }));

    // Clear error when user starts typing
    if (errors[name as keyof CreateMachineForm]) {
      setErrors(prev => {
        const newErrors = { ...prev };
        delete newErrors[name as keyof CreateMachineForm];
        return newErrors;
      });
    }
  };

  const handleFilesChange = (files: File[]) => {
    setFormData(prev => ({ ...prev, attachments: files }));
  };

  const validateForm = (): boolean => {
    const newErrors: CreateMachineErrors = {};
    const currentYear = new Date().getFullYear();
    const manufacturer = formData.manufacturer.trim();
    const country = formData.country.trim();
    const model = formData.model.trim();
    const serialNumber = formData.serial_number.trim();
    const description = formData.description.trim();

    if (!manufacturer) {
      newErrors.manufacturer = 'Manufacturer is required';
    } else if (manufacturer.length < TEXT_MIN_LENGTH || manufacturer.length > TEXT_MAX_LENGTH) {
      newErrors.manufacturer = 'Manufacturer must be between 2 and 100 characters';
    }

    if (!country) {
      newErrors.country = 'Country is required';
    } else if (country.length < TEXT_MIN_LENGTH || country.length > TEXT_MAX_LENGTH) {
      newErrors.country = 'Country must be between 2 and 100 characters';
    }

    if (!model) {
      newErrors.model = 'Model is required';
    } else if (model.length > TEXT_MAX_LENGTH) {
      newErrors.model = 'Model must be at most 100 characters';
    }

    if (!formData.year || formData.year < 1900 || formData.year > currentYear + 1) {
      newErrors.year = `Year must be between 1900 and ${currentYear + 1}`;
    }

    if (!serialNumber) {
      newErrors.serial_number = 'Serial number is required';
    } else if (serialNumber.length > TEXT_MAX_LENGTH) {
      newErrors.serial_number = 'Serial number must be at most 100 characters';
    }

    if (description.length > DESCRIPTION_MAX_LENGTH) {
      newErrors.description = 'Description must not exceed 1000 characters';
    }

    setErrors(newErrors);
    return Object.keys(newErrors).length === 0;
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();

    if (!validateForm()) {
      return;
    }

    try {
      const machineData = {
        manufacturer: formData.manufacturer.trim(),
        country: formData.country.trim(),
        model: formData.model.trim(),
        year: Number(formData.year),
        serial_number: formData.serial_number.trim(),
        description: formData.description.trim() || undefined,
      };

      await createMachineMutation.mutateAsync({
        data: machineData,
        files: formData.attachments
      });

      router.push('/machines');
    } catch (error: unknown) {
      console.error('Failed to create machine:', error);
      alert(error instanceof Error ? error.message : 'Failed to create machine');
    }
  };

  return (
    <PageTransition>
      <div className="min-h-screen bg-gray-50 dark:bg-gray-900 py-8">
        <div className="max-w-4xl mx-auto px-4 sm:px-6 lg:px-8">
          {/* Header */}
          <div className="mb-8">
            <div className="flex items-center gap-4 mb-4">
              <Link
                href="/machines"
                className="inline-flex items-center text-primary hover:text-primary/80 transition-colors"
              >
                <span className="material-symbols-outlined mr-1">arrow_back</span>
                Back to Machines
              </Link>
            </div>
            <h1 className="text-3xl font-bold text-gray-900 dark:text-white">
              Add New Machine
            </h1>
            <p className="mt-2 text-gray-600 dark:text-gray-400">
              {user?.role === 'customer'
                ? "Register your machine to create repair requests and get professional service."
                : "Register a new machine in the system with photos and technical documentation."
              }
            </p>
          </div>

          {/* Form */}
          <div className="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700">
            <form onSubmit={handleSubmit} className="p-6 space-y-6">
              {/* Basic Information */}
              <div>
                <h2 className="text-lg font-semibold text-gray-900 dark:text-white mb-4">
                  Basic Information
                </h2>
                <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
                  {/* Manufacturer */}
                  <div>
                    <label htmlFor="manufacturer" className="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                      Manufacturer <span className="text-red-500">*</span>
                    </label>
                    <input
                      type="text"
                      id="manufacturer"
                      name="manufacturer"
                      value={formData.manufacturer}
                      onChange={handleChange}
                      minLength={TEXT_MIN_LENGTH}
                      maxLength={TEXT_MAX_LENGTH}
                      placeholder="e.g., Siemens, ABB, Schneider Electric"
                      className="w-full px-3 py-2 bg-gray-100 dark:bg-gray-800 border-0 rounded-md text-gray-900 dark:text-white placeholder-gray-400 dark:placeholder-gray-500 focus:ring-2 focus:ring-primary focus:bg-white dark:focus:bg-gray-700"
                      required
                    />
                    {errors.manufacturer && (
                      <p className="mt-1 text-sm text-red-500">{errors.manufacturer}</p>
                    )}
                  </div>

                  {/* Country */}
                  <div>
                    <label htmlFor="country" className="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                      Country <span className="text-red-500">*</span>
                    </label>
                    <input
                      type="text"
                      id="country"
                      name="country"
                      value={formData.country}
                      onChange={handleChange}
                      minLength={TEXT_MIN_LENGTH}
                      maxLength={TEXT_MAX_LENGTH}
                      placeholder="e.g., Germany, USA, Japan"
                      className="w-full px-3 py-2 bg-gray-100 dark:bg-gray-800 border-0 rounded-md text-gray-900 dark:text-white placeholder-gray-400 dark:placeholder-gray-500 focus:ring-2 focus:ring-primary focus:bg-white dark:focus:bg-gray-700"
                      required
                    />
                    {errors.country && (
                      <p className="mt-1 text-sm text-red-500">{errors.country}</p>
                    )}
                  </div>

                  {/* Model */}
                  <div>
                    <label htmlFor="model" className="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                      Model <span className="text-red-500">*</span>
                    </label>
                    <input
                      type="text"
                      id="model"
                      name="model"
                      value={formData.model}
                      onChange={handleChange}
                      maxLength={TEXT_MAX_LENGTH}
                      placeholder="e.g., SINUMERIK 840D, PowerFlex 755"
                      className="w-full px-3 py-2 bg-gray-100 dark:bg-gray-800 border-0 rounded-md text-gray-900 dark:text-white placeholder-gray-400 dark:placeholder-gray-500 focus:ring-2 focus:ring-primary focus:bg-white dark:focus:bg-gray-700"
                      required
                    />
                    {errors.model && (
                      <p className="mt-1 text-sm text-red-500">{errors.model}</p>
                    )}
                  </div>

                  {/* Year */}
                  <div>
                    <label htmlFor="year" className="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                      Year <span className="text-red-500">*</span>
                    </label>
                    <input
                      type="number"
                      id="year"
                      name="year"
                      value={formData.year}
                      onChange={handleChange}
                      min="1900"
                      max={new Date().getFullYear() + 1}
                      placeholder="2020"
                      className="w-full px-3 py-2 bg-gray-100 dark:bg-gray-800 border-0 rounded-md text-gray-900 dark:text-white placeholder-gray-400 dark:placeholder-gray-500 focus:ring-2 focus:ring-primary focus:bg-white dark:focus:bg-gray-700"
                      required
                    />
                    {errors.year && (
                      <p className="mt-1 text-sm text-red-500">{errors.year}</p>
                    )}
                  </div>
                </div>
              </div>

              {/* Technical Details */}
              <div>
                <h2 className="text-lg font-semibold text-gray-900 dark:text-white mb-4">
                  Technical Details
                </h2>
                <div className="space-y-6">
                  {/* Serial Number */}
                  <div>
                    <label htmlFor="serial_number" className="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                      Serial Number <span className="text-red-500">*</span>
                    </label>
                    <input
                      type="text"
                      id="serial_number"
                      name="serial_number"
                      value={formData.serial_number}
                      onChange={handleChange}
                      maxLength={TEXT_MAX_LENGTH}
                      placeholder="SN123456789"
                      className="w-full px-3 py-2 bg-gray-100 dark:bg-gray-800 border-0 rounded-md text-gray-900 dark:text-white placeholder-gray-400 dark:placeholder-gray-500 focus:ring-2 focus:ring-primary focus:bg-white dark:focus:bg-gray-700"
                      required
                    />
                    {errors.serial_number && (
                      <p className="mt-1 text-sm text-red-500">{errors.serial_number}</p>
                    )}
                  </div>

                  {/* Description */}
                  <div>
                    <label htmlFor="description" className="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                      Description <span className="text-sm font-normal text-gray-500 dark:text-gray-400">(optional)</span>
                    </label>
                    <textarea
                      id="description"
                      name="description"
                      value={formData.description}
                      onChange={handleChange}
                      rows={4}
                      maxLength={DESCRIPTION_MAX_LENGTH}
                      placeholder="Detailed description of the machine, its capabilities, and specifications..."
                      className="w-full px-3 py-2 bg-gray-100 dark:bg-gray-800 border-0 rounded-md text-gray-900 dark:text-white placeholder-gray-400 dark:placeholder-gray-500 focus:ring-2 focus:ring-primary focus:bg-white dark:focus:bg-gray-700"
                    />
                    {errors.description && (
                      <p className="mt-1 text-sm text-red-500">{errors.description}</p>
                    )}
                  </div>
                </div>
              </div>

              {/* File Attachments */}
              <div>
                <h2 className="text-lg font-semibold text-gray-900 dark:text-white mb-4">
                  Attachments
                </h2>
                <div>
                  <label className="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                    Photos & Documents <span className="text-sm font-normal text-gray-500 dark:text-gray-400">(optional)</span>
                  </label>
                  <FileUpload
                    files={formData.attachments}
                    onFilesChange={handleFilesChange}
                    maxFiles={10}
                    maxSize={10}
                    acceptedTypes={['image/*', 'application/pdf', '.doc', '.docx', '.txt']}
                  />
                  <p className="mt-2 text-sm text-gray-500 dark:text-gray-400">
                    Upload machine photos, technical specifications, manuals, or other relevant documents
                  </p>
                </div>
              </div>

              {/* Submit Buttons */}
              <div className="flex gap-4 pt-6 border-t border-gray-200 dark:border-gray-700">
                <button
                  type="button"
                  onClick={() => router.back()}
                  className="px-6 py-2 border border-gray-300 dark:border-gray-600 text-gray-700 dark:text-gray-300 rounded-lg hover:bg-gray-50 dark:hover:bg-gray-700 transition-colors"
                >
                  Cancel
                </button>
                <button
                  type="submit"
                  disabled={createMachineMutation.isPending}
                  className="flex-1 bg-primary text-white px-6 py-2 rounded-lg hover:bg-primary/90 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
                >
                  {createMachineMutation.isPending ? (
                    <div className="flex items-center justify-center gap-2">
                      <div className="animate-spin rounded-full h-4 w-4 border-b-2 border-white"></div>
                      Creating Machine...
                    </div>
                  ) : (
                    'Create Machine'
                  )}
                </button>
              </div>
            </form>
          </div>
        </div>
      </div>
    </PageTransition>
  );
}
