'use client';

import { Pencil, Plus } from 'lucide-react';
import { useCallback, useState, type FormEvent, type ReactNode } from 'react';
import { toast } from 'sonner';
import { offerDraft, offerErrors, offerPayload, sameOffer, type OfferDraft, type OfferErrors } from './offer-draft';
import { pointPath, SectionCard, useReportDirty, type ReportDirty } from './section';
import { RequestError } from '@/components/request-error';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Combobox } from '@/components/ui/combobox';
import { Dialog } from '@/components/ui/dialog';
import { Field, Input, Textarea } from '@/components/ui/field';
import { Select } from '@/components/ui/select';
import { appConfig } from '@/config/app';
import type { DictionaryTag } from '@/lib/admin-point';
import { ApiError, apiRequest } from '@/lib/api-client';
import { formatOfferDuration, formatOfferPrice, priceIncludesLabel, type ServiceOffer, type ServicePriceIncludes, type ServicePriceKind } from '@/lib/service-offers';

const PRICE_KINDS: { value: ServicePriceKind; label: string }[] = [
  { value: 'unknown', label: 'Стоимость уточняется' },
  { value: 'exact', label: 'Точная цена' },
  { value: 'from', label: 'Цена «от»' },
  { value: 'range', label: 'Диапазон' },
];
const PRICE_INCLUDES: { value: ServicePriceIncludes; label: string }[] = [
  { value: 'labor', label: 'Только работа' },
  { value: 'labor_and_parts', label: 'Работа и запчасти' },
];

interface OfferProps {
  pointId: string;
  offer: ServiceOffer | null;
  works: DictionaryTag[];
  onSaved: (offer: ServiceOffer) => void;
  onDirty: ReportDirty;
}

function OfferForm({ pointId, offer, works, onSaved, onClose, onDirty }: OfferProps & { onClose: () => void }) {
  const [draft, setDraft] = useState(() => offerDraft(offer));
  const [errors, setErrors] = useState<OfferErrors>({});
  const [error, setError] = useState<unknown>(null);
  const [saving, setSaving] = useState(false);
  useReportDirty('offers', !sameOffer(draft, offerDraft(offer)), onDirty);

  function update(changes: Partial<OfferDraft>) {
    setDraft((current) => ({ ...current, ...changes }));
    setErrors((current) => Object.fromEntries(Object.entries(current).filter(([field]) => !(field in changes))));
  }

  async function save(event: FormEvent) {
    event.preventDefault();
    const problems = offerErrors(draft);
    setErrors(problems);
    setError(null);
    if (Object.keys(problems).length > 0) return;
    setSaving(true);
    try {
      const saved = await apiRequest<ServiceOffer>(`${pointPath(pointId)}/services${offer ? `/${encodeURIComponent(offer.id)}` : ''}`, {
        method: offer ? 'PUT' : 'POST',
        body: offerPayload(draft, offer?.updated_at),
      });
      toast.success(offer ? 'Услуга обновлена' : 'Услуга добавлена');
      onClose();
      onSaved(saved);
    } catch (reason) {
      setSaving(false);
      // The API answers 409 both for a duplicate name and for an outdated version.
      if (reason instanceof ApiError && reason.serverMessage.includes('already exists')) {
        setErrors({ name: 'Услуга с таким названием уже есть' });
      } else if (reason instanceof ApiError && reason.status === 409) {
        setError(new ApiError('Услугу изменили в другом окне. Скопируйте свои правки и обновите страницу.', 409));
      } else {
        setError(reason);
      }
    }
  }

  return (
    <form className="grid gap-5" noValidate onSubmit={save}>
      <Field label="Работа из справочника" error={errors.workId}>
        <Combobox value={draft.workId} placeholder="Начните вводить работу" disabled={saving} aria-invalid={Boolean(errors.workId)}
          options={works.map((work) => ({ value: work.id, label: work.name_ru, keywords: work.aliases }))}
          onChange={({ value, text }) => update({ workId: value, ...(value && !draft.name.trim() ? { name: text } : {}) })} />
      </Field>
      <div className="grid gap-4 sm:grid-cols-[minmax(0,1fr)_11rem]">
        <Field label="Название" error={errors.name}>
          <Input value={draft.name} maxLength={120} disabled={saving} aria-invalid={Boolean(errors.name)} onChange={(event) => update({ name: event.target.value })} />
        </Field>
        <Field label="Длительность, минут" error={errors.duration}>
          <Input inputMode="numeric" value={draft.duration} disabled={saving} aria-invalid={Boolean(errors.duration)} onChange={(event) => update({ duration: event.target.value })} />
        </Field>
      </div>
      <Field label="Описание"><Textarea value={draft.description} rows={3} maxLength={2000} disabled={saving} onChange={(event) => update({ description: event.target.value })} /></Field>
      <div className="grid gap-4 sm:grid-cols-2">
        <Field label="Формат цены"><Select value={draft.priceKind} options={PRICE_KINDS} disabled={saving} onValueChange={(value) => update({ priceKind: value as ServicePriceKind })} /></Field>
        <Field label="Что входит"><Select value={draft.priceIncludes} options={PRICE_INCLUDES} disabled={saving} onValueChange={(value) => update({ priceIncludes: value as ServicePriceIncludes })} /></Field>
        {draft.priceKind !== 'unknown' && (
          <Field label={`${draft.priceKind === 'exact' ? 'Цена' : 'Цена от'}, ${appConfig.regional.currency}`} error={errors.priceFrom}>
            <Input inputMode="decimal" value={draft.priceFrom} disabled={saving} aria-invalid={Boolean(errors.priceFrom)} onChange={(event) => update({ priceFrom: event.target.value })} />
          </Field>
        )}
        {draft.priceKind === 'range' && (
          <Field label={`Цена до, ${appConfig.regional.currency}`} error={errors.priceTo}>
            <Input inputMode="decimal" value={draft.priceTo} disabled={saving} aria-invalid={Boolean(errors.priceTo)} onChange={(event) => update({ priceTo: event.target.value })} />
          </Field>
        )}
      </div>
      <Field label="Условия цены"><Textarea value={draft.priceConditions} rows={2} maxLength={500} disabled={saving} onChange={(event) => update({ priceConditions: event.target.value })} /></Field>
      <label className="flex min-h-11 cursor-pointer items-center gap-3 text-sm font-semibold">
        <input type="checkbox" role="switch" checked={draft.isActive} disabled={saving} onChange={(event) => update({ isActive: event.target.checked })} />
        Показывать клиентам и при записи
      </label>
      {error !== null && <RequestError error={error} />}
      <div className="flex flex-col-reverse gap-3 sm:flex-row sm:justify-end">
        <Button variant="secondary" disabled={saving} onClick={onClose}>Отмена</Button>
        <Button type="submit" loading={saving}>Сохранить услугу</Button>
      </div>
    </form>
  );
}

