'use client';

import { useState } from 'react';
import { RequestService } from '@/services/requests';
import Button from '@/components/ui/Button';

export default function TestRequestsApiPage() {
  const [result, setResult] = useState<any>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const testGetRequests = async () => {
    setLoading(true);
    setError(null);
    try {
      console.log('Testing getRequests...');
      const response = await RequestService.getRequests(1, 20, { status: 'pending' });
      console.log('Response:', response);
      setResult(response);
    } catch (err: any) {
      console.error('Error:', err);
      setError(err.message);
    } finally {
      setLoading(false);
    }
  };

  const testGetRequestsNoFilters = async () => {
    setLoading(true);
    setError(null);
    try {
      console.log('Testing getRequests without filters...');
      const response = await RequestService.getRequests(1, 20);
      console.log('Response:', response);
      setResult(response);
    } catch (err: any) {
      console.error('Error:', err);
      setError(err.message);
    } finally {
      setLoading(false);
    }
  };

  const checkAuth = () => {
    const token = localStorage.getItem('baimir_token');
    const user = localStorage.getItem('baimir_user');
    console.log('Token:', token);
    console.log('User:', user);
    setResult({ token, user: user ? JSON.parse(user) : null });
  };

  return (
    <div className="container mx-auto px-4 py-8">
      <h1 className="text-3xl font-bold mb-8">Test Requests API</h1>
      
      <div className="space-y-4 mb-8">
        <Button onClick={checkAuth}>
          Check Auth Status
        </Button>
        
        <Button onClick={testGetRequestsNoFilters} loading={loading}>
          Test Get Requests (No Filters)
        </Button>
        
        <Button onClick={testGetRequests} loading={loading}>
          Test Get Requests (Pending Only)
        </Button>
      </div>

      {error && (
        <div className="bg-red-100 border border-red-400 text-red-700 px-4 py-3 rounded mb-4">
          <strong>Error:</strong> {error}
        </div>
      )}

      {result && (
        <div className="bg-gray-100 p-4 rounded">
          <h3 className="font-bold mb-2">Result:</h3>
          <pre className="text-sm overflow-auto">
            {JSON.stringify(result, null, 2)}
          </pre>
        </div>
      )}
    </div>
  );
}
