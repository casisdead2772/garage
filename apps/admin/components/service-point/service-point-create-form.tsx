'use client';

import { useRouter } from 'next/navigation';
import { useRef, useState } from 'react';
import { toast } from 'sonner';
import { ContactFields } from './contact-fields';
import { MainFields } from './main-fields';
import { OpeningHoursEditor } from './opening-hours-editor';
import { RequestError } from '@/components/request-error';
import { Button } from '@/components/ui/button';
import { Card, SectionHeader } from '@/components/ui/card';
import { Field, Input } from '@/components/ui/field';
import { appConfig } from '@/config/app';
import { apiRequest } from '@/lib/api-client';
import { createHoursDraft } from '@/lib/opening-hours';
import {
  buildCreatePayload,
  buildPatch,
  parseCoordinatePair,
  validateLocation,
  validatePatch,
  type FieldErrors,
  type LocationFields,
  type ServicePointDraft,
} from '@/lib/service-point-draft';

const EMPTY_DRAFT: ServicePointDraft = {
  fields: { name: '', name_ru: '', category: 'car_repair', brand: '', phone: '', website: '', description: '', price_category: '' },
  hours: createHoursDraft('', []),
};

const EMPTY_LOCATION: LocationFields = {
  address: '', city: '', latitude: '', longitude: '', time_zone: appConfig.regional.timeZone,
};

export function ServicePointCreateForm() {
  const router = useRouter();
  const formRef = useRef<HTMLFormElement>(null);
  const [draft, setDraft] = useState(EMPTY_DRAFT);
  const [location, setLocation] = useState(EMPTY_LOCATION);
  const [errors, setErrors] = useState<FieldErrors>({});
  const [error, setError] = useState<unknown>(null);
  const [saving, setSaving] = useState(false);

  function clearErrors(fields: string[]) {
    setErrors((current) => Object.fromEntries(Object.entries(current).filter(([field]) => !fields.includes(field))));
  }

  function changeFields(changes: Partial<ServicePointDraft['fields']>) {
    setDraft((current) => ({ ...current, fields: { ...current.fields, ...changes } }));
    clearErrors(Object.keys(changes));
  }

  function changeLocation(changes: Partial<LocationFields>) {
    setLocation((current) => ({ ...current, ...changes }));
    clearErrors(Object.keys(changes));
  }

  async function create(event: React.FormEvent) {
    event.preventDefault();
    const problems: FieldErrors = {
      ...validatePatch({ ...buildPatch(EMPTY_DRAFT, draft), name: draft.fields.name.trim() }, draft),
      ...validateLocation(location),
    };
    setErrors(problems);
    setError(null);
    if (Object.keys(problems).length > 0) {
      const invalid = [...(formRef.current?.querySelectorAll<HTMLElement>('[name]') ?? [])]
        .find((control) => (control.getAttribute('name') ?? '') in problems);
      (invalid ?? formRef.current?.querySelector<HTMLElement>('#opening-hours'))?.focus();
      return;
    }

    setSaving(true);
    try {
      const point = await apiRequest<{ id: string }>('/api/services', { method: 'POST', body: buildCreatePayload(draft, location) });
      toast.success('Карточка создана');
      router.push(`/services/${encodeURIComponent(point.id)}`);
    } catch (reason) {
      setError(reason);
      setSaving(false);
    }
  }

  function locationInput(field: keyof LocationFields) {
    return {
      name: field,
      value: location[field],
      disabled: saving,
      'aria-required': true,
      'aria-invalid': errors[field] ? true : undefined,
      onChange: (event: React.ChangeEvent<HTMLInputElement>) => changeLocation({ [field]: event.target.value }),
    };
  }

  return (
    <form ref={formRef} className="grid gap-5" noValidate onSubmit={create}>
      <Card>
        <SectionHeader title="Основные данные" description="Обязательные поля отмечены звёздочкой." className="mb-5" />
        <MainFields fields={draft.fields} errors={errors} disabled={saving} onChange={changeFields} />
      </Card>

      <Card>
        <SectionHeader title="Расположение" description="Координаты нужны для расстояния в поиске. Всё можно изменить позже." className="mb-5" />
        <div className="grid gap-5 sm:grid-cols-2">
          <Field label="Город *" error={errors.city}><Input {...locationInput('city')} maxLength={100} /></Field>
          <Field label="Адрес *" error={errors.address}><Input {...locationInput('address')} maxLength={500} /></Field>
          <Field label="Широта *" hint="Можно вставить сразу пару с карты: 52.2297, 21.0122" error={errors.latitude}>
            <Input {...locationInput('latitude')} onPaste={(event) => {
              const pair = parseCoordinatePair(event.clipboardData.getData('text'));
              if (!pair) return;
              event.preventDefault();
              changeLocation(pair);
            }} />
          </Field>
          <Field label="Долгота *" error={errors.longitude}><Input {...locationInput('longitude')} /></Field>
          <Field label="Часовой пояс *" error={errors.time_zone}><Input {...locationInput('time_zone')} /></Field>
        </div>
      </Card>

      <Card>
        <SectionHeader title="Контакты и цены" className="mb-5" />
        <ContactFields fields={draft.fields} errors={errors} disabled={saving} onChange={changeFields} />
      </Card>

      <Card id="opening-hours" tabIndex={-1} className="scroll-mt-20 outline-none">
        <SectionHeader title="Часы работы" description="Можно заполнить позже." className="mb-5" />
        <OpeningHoursEditor original={EMPTY_DRAFT.hours} value={draft.hours} error={errors.hours} disabled={saving}
          onChange={(hours) => {
            setDraft((current) => ({ ...current, hours }));
            clearErrors(['hours']);
          }} />
      </Card>

      {error !== null && <RequestError error={error} />}
      <div className="flex flex-wrap items-center justify-between gap-4">
        <p className="max-w-xl text-sm leading-6 text-muted">Карточка сразу появится в каталоге: без владельца и без отметки о проверке. Фото добавляется после создания.</p>
        <Button type="submit" className="w-full sm:w-auto" loading={saving}>Создать карточку</Button>
      </div>
    </form>
  );
}
