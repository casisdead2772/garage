'use client';

import Link from 'next/link';
import { useCallback, useEffect, useState } from 'react';
import { ContactsSection, HoursSection, LocationSection, MainSection, StatusSection } from './field-sections';
import { OffersSection } from './offers-section';
import { PhonesSection } from './phones-section';
import { PhotoPanel } from './photo-panel';
import { pointPath, SectionCard, type ReportDirty } from './section';
import { TagsSection } from './tags-section';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import type { AdminPoint, AdminPointPage, PointMember, PointPhone } from '@/lib/admin-point';
import { apiRequest } from '@/lib/api-client';

const ROLE_LABELS: Record<PointMember['role'], string> = { owner: 'Владелец', manager: 'Менеджер', staff: 'Сотрудник' };

/** Asks before closing the tab or following a link. The browser Back button inside the app is not covered. */
function useLeaveWarning(active: boolean) {
  useEffect(() => {
    if (!active) return;
    const onBeforeUnload = (event: BeforeUnloadEvent) => event.preventDefault();
    function onClick(event: MouseEvent) {
      if (event.button !== 0 || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
      const link = event.target instanceof Element ? event.target.closest('a[href]') : null;
      if (!(link instanceof HTMLAnchorElement) || (link.target && link.target !== '_self')) return;
      if (link.origin !== window.location.origin || link.pathname === window.location.pathname) return;
      if (!window.confirm('Есть несохранённые изменения. Уйти со страницы без сохранения?')) {
        event.preventDefault();
        event.stopPropagation();
      }
    }
    window.addEventListener('beforeunload', onBeforeUnload);
    // Capture on window runs before the click handler of next/link.
    window.addEventListener('click', onClick, true);
    return () => {
      window.removeEventListener('beforeunload', onBeforeUnload);
      window.removeEventListener('click', onClick, true);
    };
  }, [active]);
}

function MembersSection({ members, openAppeals }: { members: PointMember[]; openAppeals: number }) {
  return (
    <SectionCard id="members" title="Владелец и доступ"
      description="Владелец меняется только через обращение или в кабинете сервиса, здесь его назначить нельзя."
      action={(
        <Button asChild variant="secondary"><Link href="/appeals" prefetch={false}>{openAppeals > 0 ? `Открытых обращений: ${openAppeals}` : 'Обращения'}</Link></Button>
      )}>
      {members.length === 0 && <p className="text-sm text-muted">Владельца пока нет.</p>}
      <ul className="grid gap-2">
        {members.map((member) => (
          <li key={member.phone} className="flex min-h-14 flex-wrap items-center gap-3 rounded-xl border border-line px-4 py-2">
            <span className="font-semibold">{member.phone}</span>
            {member.display_name && <span className="text-sm text-muted">{member.display_name}</span>}
            <Badge className="ml-auto" tone={member.role === 'owner' ? 'success' : 'neutral'}>{ROLE_LABELS[member.role]}</Badge>
          </li>
        ))}
      </ul>
    </SectionCard>
  );
}

export function ServicePointEditor({ page }: { page: AdminPointPage }) {
  const [point, setPoint] = useState(page.point);
  const [phones, setPhones] = useState(page.phones);
  const [dirty, setDirty] = useState<ReadonlySet<string>>(new Set());
  useLeaveWarning(dirty.size > 0);

  const onDirty = useCallback<ReportDirty>((section, value) => {
    setDirty((current) => {
      if (current.has(section) === value) return current;
      const next = new Set(current);
      if (value) next.add(section);
      else next.delete(section);
      return next;
    });
  }, []);

  function saved(next: AdminPoint) {
    if (next.phone !== point.phone) {
      // The main number is one of the list, so the list changes too.
      apiRequest<{ items: PointPhone[] }>(`${pointPath(point.id)}/phones`).then(({ items }) => setPhones(items), () => undefined);
    }
    setPoint(next);
  }

  const editor = { point, onSaved: saved, onDirty };
  return (
    <div className="grid gap-5">
      <StatusSection {...editor} />
      <MainSection {...editor} />
      <LocationSection {...editor} />
      <TagsSection pointId={point.id} initialTags={page.tags} makes={page.makes} works={page.works} onDirty={onDirty} />
      <ContactsSection {...editor} />
      <PhonesSection pointId={point.id} phones={phones} onChange={setPhones} onDirty={onDirty} />
      <HoursSection {...editor} />
      <OffersSection pointId={point.id} initialOffers={page.offers} works={page.works} onDirty={onDirty} />
      <PhotoPanel {...editor} />
      <MembersSection members={page.members} openAppeals={page.openAppeals} />
    </div>
  );
}
