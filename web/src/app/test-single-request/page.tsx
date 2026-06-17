'use client';

import { useState } from 'react';
import { RequestService } from '@/services/requests';
import Button from '@/components/ui/Button';

export default function TestSingleRequestPage() {
  const [result, setResult] = useState<any>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [requestId, setRequestId] = useState('3'); // Default to request ID 3

  const testGetRequest = async () => {
    setLoading(true);
    setError(null);
    try {
      console.log(`Testing getRequest for ID: ${requestId}...`);
      const response = await RequestService.getRequest(requestId);
      console.log('Response:', response);
      setResult(response);
    } catch (err: any) {
      console.error('Error:', err);
      setError(err.message);
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="container mx-auto px-4 py-8">
      <h1 className="text-3xl font-bold mb-8">Test Single Request API</h1>
      
      <div className="space-y-4 mb-8">
        <div>
          <label className="block text-sm font-medium mb-2">Request ID:</label>
          <input
            type="text"
            value={requestId}
            onChange={(e) => setRequestId(e.target.value)}
            className="px-3 py-2 border border-gray-300 rounded-md"
            placeholder="Enter request ID"
          />
        </div>
        
        <Button onClick={testGetRequest} loading={loading}>
          Test Get Request by ID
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