function OfferDialog({ trigger, onDirty, ...props }: OfferProps & { trigger: ReactNode }) {
  const [open, setOpen] = useState(false);
  const [dirty, setDirty] = useState(false);
  const report = useCallback<ReportDirty>((section, value) => {
    setDirty(value);
    onDirty(section, value);
  }, [onDirty]);
  return (
    <Dialog open={open} trigger={trigger} title={props.offer ? 'Изменить услугу' : 'Новая услуга'} className="sm:max-w-2xl"
      onOpenChange={(next) => { if (next || !dirty || window.confirm('Закрыть без сохранения?')) setOpen(next); }}>
      <OfferForm {...props} onDirty={report} onClose={() => setOpen(false)} />
    </Dialog>
  );
}

export function OffersSection({ pointId, initialOffers, works, onDirty }: {
  pointId: string;
  initialOffers: ServiceOffer[];
  works: DictionaryTag[];
  onDirty: ReportDirty;
}) {
  const [offers, setOffers] = useState(initialOffers);
  const common = {
    pointId, works, onDirty,
    onSaved: (saved: ServiceOffer) => setOffers((current) => [...current.filter((item) => item.id !== saved.id), saved]
      .sort((left, right) => left.name.localeCompare(right.name, appConfig.regional.locale))),
  };
  return (
    <SectionCard id="offers" title="Услуги и цены" description="Удалить услугу нельзя, но её можно скрыть от клиентов."
      action={<OfferDialog {...common} offer={null} trigger={<Button variant="secondary"><Plus className="size-4" aria-hidden="true" />Добавить</Button>} />}>
      {offers.length === 0 && <p className="text-sm text-muted">Услуг пока нет.</p>}
      <ul className="grid gap-2">
        {offers.map((offer) => (
          <li key={offer.id} className="flex flex-wrap items-center gap-x-4 gap-y-2 rounded-xl border border-line px-4 py-3">
            <div className="min-w-0 flex-1 basis-48">
              <p className="break-words font-semibold">{offer.name}</p>
              <p className="mt-1 text-sm text-muted">{offer.work?.name_ru ?? 'Работа не выбрана'} · {formatOfferDuration(offer.duration_minutes)}</p>
            </div>
            <div className="text-sm">
              <p className="font-semibold">{formatOfferPrice(offer)}</p>
              {offer.price_kind !== 'unknown' && <p className="mt-1 text-muted">{priceIncludesLabel(offer.price_includes)}</p>}
            </div>
            {!offer.is_active && <Badge>Скрыта</Badge>}
            <OfferDialog {...common} offer={offer} trigger={(
              <Button variant="ghost" size="icon" aria-label={`Изменить: ${offer.name}`}><Pencil className="size-4" aria-hidden="true" /></Button>
            )} />
          </li>
        ))}
      </ul>
    </SectionCard>
  );
}
