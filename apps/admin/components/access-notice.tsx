import { Lock, ServerOff, ShieldAlert } from 'lucide-react';
import Link from 'next/link';
import { LogoutButton } from '@/components/logout-button';
import { RetryButton } from '@/components/retry-button';
import { Button } from '@/components/ui/button';
import { EmptyState } from '@/components/ui/states';
import type { DeniedAccess } from '@/lib/auth';

export function AccessNotice({ access, nextPath }: { access: DeniedAccess; nextPath: string }) {
  if (access.status === 'unavailable') {
    return (
      <EmptyState
        icon={<ServerOff className="size-6" />}
        title="Сервер сейчас не отвечает"
        description="Проверить вход не удалось. Входить заново не нужно, попробуйте ещё раз через минуту."
        action={<RetryButton />}
      />
    );
  }
  if (access.status === 'forbidden') {
    return (
      <EmptyState
        icon={<ShieldAlert className="size-6" />}
        title="У этого аккаунта нет роли администратора"
        description={`Вы вошли как ${access.phone}. Войдите с номером, которому выдана роль администратора.`}
        action={<LogoutButton label="Войти с другим номером" nextPath={nextPath} />}
      />
    );
  }
  return (
    <EmptyState
      icon={<Lock className="size-6" />}
      title="Нужен вход администратора"
      description="Раздел доступен только после входа."
      action={<Button asChild><Link href={`/login?next=${encodeURIComponent(nextPath)}`} prefetch={false}>Войти</Link></Button>}
    />
  );
}
