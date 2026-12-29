'use client';

import { Trash2 } from 'lucide-react';
import { useState, type FormEvent } from 'react';
import { pointPath, SectionCard, useReportDirty, type ReportDirty } from './section';
import { RequestError } from '@/components/request-error';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { ConfirmDialog } from '@/components/ui/confirm-dialog';
import { Field, Input, PhoneInput } from '@/components/ui/field';
import { appConfig } from '@/config/app';
import type { PointPhone } from '@/lib/admin-point';
import { apiRequest } from '@/lib/api-client';

export function PhonesSection({ pointId, phones, onChange, onDirty }: {
  pointId: string;
  phones: PointPhone[];
  onChange: (phones: PointPhone[]) => void;
  onDirty: ReportDirty;
}) {
  const [phone, setPhone] = useState('');
  const [label, setLabel] = useState('');
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<unknown>(null);
  const path = `${pointPath(pointId)}/phones`;
  useReportDirty('phones', Boolean(phone.trim() || label.trim()), onDirty);

  async function send(url: string, init: Parameters<typeof apiRequest>[1]) {
    setBusy(true);
    setError(null);
    try {
      const { items } = await apiRequest<{ items: PointPhone[] }>(url, init);
      onChange(items);
      return true;
    } catch (reason) {
      setError(reason);
      return false;
    } finally {
      setBusy(false);
    }
  }

  async function add(event: FormEvent) {
    event.preventDefault();
    const done = await send(path, {
      method: 'POST',
      body: { phone: phone.trim(), label: label.trim() },
      messages: { 400: `Нужен международный формат, например ${appConfig.regional.phoneExample}`, 409: 'Этот номер уже есть или номеров слишком много' },
    });
    if (done) {
      setPhone('');
      setLabel('');
    }
  }

  return (
    <SectionCard id="phones" title="Все телефоны" description="На любой из них можно получить код и подключить сервис. В каталоге виден только основной, он меняется в контактах.">
      <div className="grid gap-4">
        {phones.length === 0 && <p className="text-sm text-muted">Телефонов нет: подключить сервис можно только через обращение.</p>}
        <ul className="grid gap-2">
          {phones.map((item) => (
            <li key={item.id} className="flex min-h-14 flex-wrap items-center gap-x-3 gap-y-1 rounded-xl border border-line px-4 py-2">
              <span className="font-semibold">{item.phone}</span>
              {item.label && <span className="min-w-0 break-words text-sm text-muted">{item.label}</span>}
              {item.is_primary ? <Badge className="ml-auto">Основной</Badge> : (
                <ConfirmDialog
                  trigger={<Button className="ml-auto" variant="ghost" size="icon" aria-label={`Удалить номер ${item.phone}`} disabled={busy}><Trash2 className="size-4" aria-hidden="true" /></Button>}
                  title="Удалить номер?" description={item.phone} confirmLabel="Удалить" destructive
                  onConfirm={() => void send(`${path}/${item.id}`, { method: 'DELETE' })}
                />
              )}
            </li>
          ))}
        </ul>
        <form className="grid items-end gap-3 sm:grid-cols-[1fr_1fr_auto]" onSubmit={add}>
          <Field label="Ещё номер"><PhoneInput value={phone} placeholder={appConfig.regional.phoneExample} required onChange={(event) => setPhone(event.target.value)} /></Field>
          <Field label="Подпись"><Input value={label} placeholder="Приёмка" maxLength={60} onChange={(event) => setLabel(event.target.value)} /></Field>
          <Button type="submit" variant="secondary" loading={busy}>Добавить</Button>
        </form>
        {error !== null && <RequestError error={error} />}
      </div>
    </SectionCard>
  );
}
