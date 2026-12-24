'use client';

import { Inbox } from 'lucide-react';
import { useRouter } from 'next/navigation';
import { useRef, useState, type ComponentType } from 'react';
import { Alert } from '@/components/ui/alert';
import { EmptyState, Spinner } from '@/components/ui/states';

/** Hides a decided request at once, moves focus to the next one and reloads the queue in the background. */
export function ModerationQueue<T>({ items, total, pending, emptyText, getKey, RequestCard }: {
  items: T[];
  total: number;
  /** True for the queue of undecided requests. */
  pending: boolean;
  emptyText: string;
  getKey: (item: T) => string;
  RequestCard: ComponentType<{ item: T; onDecided: () => void }>;
}) {
  const router = useRouter();
  const summaryRef = useRef<HTMLParagraphElement>(null);
  const cardsRef = useRef(new Map<string, HTMLLIElement>());
  const [decided, setDecided] = useState<ReadonlySet<string>>(new Set());

  const visible = items.filter((item) => !decided.has(getKey(item)));
  const left = total - (items.length - visible.length);

  function complete(key: string) {
    const card = cardsRef.current.get(key);
    // Do not steal focus when the moderator is already working on another card.
    if (card && (card.contains(document.activeElement) || document.activeElement === document.body)) {
      const next = card.nextElementSibling ?? card.previousElementSibling;
      (next instanceof HTMLElement ? next : summaryRef.current)?.focus();
    }
    setDecided((current) => new Set(current).add(key));
    router.refresh();
  }

  return (
    <div className="grid gap-4">
      <p ref={summaryRef} tabIndex={-1} className="w-fit text-sm font-semibold text-ink outline-none" role="status">
        {pending ? 'Ждут решения' : 'Всего'}: {left}
      </p>
      {left > visible.length && visible.length > 0 && (
        <Alert tone="info">
          Показано заявок: {visible.length} из {left}, сначала самые ранние.{' '}
          {pending ? 'Следующие появятся, когда вы примете решения по этим.' : 'Остальные здесь посмотреть нельзя.'}
        </Alert>
      )}
      {visible.length === 0 && (left > 0
        ? <Spinner label="Загружаем следующие заявки…" />
        : <EmptyState icon={<Inbox className="size-6" />} title="Заявок нет" description={emptyText} />
      )}
      <ul className="grid gap-4">
        {visible.map((item) => {
          const key = getKey(item);
          return (
            <li
              key={key}
              ref={(element) => {
                if (element) cardsRef.current.set(key, element);
                else cardsRef.current.delete(key);
              }}
              tabIndex={-1}
              className="scroll-mt-20 rounded-2xl outline-none focus:ring-4 focus:ring-plate/25 lg:scroll-mt-6"
            >
              <RequestCard item={item} onDecided={() => complete(key)} />
            </li>
          );
        })}
      </ul>
    </div>
  );
}
