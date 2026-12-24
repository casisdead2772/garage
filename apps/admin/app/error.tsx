'use client';

import { ServerOff } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { EmptyState } from '@/components/ui/states';

export default function ErrorPage({ retry }: { error: Error & { digest?: string }; retry: () => void }) {
  return (
    <div role="alert">
      <EmptyState
        icon={<ServerOff className="size-6" />}
        title="Не удалось открыть раздел"
        description="Сервер не ответил или вернул ошибку. Попробуйте ещё раз через минуту."
        action={<Button onClick={() => retry()}>Повторить</Button>}
      />
    </div>
  );
}
