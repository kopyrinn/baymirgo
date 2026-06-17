'use client';

import { useState, useEffect } from 'react';
import { useParams } from 'next/navigation';
import { RequestService } from '@/services/requests';
import { OfferService } from '@/services/offers';
import Button from '@/components/ui/Button';
import Link from 'next/link';

export default function SimpleRequestDetailPage() {
  const params = useParams();
  const requestId = params.id as string;
  
  const [request, setRequest] = useState<any>(null);
  const [offers, setOffers] = useState<any>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    const loadData = async () => {
      try {
        setLoading(true);
        console.log('Loading request and offers...');
        
        // Load request
        const requestResponse = await RequestService.getRequest(requestId);
        console.log('Request loaded:', requestResponse);
        setRequest(requestResponse.data);
        
        // Load offers
        const offersResponse = await OfferService.getOffersByRequest(requestId);
        console.log('Offers loaded:', offersResponse);
        setOffers(offersResponse.data);
        
        setLoading(false);
        console.log('All data loaded successfully');
      } catch (err: any) {
        console.error('Error loading data:', err);
        setError(err.message);
        setLoading(false);
      }
    };

    if (requestId) {
      loadData();
    }
  }, [requestId]);

  if (loading) {
    return (
      <div className="flex min-h-screen items-center justify-center">
        <div className="text-center">
          <div className="h-8 w-8 animate-spin rounded-full border-4 border-primary border-t-transparent"></div>
          <p className="mt-2 text-text-muted-light dark:text-text-muted-dark">Loading...</p>
        </div>
      </div>
    );
  }

  if (error) {
    return (
      <div className="flex min-h-screen items-center justify-center">
        <div className="text-center">
          <h1 className="text-2xl font-bold text-text-light dark:text-text-dark">Error</h1>
          <p className="mt-2 text-text-muted-light dark:text-text-muted-dark">{error}</p>
        </div>
      </div>
    );
  }

  if (!request) {
    return (
      <div className="flex min-h-screen items-center justify-center">
        <div className="text-center">
          <h1 className="text-2xl font-bold text-text-light dark:text-text-dark">Request Not Found</h1>
        </div>
      </div>
    );
  }

  return (
    <div className="container mx-auto px-4 py-8">
      <div className="max-w-6xl mx-auto">
        {/* Header */}
        <div className="mb-8">
          <Link href="/requests" className="text-primary hover:underline mb-4 inline-block">
            ← Back to Requests
          </Link>
          <div className="flex items-start justify-between">
            <div>
              <h1 className="text-3xl font-bold text-text-light dark:text-text-dark mb-2">
                {request.title}
              </h1>
              <p className="text-text-muted-light dark:text-text-muted-dark mb-4">
                {request.description}
              </p>
              <div className="flex items-center gap-3 mt-2">
                <span className="px-3 py-1 rounded-full text-sm font-medium bg-yellow-100 text-yellow-800">
                  {request.priority?.toUpperCase() || 'UNKNOWN'}
                </span>
                <span className="px-3 py-1 rounded-full text-sm font-medium bg-blue-100 text-blue-800">
                  {request.status?.toUpperCase() || 'UNKNOWN'}
                </span>
              </div>
            </div>
          </div>
        </div>

        {/* Request Details */}
        <div className="bg-white dark:bg-gray-800 rounded-lg shadow-sm p-6 mb-8">
          <h3 className="text-lg font-semibold text-text-light dark:text-text-dark mb-4">Request Details</h3>
          <div className="grid grid-cols-1 md:grid-cols-2 gap-4 text-sm">
            <div>
              <span className="font-medium text-text-light dark:text-text-dark">Machine:</span>
              <p className="text-text-muted-light dark:text-text-muted-dark">
                Machine ID: {request.machine_id}
              </p>
            </div>
            <div>
              <span className="font-medium text-text-light dark:text-text-dark">Location:</span>
              <p className="text-text-muted-light dark:text-text-muted-dark">{request.location}</p>
            </div>
            <div>
              <span className="font-medium text-text-light dark:text-text-dark">Budget:</span>
              <p className="text-text-muted-light dark:text-text-muted-dark">
                {request.budget ? `₸${request.budget.toLocaleString()}` : 'Not specified'}
              </p>
            </div>
            <div>
              <span className="font-medium text-text-light dark:text-text-dark">Deadline:</span>
              <p className="text-text-muted-light dark:text-text-muted-dark">
                {request.deadline ? new Date(request.deadline).toLocaleDateString() : 'Not set'}
              </p>
            </div>
          </div>
        </div>

        {/* Offers Section */}
        <div className="bg-white dark:bg-gray-800 rounded-lg shadow-sm p-6">
          <h2 className="text-xl font-semibold text-text-light dark:text-text-dark mb-6">
            Offers ({offers?.data?.length || 0})
          </h2>

          {offers?.data?.length === 0 ? (
            <div className="text-center py-8">
              <div className="text-4xl mb-4">💼</div>
              <p className="text-text-muted-light dark:text-text-muted-dark">No offers yet</p>
            </div>
          ) : (
            <div className="space-y-4">
              {offers?.data?.map((offer: any) => (
                <div key={offer.id} className="border border-border-light dark:border-border-dark rounded-lg p-4">
                  <div className="flex justify-between items-start">
                    <div className="flex-1">
                      <div className="flex items-center gap-3 mb-2">
                        <span className="font-semibold text-text-light dark:text-text-dark">
                          ₸{offer.price?.toLocaleString()}
                        </span>
                        <span className="px-2 py-1 rounded-full text-xs font-medium bg-yellow-100 text-yellow-800">
                          {offer.status?.toUpperCase()}
                        </span>
                      </div>
                      <p className="text-text-muted-light dark:text-text-muted-dark mb-2">
                        {offer.description}
                      </p>
                      <div className="flex gap-4 text-sm text-text-muted-light dark:text-text-muted-dark">
                        <span>Duration: {offer.estimated_duration}h</span>
                        <span>Start: {new Date(offer.start_date).toLocaleDateString()}</span>
                      </div>
                    </div>
                    <div className="flex gap-2 ml-4">
                      <Button size="sm" variant="outline" className="text-red-600 border-red-600">
                        Reject
                      </Button>
                      <Button size="sm">
                        Accept
                      </Button>
                    </div>
                  </div>
                </div>
              ))}
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
