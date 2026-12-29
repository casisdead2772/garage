'use client';

import { RefreshCw } from 'lucide-react';
import { useRouter } from 'next/navigation';
import { useTransition } from 'react';
import { Button } from '@/components/ui/button';

/** Renders the current page on the server again. */
export function RetryButton({ label = 'Повторить' }: { label?: string }) {
  const router = useRouter();
  const [pending, startTransition] = useTransition();
  return (
    <Button variant="secondary" size="sm" className="min-h-11" loading={pending} onClick={() => startTransition(() => router.refresh())}>
      {!pending && <RefreshCw className="size-4" aria-hidden="true" />}
      {label}
    </Button>
  );
}
