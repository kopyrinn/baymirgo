'use client';

import { useEffect, useState } from 'react';
import { Button, Card, CardContent } from '@/components/ui';

function serializeError(error: unknown) {
  return {
    error: error instanceof Error ? error.message : String(error),
    stack: error instanceof Error ? error.stack : undefined,
  };
}

export default function TestRequestsPage() {
  const [result, setResult] = useState<any>(null);
  const [loading, setLoading] = useState(false);
  const [authInfo, setAuthInfo] = useState({ token: false, user: false });

  useEffect(() => {
    setAuthInfo({
      token: Boolean(localStorage.getItem('baimir_access_token')),
      user: Boolean(localStorage.getItem('baimir_user')),
    });
  }, []);

  const testRequests = async () => {
    setLoading(true);
    setResult(null);

    try {
      const token = localStorage.getItem('baimir_access_token');
      console.log('Using token:', token ? 'Token found' : 'No token');
      
      const response = await fetch(`${process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080/api/v1'}/requests?page=1&limit=10`, {
        method: 'GET',
        headers: {
          'Content-Type': 'application/json',
          'Authorization': token ? `Bearer ${token}` : '',
        },
      });

      console.log('Response status:', response.status);
      console.log('Response headers:', Object.fromEntries(response.headers.entries()));

      const data = await response.json();
      console.log('Response data:', data);

      setResult({
        status: response.status,
        ok: response.ok,
        data: data,
        headers: Object.fromEntries(response.headers.entries()),
      });
    } catch (error) {
      console.error('API test error:', error);
      setResult(serializeError(error));
    } finally {
      setLoading(false);
    }
  };

  const testRequestsWithoutPagination = async () => {
    setLoading(true);
    setResult(null);

    try {
      const token = localStorage.getItem('baimir_access_token');
      console.log('Using token:', token ? 'Token found' : 'No token');
      
      const response = await fetch(`${process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080/api/v1'}/requests`, {
        method: 'GET',
        headers: {
          'Content-Type': 'application/json',
          'Authorization': token ? `Bearer ${token}` : '',
        },
      });

      console.log('Response status:', response.status);
      const data = await response.json();
      console.log('Response data:', data);

      setResult({
        status: response.status,
        ok: response.ok,
        data: data,
      });
    } catch (error) {
      console.error('API test error:', error);
      setResult(serializeError(error));
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="min-h-screen p-8 bg-background-light dark:bg-background-dark">
      <div className="max-w-4xl mx-auto space-y-6">
        <h1 className="text-2xl font-bold text-text-light dark:text-text-dark">
          Test Requests API
        </h1>

        <div className="flex gap-4">
          <Button
            onClick={testRequests}
            isLoading={loading}
          >
            Test /requests?page=1&limit=10
          </Button>

          <Button
            onClick={testRequestsWithoutPagination}
            isLoading={loading}
            variant="secondary"
          >
            Test /requests (no params)
          </Button>
        </div>

        {result && (
          <Card>
            <CardContent className="p-6">
              <h3 className="text-lg font-semibold text-text-light dark:text-text-dark mb-4">
                API Response
              </h3>
              <pre className="bg-background-light dark:bg-background-dark p-4 rounded-lg overflow-auto text-sm max-h-96">
                {JSON.stringify(result, null, 2)}
              </pre>
            </CardContent>
          </Card>
        )}

        <Card>
          <CardContent className="p-6">
            <h3 className="text-lg font-semibold text-text-light dark:text-text-dark mb-4">
              Current Auth Info
            </h3>
            <div className="space-y-2 text-sm">
              <p><strong>Token:</strong> {authInfo.token ? 'Present' : 'Missing'}</p>
              <p><strong>User:</strong> {authInfo.user ? 'Present' : 'Missing'}</p>
            </div>
          </CardContent>
        </Card>
      </div>
    </div>
  );
}
