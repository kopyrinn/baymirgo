'use client';

import { useEffect, useState } from 'react';
import { useAuth } from '@/contexts/AuthContext';
import { useOffers, useAcceptOffer, useRejectOffer } from '@/hooks/useOffers';
import { Offer, OfferStatus, User } from '@/types';
import Button from '@/components/ui/Button';
import { PageTransition } from '@/components/ui';
import Link from 'next/link';
import { getOfferEngineerId, getOfferRequestId } from '@/lib/offer-utils';
import EngineerPublicSummary from '@/components/offers/EngineerPublicSummary';
import { fetchEngineerProfilesMap } from '@/lib/engineer-profiles';

function formatOfferDate(value?: string): string {
  return value ? new Date(value).toLocaleDateString() : '-';
}

export default function ReceivedOffersPage() {
  const { user } = useAuth();
  const { data: offers, isLoading, error } = useOffers(1, 20, { customerId: user?.id });
  const acceptOfferMutation = useAcceptOffer();
  const rejectOfferMutation = useRejectOffer();

  const [selectedOffer, setSelectedOffer] = useState<string | null>(null);
  const [actionType, setActionType] = useState<'accept' | 'reject' | null>(null);
  const offerItems = offers?.data ?? [];
  const [engineerProfiles, setEngineerProfiles] = useState<Record<string, User>>({});
  const [areEngineerProfilesLoading, setAreEngineerProfilesLoading] = useState(false);

  useEffect(() => {
    let isCancelled = false;
    const engineerIds = offerItems.map(offer =>
      getOfferEngineerId(offer as Offer & { engineer_id?: number | string })
    );

    if (!engineerIds.some(Boolean)) {
      setEngineerProfiles({});
      setAreEngineerProfilesLoading(false);
      return () => {
        isCancelled = true;
      };
    }

    const loadEngineerProfiles = async () => {
      setAreEngineerProfilesLoading(true);
      const nextProfiles = await fetchEngineerProfilesMap(engineerIds);

      if (isCancelled) {
        return;
      }

      setEngineerProfiles(nextProfiles);
      setAreEngineerProfilesLoading(false);
    };

    loadEngineerProfiles();

    return () => {
      isCancelled = true;
    };
  }, [offerItems]);

  // Only customers and admins can view received offers
  if (user && user.role !== 'customer' && user.role !== 'admin') {
    return (
      <div className="flex min-h-screen items-center justify-center">
        <div className="text-center">
          <h1 className="text-text-light dark:text-text-dark text-2xl font-bold">Access Denied</h1>
          <p className="text-text-muted-light dark:text-text-muted-dark mt-2">
            Only customers can view received offers.
          </p>
        </div>
      </div>
    );
  }

  const getOfferStatusColor = (status: OfferStatus) => {
    switch (status) {
      case 'pending':
        return 'text-blue-600 bg-blue-100 dark:bg-blue-900/20';
      case 'accepted':
        return 'text-green-600 bg-green-100 dark:bg-green-900/20';
      case 'rejected':
        return 'text-red-600 bg-red-100 dark:bg-red-900/20';
      case 'withdrawn':
        return 'text-gray-600 bg-gray-100 dark:bg-gray-900/20';
      default:
        return 'text-gray-600 bg-gray-100 dark:bg-gray-900/20';
    }
  };

  const handleAcceptOffer = async (offerId: string) => {
    try {
      setSelectedOffer(offerId);
      setActionType('accept');
      await acceptOfferMutation.mutateAsync(offerId);
      setSelectedOffer(null);
      setActionType(null);
    } catch (error) {
      console.error('Failed to accept offer:', error);
      setSelectedOffer(null);
      setActionType(null);
    }
  };

  const handleRejectOffer = async (offerId: string) => {
    try {
      setSelectedOffer(offerId);
      setActionType('reject');
      await rejectOfferMutation.mutateAsync({ id: offerId });
      setSelectedOffer(null);
      setActionType(null);
    } catch (error) {
      console.error('Failed to reject offer:', error);
      setSelectedOffer(null);
      setActionType(null);
    }
  };

  if (isLoading) {
    return (
      <div className="flex min-h-screen items-center justify-center">
        <div className="text-center">
          <div className="border-primary h-8 w-8 animate-spin rounded-full border-4 border-t-transparent"></div>
          <p className="text-text-muted-light dark:text-text-muted-dark mt-2">Loading offers...</p>
        </div>
      </div>
    );
  }

  if (error) {
    return (
      <div className="flex min-h-screen items-center justify-center">
        <div className="text-center">
          <h1 className="text-text-light dark:text-text-dark text-2xl font-bold">Error</h1>
          <p className="text-text-muted-light dark:text-text-muted-dark mt-2">
            Failed to load offers. Please try again.
          </p>
        </div>
      </div>
    );
  }

  return (
    <PageTransition>
      <div className="container mx-auto px-4 py-8">
        <div className="mb-8">
          <div className="flex items-center justify-between">
            <div>
              <h1 className="text-text-light dark:text-text-dark text-3xl font-bold">
                Received Offers
              </h1>
              <p className="text-text-muted-light dark:text-text-muted-dark mt-2">
                Review and manage offers from engineers for your repair requests
              </p>
            </div>
            <Link href="/requests/create">
              <Button>Create Request</Button>
            </Link>
          </div>
        </div>

        {/* Offers Stats */}
        <div className="mb-8 grid grid-cols-1 gap-6 md:grid-cols-4">
          <div className="rounded-lg bg-white p-6 shadow-sm dark:bg-gray-800">
            <div className="flex items-center">
              <div className="rounded-lg bg-blue-100 p-2 dark:bg-blue-900/20">
                <span className="material-symbols-outlined text-blue-600">pending</span>
              </div>
              <div className="ml-4">
                <p className="text-text-muted-light dark:text-text-muted-dark text-sm font-medium">
                  Pending
                </p>
                <p className="text-text-light dark:text-text-dark text-2xl font-bold">
                  {offers?.data?.filter(offer => offer.status === 'pending').length || 0}
                </p>
              </div>
            </div>
          </div>

          <div className="rounded-lg bg-white p-6 shadow-sm dark:bg-gray-800">
            <div className="flex items-center">
              <div className="rounded-lg bg-green-100 p-2 dark:bg-green-900/20">
                <span className="material-symbols-outlined text-green-600">check_circle</span>
              </div>
              <div className="ml-4">
                <p className="text-text-muted-light dark:text-text-muted-dark text-sm font-medium">
                  Accepted
                </p>
                <p className="text-text-light dark:text-text-dark text-2xl font-bold">
                  {offers?.data?.filter(offer => offer.status === 'accepted').length || 0}
                </p>
              </div>
            </div>
          </div>

          <div className="rounded-lg bg-white p-6 shadow-sm dark:bg-gray-800">
            <div className="flex items-center">
              <div className="rounded-lg bg-red-100 p-2 dark:bg-red-900/20">
                <span className="material-symbols-outlined text-red-600">cancel</span>
              </div>
              <div className="ml-4">
                <p className="text-text-muted-light dark:text-text-muted-dark text-sm font-medium">
                  Rejected
                </p>
                <p className="text-text-light dark:text-text-dark text-2xl font-bold">
                  {offers?.data?.filter(offer => offer.status === 'rejected').length || 0}
                </p>
              </div>
            </div>
          </div>

          <div className="rounded-lg bg-white p-6 shadow-sm dark:bg-gray-800">
            <div className="flex items-center">
              <div className="rounded-lg bg-orange-100 p-2 dark:bg-orange-900/20">
                <span className="material-symbols-outlined text-orange-600">attach_money</span>
              </div>
              <div className="ml-4">
                <p className="text-text-muted-light dark:text-text-muted-dark text-sm font-medium">
                  Avg Price
                </p>
                <p className="text-text-light dark:text-text-dark text-2xl font-bold">
                  ₸
                  {offers?.data?.length
                    ? Math.round(
                        offers.data.reduce((sum, offer) => sum + (offer.price || 0), 0) /
                          offers.data.length
                      ).toLocaleString()
                    : '0'}
                </p>
              </div>
            </div>
          </div>
        </div>

        {/* Offers List */}
        <div className="space-y-4">
          {offers?.data?.length === 0 ? (
            <div className="py-12 text-center">
              <div className="mb-4 text-6xl">📬</div>
              <h3 className="text-text-light dark:text-text-dark mb-2 text-xl font-semibold">
                No offers received yet
              </h3>
              <p className="text-text-muted-light dark:text-text-muted-dark mb-6">
                Create repair requests to start receiving offers from engineers.
              </p>
              <Link href="/requests/create">
                <Button>Create Your First Request</Button>
              </Link>
            </div>
          ) : (
            offerItems.map((offer: Offer) => {
              const engineerId = getOfferEngineerId(
                offer as Offer & { engineer_id?: number | string }
              );
              const engineerProfile =
                (engineerId ? engineerProfiles[engineerId] : undefined) ?? offer.engineer;

              return (
                <div
                  key={offer.id}
                  className="rounded-lg bg-white p-6 shadow-sm transition-shadow hover:shadow-md dark:bg-gray-800"
                >
                  <div className="mb-4 flex items-start justify-between">
                    <div className="flex-1">
                      <div className="mb-2 flex items-center gap-3">
                        <h3 className="text-text-light dark:text-text-dark text-xl font-semibold">
                          {offer.request?.title}
                        </h3>
                        <span
                          className={`rounded-full px-2 py-1 text-xs font-medium ${getOfferStatusColor(offer.status)}`}
                        >
                          {offer.status.toUpperCase()}
                        </span>
                      </div>
                      <p className="text-text-muted-light dark:text-text-muted-dark mb-3">
                        {offer.description}
                      </p>
                      <EngineerPublicSummary
                        engineer={engineerProfile}
                        isLoading={areEngineerProfilesLoading && !!engineerId && !engineerProfile}
                        className="mb-4"
                      />
                      <div className="grid grid-cols-2 gap-4 text-sm md:grid-cols-4">
                        <div>
                          <span className="text-text-light dark:text-text-dark font-medium">
                            Price:
                          </span>
                          <p className="text-text-muted-light dark:text-text-muted-dark">
                            ₸{offer.price?.toLocaleString()}
                          </p>
                        </div>
                        <div>
                          <span className="text-text-light dark:text-text-dark font-medium">
                            Duration:
                          </span>
                          <p className="text-text-muted-light dark:text-text-muted-dark">
                            {offer.estimatedDuration}h
                          </p>
                        </div>
                        <div>
                          <span className="text-text-light dark:text-text-dark font-medium">
                            Start Date:
                          </span>
                          <p className="text-text-muted-light dark:text-text-muted-dark">
                            {formatOfferDate(offer.startDate ?? offer.start_date)}
                          </p>
                        </div>
                        <div>
                          <span className="text-text-light dark:text-text-dark font-medium">
                            Submitted:
                          </span>
                          <p className="text-text-muted-light dark:text-text-muted-dark">
                            {new Date(offer.createdAt ?? offer.created_at).toLocaleDateString()}
                          </p>
                        </div>
                      </div>
                    </div>
                    <div className="ml-6 flex flex-col gap-2">
                      <Link href={`/requests/${getOfferRequestId(offer)}`}>
                        <Button variant="outline" size="sm">
                          View Request
                        </Button>
                      </Link>
                      {offer.status === 'pending' && (
                        <>
                          <Button
                            variant="outline"
                            size="sm"
                            onClick={() => handleRejectOffer(String(offer.id))}
                            isLoading={
                              rejectOfferMutation.isPending &&
                              selectedOffer === String(offer.id) &&
                              actionType === 'reject'
                            }
                            className="border-red-600 text-red-600 hover:bg-red-50"
                          >
                            Reject
                          </Button>
                          <Button
                            size="sm"
                            onClick={() => handleAcceptOffer(String(offer.id))}
                            isLoading={
                              acceptOfferMutation.isPending &&
                              selectedOffer === String(offer.id) &&
                              actionType === 'accept'
                            }
                          >
                            Accept
                          </Button>
                        </>
                      )}
                      {offer.status === 'accepted' && (
                        <Link href={`/requests/${getOfferRequestId(offer)}/work`}>
                          <Button size="sm">Track Progress</Button>
                        </Link>
                      )}
                    </div>
                  </div>

                  {/* Request Details */}
                  <div className="mt-4 border-t border-gray-200 pt-4 dark:border-gray-700">
                    <div className="grid grid-cols-2 gap-4 text-sm md:grid-cols-4">
                      <div>
                        <span className="text-text-light dark:text-text-dark font-medium">
                          Machine:
                        </span>
                        <p className="text-text-muted-light dark:text-text-muted-dark">
                          {offer.request?.machine?.name}
                        </p>
                      </div>
                      <div>
                        <span className="text-text-light dark:text-text-dark font-medium">
                          Location:
                        </span>
                        <p className="text-text-muted-light dark:text-text-muted-dark">
                          {offer.request?.location}
                        </p>
                      </div>
                      <div>
                        <span className="text-text-light dark:text-text-dark font-medium">
                          Your Budget:
                        </span>
                        <p className="text-text-muted-light dark:text-text-muted-dark">
                          ₸{offer.request?.budget?.toLocaleString()}
                        </p>
                      </div>
                      <div>
                        <span className="text-text-light dark:text-text-dark font-medium">
                          Deadline:
                        </span>
                        <p className="text-text-muted-light dark:text-text-muted-dark">
                          {offer.request?.deadline
                            ? new Date(offer.request.deadline).toLocaleDateString()
                            : 'Not specified'}
                        </p>
                      </div>
                    </div>
                  </div>
                </div>
              );
            })
          )}
        </div>

        {/* Pagination */}
        {offers?.pagination && offers.pagination.totalPages > 1 && (
          <div className="mt-8 flex justify-center">
            <div className="flex gap-2">
              {Array.from({ length: offers.pagination.totalPages }, (_, i) => i + 1).map(page => (
                <Button
                  key={page}
                  variant={page === offers.pagination.page ? 'primary' : 'outline'}
                  size="sm"
                  onClick={() => {
                    // TODO: Implement pagination
                  }}
                >
                  {page}
                </Button>
              ))}
            </div>
          </div>
        )}
      </div>
    </PageTransition>
  );
}
