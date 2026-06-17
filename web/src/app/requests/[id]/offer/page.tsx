'use client';

import { useState } from 'react';
import { useRouter, useParams } from 'next/navigation';
import { useAuth } from '@/contexts/AuthContext';
import { useLanguage } from '@/contexts/LanguageContext';
import { useToast } from '@/contexts/ToastContext';
import { useRequest } from '@/hooks/useRequests';
import { useCreateOfferWithFiles } from '@/hooks/useOffers';
import Button from '@/components/ui/Button';
import { PageTransition, FileUpload } from '@/components/ui';
import Link from 'next/link';

interface CreateOfferForm {
  price: string;
  description: string;
  estimated_duration: string;
  start_date: string;
  attachments: File[];
}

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

export default function CreateOfferPage() {
  const router = useRouter();
  const params = useParams();
  const requestId = params.id as string;
  const { user } = useAuth();
  const { t } = useLanguage();
  const { showSuccess, showError } = useToast();

  const { data: request, isLoading: requestLoading, error: requestError } = useRequest(requestId);
  const createOfferMutation = useCreateOfferWithFiles();

  const [formData, setFormData] = useState<CreateOfferForm>({
    price: '',
    description: '',
    estimated_duration: '',
    start_date: '',
    attachments: [],
  });

  const [errors, setErrors] = useState<Partial<Record<keyof CreateOfferForm, string>>>({});

  if (user && user.role !== 'engineer') {
    return (
      <div className="flex min-h-screen items-center justify-center bg-background-dark">
        <div className="text-center">
          <h1 className="text-2xl font-bold text-text-dark">{t.status.accessDenied}</h1>
          <p className="mt-2 text-text-muted-dark">{t.offerForm.accessDeniedDesc}</p>
        </div>
      </div>
    );
  }

  const handleChange = (e: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement>) => {
    const { name, value } = e.target;
    setFormData(prev => ({
      ...prev,
      [name]: value,
    }));
    if (errors[name as keyof CreateOfferForm]) {
      setErrors(prev => {
        const next = { ...prev };
        delete next[name as keyof CreateOfferForm];
        return next;
      });
    }
  };

  const handleFilesChange = (files: File[]) => {
    setFormData(prev => ({ ...prev, attachments: files }));
  };

  const validateForm = (): boolean => {
    const newErrors: Partial<Record<keyof CreateOfferForm, string>> = {};
    const price = parsePositivePrice(formData.price);
    const description = formData.description.trim();
    const estimatedDuration = parsePositiveInteger(formData.estimated_duration);

    if (!Number.isFinite(price) || price <= 0) newErrors.price = t.offerForm.validation.priceRequired;
    if (!description) {
      newErrors.description = t.offerForm.validation.descriptionRequired;
    } else if (description.length < DESCRIPTION_MIN_LENGTH || description.length > DESCRIPTION_MAX_LENGTH) {
      newErrors.description = `Описание должно быть от ${DESCRIPTION_MIN_LENGTH} до ${DESCRIPTION_MAX_LENGTH} символов`;
    }
    if (
      !Number.isFinite(estimatedDuration) ||
      estimatedDuration <= 0 ||
      estimatedDuration > DURATION_MAX_HOURS
    )
      newErrors.estimated_duration = t.offerForm.validation.durationRequired;
    if (!formData.start_date) newErrors.start_date = t.offerForm.validation.startDateRequired;
    setErrors(newErrors);
    return Object.keys(newErrors).length === 0;
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!validateForm()) return;
    try {
      // Send datetime-local value directly ("YYYY-MM-DDTHH:MM") — backend parseFlexibleDate supports this
      // .toISOString() adds milliseconds (.000Z) which Go cannot parse with its format list
      const price = parsePositivePrice(formData.price);
      const estimatedDuration = parsePositiveInteger(formData.estimated_duration);
      const startDate = formData.start_date;
      const offerData = {
        request_id: Number(requestId),
        price,
        description: formData.description.trim(),
        estimated_duration: estimatedDuration,
        start_date: startDate,
      };
      const response = await createOfferMutation.mutateAsync({ data: offerData, files: formData.attachments });
      showSuccess(
        `${t.offerForm.successMessage}${response.data?.files_count ? ` ${response.data.files_count} ${t.offerForm.filesUploaded}` : ''}`,
        t.offerForm.successTitle,
      );
      router.push(`/requests/${requestId}`);
    } catch (error: unknown) {
      showError(error instanceof Error ? error.message : t.offerForm.errorMessage, t.offerForm.errorTitle);
    }
  };

  if (requestLoading) {
    return (
      <div className="flex min-h-screen items-center justify-center bg-background-dark">
        <div className="text-center">
          <div className="h-8 w-8 animate-spin rounded-full border-4 border-primary border-t-transparent mx-auto" />
          <p className="mt-2 text-text-muted-dark">{t.offerForm.loading}</p>
        </div>
      </div>
    );
  }

  if (requestError || !request) {
    return (
      <div className="flex min-h-screen items-center justify-center bg-background-dark">
        <div className="text-center">
          <h1 className="text-2xl font-bold text-text-dark">{t.offerForm.requestNotFound}</h1>
          <p className="mt-2 text-text-muted-dark">{t.offerForm.requestNotFoundDesc}</p>
          <Link href="/requests/browse">
            <Button className="mt-4">{t.offerForm.backToRequests}</Button>
          </Link>
        </div>
      </div>
    );
  }

  if (request.status && request.status !== 'pending') {
    return (
      <div className="flex min-h-screen items-center justify-center bg-background-dark">
        <div className="text-center">
          <h1 className="text-2xl font-bold text-text-dark">{t.offerForm.requestNotAvailable}</h1>
          <p className="mt-2 text-text-muted-dark">{t.offerForm.requestNotAvailableDesc}</p>
          <Link href="/requests/browse">
            <Button className="mt-4">{t.offerForm.backToRequests}</Button>
          </Link>
        </div>
      </div>
    );
  }

  const inputCls =
    'w-full px-3 py-2 bg-white/5 border border-white/10 rounded-lg text-text-dark text-sm placeholder-white/30 focus:border-primary focus:outline-none transition-colors';

  return (
    <PageTransition>
      <div className="min-h-screen bg-background-dark">
        <div className="container mx-auto px-4 py-8">
          <div className="max-w-4xl mx-auto">
            {/* Header */}
            <div className="mb-8">
              <div className="flex items-center gap-4 mb-4">
                <Link href="/dashboard" className="text-text-muted-dark hover:text-primary text-sm transition-colors">
                  {t.offerForm.backToDashboard}
                </Link>
                <span className="text-white/20">·</span>
                <Link href={`/requests/${requestId}`} className="text-text-muted-dark hover:text-primary text-sm transition-colors">
                  {t.offerForm.backToRequest}
                </Link>
              </div>
              <h1 className="text-3xl font-bold text-text-dark">{t.offerForm.title}</h1>
              <p className="mt-2 text-text-muted-dark">{t.offerForm.subtitle}</p>
            </div>

            <div className="grid grid-cols-1 lg:grid-cols-2 gap-8">
              {/* Request Details */}
              <div className="bg-surface-dark border border-white/10 rounded-xl p-6">
                <h2 className="text-xl font-semibold text-text-dark mb-4">{t.offerForm.requestDetails}</h2>
                <div className="space-y-4">
                  <div>
                    <h3 className="font-medium text-text-dark">{request.title}</h3>
                    <p className="text-text-muted-dark mt-1 text-sm">{request.description}</p>
                  </div>
                  <div className="grid grid-cols-2 gap-4 text-sm pt-2 border-t border-white/10">
                    <div>
                      <p className="text-xs text-text-muted-dark uppercase tracking-wider mb-1">{t.offerForm.machine}</p>
                      <p className="text-text-dark">{request.machine?.name ?? '—'}</p>
                    </div>
                    <div>
                      <p className="text-xs text-text-muted-dark uppercase tracking-wider mb-1">{t.requests.location}</p>
                      <p className="text-text-dark">{request.location ?? '—'}</p>
                    </div>
                    <div>
                      <p className="text-xs text-text-muted-dark uppercase tracking-wider mb-1">{t.requests.budget}</p>
                      <p className="text-text-dark">₸{request.budget?.toLocaleString()}</p>
                    </div>
                    <div>
                      <p className="text-xs text-text-muted-dark uppercase tracking-wider mb-1">{t.requests.deadline}</p>
                      <p className="text-text-dark">{request.deadline ? new Date(request.deadline).toLocaleDateString('ru-RU') : '—'}</p>
                    </div>
                    <div>
                      <p className="text-xs text-text-muted-dark uppercase tracking-wider mb-1">{t.offerForm.priority}</p>
                      <p className="text-text-dark">{t.requests.priorities[request.priority as keyof typeof t.requests.priorities] ?? request.priority ?? '—'}</p>
                    </div>
                    <div>
                      <p className="text-xs text-text-muted-dark uppercase tracking-wider mb-1">{t.offerForm.customer}</p>
                      <p className="text-text-dark">{request.customer?.firstName} {request.customer?.lastName}</p>
                    </div>
                  </div>
                </div>
              </div>

              {/* Offer Form */}
              <div className="bg-surface-dark border border-white/10 rounded-xl p-6">
                <h2 className="text-xl font-semibold text-text-dark mb-4">{t.offerForm.yourOffer}</h2>
                <form onSubmit={handleSubmit} className="space-y-5">
                  {/* Price */}
                  <div>
                    <label htmlFor="price" className="block text-sm font-medium text-text-dark mb-1">
                      {t.offerForm.price} *
                    </label>
                    <input
                      type="text"
                      inputMode="decimal"
                      id="price"
                      name="price"
                      value={formData.price}
                      onChange={handleChange}
                      min="1"
                      step="0.01"
                      placeholder="45000"
                      className={inputCls}
                      required
                    />
                    {errors.price && <p className="mt-1 text-xs text-red-400">{errors.price}</p>}
                  </div>

                  {/* Description */}
                  <div>
                    <label htmlFor="description" className="block text-sm font-medium text-text-dark mb-1">
                      {t.offerForm.workDescription} *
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
                      className={inputCls}
                      required
                    />
                    {errors.description && <p className="mt-1 text-xs text-red-400">{errors.description}</p>}
                  </div>

                  {/* Estimated Duration */}
                  <div>
                    <label htmlFor="estimated_duration" className="block text-sm font-medium text-text-dark mb-1">
                      {t.offerForm.estimatedDuration} *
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
                      placeholder="8"
                      className={inputCls}
                      required
                    />
                    {errors.estimated_duration && <p className="mt-1 text-xs text-red-400">{errors.estimated_duration}</p>}
                  </div>

                  {/* Start Date */}
                  <div>
                    <label htmlFor="start_date" className="block text-sm font-medium text-text-dark mb-1">
                      {t.offerForm.startDate} *
                    </label>
                    <input
                      type="datetime-local"
                      id="start_date"
                      name="start_date"
                      value={formData.start_date}
                      onChange={handleChange}
                      className={inputCls}
                      required
                    />
                    {errors.start_date && <p className="mt-1 text-xs text-red-400">{errors.start_date}</p>}
                  </div>

                  {/* Attachments */}
                  <div>
                    <label className="block text-sm font-medium text-text-dark mb-1">
                      {t.offerForm.attachmentsLabel}{' '}
                      <span className="font-normal text-text-muted-dark">{t.offerForm.attachmentsOptional}</span>
                    </label>
                    <FileUpload
                      files={formData.attachments}
                      onFilesChange={handleFilesChange}
                      maxFiles={5}
                      maxSize={10}
                      acceptedTypes={['image/*', 'application/pdf', '.doc', '.docx', '.txt']}
                    />
                    <p className="mt-2 text-xs text-text-muted-dark">{t.offerForm.attachmentsHint}</p>
                  </div>

                  {/* Buttons */}
                  <div className="flex gap-3 pt-2">
                    <Button type="button" variant="outline" onClick={() => router.back()} className="flex-1">
                      {t.offerForm.cancel}
                    </Button>
                    <Button type="submit" isLoading={createOfferMutation.isPending} className="flex-1">
                      {t.offerForm.submitOffer}
                    </Button>
                  </div>
                </form>
              </div>
            </div>
          </div>
        </div>
      </div>
    </PageTransition>
  );
}
