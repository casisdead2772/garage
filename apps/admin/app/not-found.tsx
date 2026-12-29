import { SearchX } from 'lucide-react';
import Link from 'next/link';
import { Button } from '@/components/ui/button';
import { EmptyState } from '@/components/ui/states';

export default function NotFound() {
  return (
    <EmptyState
      icon={<SearchX className="size-6" />}
      title="Страница не найдена"
      description="Проверьте адрес. Если это карточка сервиса, её могли удалить или скрыть из каталога."
      action={<Button asChild><Link href="/services" prefetch={false}>К списку сервисов</Link></Button>}
    />
  );
}
