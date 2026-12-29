'use client';

import { LogOut } from 'lucide-react';
import { useRouter } from 'next/navigation';
import { useState } from 'react';
import { Button } from '@/components/ui/button';
import { apiRequest, errorText } from '@/lib/api-client';

export function LogoutButton({ label = 'Выйти', nextPath }: { label?: string; nextPath?: string }) {
  const router = useRouter();
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  async function logout() {
    setLoading(true);
    setError('');
    try {
      await apiRequest<void>('/api/auth/logout', { method: 'POST' });
      router.replace(nextPath ? `/login?next=${encodeURIComponent(nextPath)}` : '/login');
      router.refresh();
    } catch (reason) {
      setError(errorText(reason));
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="grid gap-2">
      <Button variant="secondary" size="sm" className="min-h-11" loading={loading} onClick={logout}>
        {!loading && <LogOut className="size-4" aria-hidden="true" />}
        {label}
      </Button>
      {error && <p className="text-xs leading-5 text-danger" role="alert">{error}</p>}
    </div>
  );
}
