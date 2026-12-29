'use client';

import Link from 'next/link';
import { usePathname } from 'next/navigation';
import type { ReactNode } from 'react';
import { Alert } from '@/components/ui/alert';
import { Button } from '@/components/ui/button';
import { ApiError, errorText } from '@/lib/api-client';

/** Error of a failed action. Login opens in a new tab, so that typed data stays on the page. */
export function RequestError({ error, conflictAction }: { error: unknown; conflictAction?: ReactNode }) {
  const pathname = usePathname();
  const status = error instanceof ApiError ? error.status : undefined;

  if (status === 401) {
    return (
      <Alert
        title="Сессия истекла"
        action={(
          <Button asChild variant="secondary" size="sm" className="min-h-11">
            <Link href={`/login?next=${encodeURIComponent(pathname)}`} target="_blank" prefetch={false}>Войти в новой вкладке</Link>
          </Button>
        )}
      >
        Войдите снова и повторите действие. Введённые данные останутся на этой странице.
      </Alert>
    );
  }
  return <Alert action={status === 409 ? conflictAction : undefined}>{errorText(error)}</Alert>;
}
