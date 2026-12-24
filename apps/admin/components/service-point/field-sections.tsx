'use client';

import { ExternalLink } from 'lucide-react';
import type { ChangeEvent } from 'react';
import { OpeningHoursEditor } from './opening-hours-editor';
import { SectionForm, useSection, type EditorProps } from './section';
import { Alert } from '@/components/ui/alert';
import { Field, Input, Textarea } from '@/components/ui/field';
import { Select } from '@/components/ui/select';
import { appConfig } from '@/config/app';
import type { AdminPoint } from '@/lib/admin-point';
import {
  BOOKING_MODE_LABELS,
  CATEGORY_LABELS,
  PRICE_CATEGORY_LABELS,
  VERIFICATION_STATUS_LABELS,
} from '@/lib/auto-service-points';
import { createHoursDraft, hoursPatch, validateWeek, type HoursDraft } from '@/lib/opening-hours';
import { isPhone, isTimeZone, isWebsite, parseCoordinate, parseCoordinatePair, TIME_ZONE_PROBLEM } from '@/lib/service-point-draft';

type Texts = Record<string, string>;

const options = (labels: Texts) => Object.entries(labels).map(([value, label]) => ({ value, label }));

/** Changed values only, so an old value the API no longer accepts does not block other edits. */
function textPatch(original: Texts, draft: Texts): Texts {
  return Object.fromEntries(Object.entries(draft)
    .map(([key, value]) => [key, value.trim()] as const)
    .filter(([key, value]) => value !== (original[key] ?? '').trim()));
}

/** Props of a text control bound to one field of a section. */
function bind<K extends string>(section: {
  draft: Record<K, string>;
  errors: Partial<Texts>;
  saving: boolean;
  change: (changes: Partial<Record<K, string>>) => void;
}, name: K) {
  return {
    name,
    value: section.draft[name],
    disabled: section.saving,
    'aria-invalid': section.errors[name] ? true as const : undefined,
    onChange: (event: ChangeEvent<HTMLInputElement | HTMLTextAreaElement>) =>
      section.change({ [name]: event.target.value } as Partial<Record<K, string>>),
  };
}

const readMain = ({ name, name_ru, category, brand, operator_name, description }: AdminPoint) => ({
  name, name_ru, category: category as string, brand, operator_name, description,
});
const validateMain = (patch: object): Partial<Texts> => 'name' in patch && !patch.name ? { name: 'Укажите название' } : {};

export function MainSection(editor: EditorProps) {
  const section = useSection({ id: 'main', editor, read: readMain, toPatch: textPatch, validate: validateMain });
  return (
    <SectionForm form={section.form} title="Основные данные">
      <div className="grid gap-5 sm:grid-cols-2">
        <Field label="Название *" error={section.errors.name}><Input {...bind(section, 'name')} maxLength={300} aria-required /></Field>
        <Field label="Название на русском" hint="Если заполнено, показывается вместо основного"><Input {...bind(section, 'name_ru')} maxLength={300} /></Field>
        <Field label="Категория *">
          <Select name="category" value={section.draft.category} disabled={section.saving} options={options(CATEGORY_LABELS)}
            onValueChange={(category) => section.change({ category })} />
        </Field>
        <Field label="Бренд" hint="Сеть или вывеска"><Input {...bind(section, 'brand')} maxLength={300} /></Field>
        <Field label="Юридическое лицо" className="sm:col-span-2"><Input {...bind(section, 'operator_name')} maxLength={300} /></Field>
        <Field label="Описание" className="sm:col-span-2"><Textarea {...bind(section, 'description')} rows={5} maxLength={5000} /></Field>
      </div>
    </SectionForm>
  );
}

const readContacts = ({ phone, website, price_category }: AdminPoint) => ({ phone, website, price_category: price_category as string });

function validateContacts(patch: object): Partial<Texts> {
  const { phone, website } = patch as { phone?: string; website?: string };
  return {
    ...(phone && !isPhone(phone) ? { phone: 'Нужен международный формат: + и код страны' } : {}),
    ...(website && !isWebsite(website) ? { website: 'Нужен полный адрес, например https://example.com' } : {}),
  };
}

export function ContactsSection(editor: EditorProps) {
  const section = useSection({ id: 'contacts', editor, read: readContacts, toPatch: textPatch, validate: validateContacts });
  return (
    <SectionForm form={section.form} title="Контакты и уровень цен">
      <div className="grid gap-5 sm:grid-cols-2">
        <Field label="Основной телефон" hint={`Виден всем. Например, ${appConfig.regional.phoneExample}`} error={section.errors.phone}>
          <Input {...bind(section, 'phone')} type="tel" maxLength={64} />
        </Field>
        <Field label="Сайт" error={section.errors.website}><Input {...bind(section, 'website')} type="url" maxLength={2048} placeholder="https://" /></Field>
        <Field label="Ценовая категория">
          <Select name="price_category" value={section.draft.price_category} disabled={section.saving}
            options={[{ value: '', label: 'Не указана' }, ...options(PRICE_CATEGORY_LABELS)]}
            onValueChange={(price_category) => section.change({ price_category })} />
        </Field>
      </div>
    </SectionForm>
  );
}

const readLocation = ({ address, city, street, housenumber, postcode, latitude, longitude }: AdminPoint) => ({
  address, city, street, housenumber, postcode, latitude: String(latitude), longitude: String(longitude),
});
type LocationDraft = ReturnType<typeof readLocation>;

function locationPatch(original: LocationDraft, draft: LocationDraft): object {
  const { latitude, longitude, ...patch } = textPatch(original, draft);
  if (latitude === undefined && longitude === undefined) return patch;
  // The API takes only a pair.
  return { ...patch, latitude: parseCoordinate(draft.latitude, 90), longitude: parseCoordinate(draft.longitude, 180) };
}

function validateLocation(patch: object): Partial<Texts> {
  const values = patch as { address?: string; city?: string; latitude?: number | null; longitude?: number | null };
  return {
    ...(values.city === '' ? { city: 'Укажите город' } : {}),
    ...(values.address === '' ? { address: 'Укажите адрес' } : {}),
    ...(values.latitude === null ? { latitude: 'Число от -90 до 90' } : {}),
    ...(values.longitude === null ? { longitude: 'Число от -180 до 180' } : {}),
  };
}

export function LocationSection(editor: EditorProps) {
  const section = useSection({ id: 'location', editor, read: readLocation, toPatch: locationPatch, validate: validateLocation });
  const latitude = parseCoordinate(section.draft.latitude, 90);
  const longitude = parseCoordinate(section.draft.longitude, 180);
  return (
    <SectionForm form={section.form} title="Адрес и координаты" description="Расстояние в поиске считается по координатам. Адрес на него не влияет.">
      {editor.point.quality_flags.includes('approximate_location') && (
        <Alert tone="warning" title="Точное место не указано">Сейчас это только центр города. Введите настоящие координаты и сохраните.</Alert>
      )}
      <div className="grid gap-5 sm:grid-cols-2">
        <Field label="Город *" error={section.errors.city}><Input {...bind(section, 'city')} maxLength={100} aria-required /></Field>
        <Field label="Адрес *" hint="Показывается в карточке целиком" error={section.errors.address}><Input {...bind(section, 'address')} maxLength={500} aria-required /></Field>
        <Field label="Улица"><Input {...bind(section, 'street')} maxLength={300} /></Field>
        <div className="grid grid-cols-2 gap-5">
          <Field label="Дом"><Input {...bind(section, 'housenumber')} maxLength={50} /></Field>
          <Field label="Индекс"><Input {...bind(section, 'postcode')} maxLength={20} /></Field>
        </div>
        <Field label="Вставить пару координат" className="sm:col-span-2" hint="Скопируйте из любой карты. Поля ниже заполнятся сами.">
          <Input placeholder="52.1935, 21.0230" disabled={section.saving} onChange={(event) => {
            const pair = parseCoordinatePair(event.target.value);
            if (pair) section.change(pair);
          }} />
        </Field>
        <Field label="Широта *" error={section.errors.latitude}><Input {...bind(section, 'latitude')} aria-required /></Field>
        <Field label="Долгота *" error={section.errors.longitude}><Input {...bind(section, 'longitude')} aria-required /></Field>
      </div>
      {latitude !== null && longitude !== null && (
        <a className="inline-flex min-h-11 w-fit items-center gap-2 text-sm font-semibold text-brand" target="_blank" rel="noreferrer"
          href={`https://www.openstreetmap.org/?mlat=${latitude}&mlon=${longitude}#map=18/${latitude}/${longitude}`}>
          <ExternalLink className="size-4" aria-hidden="true" />Проверить точку на OpenStreetMap
        </a>
      )}
    </SectionForm>
  );
}

interface HoursSectionDraft { hours: HoursDraft; time_zone: string }

const readHours = (point: AdminPoint): HoursSectionDraft => ({
  hours: createHoursDraft(point.opening_hours, point.opening_hours_rules), time_zone: point.time_zone,
});
const hoursSectionPatch = (original: HoursSectionDraft, draft: HoursSectionDraft): object => ({
  ...hoursPatch(original.hours, draft.hours),
  ...(draft.time_zone.trim() === original.time_zone ? {} : { time_zone: draft.time_zone.trim() }),
});

function validateHours(patch: object, draft: HoursSectionDraft): Partial<Texts> {
  const problem = 'opening_hours_rules' in patch ? validateWeek(draft.hours.days) : '';
  return {
    ...(problem ? { hours: problem } : {}),
    ...('time_zone' in patch && !isTimeZone(String(patch.time_zone)) ? { time_zone: TIME_ZONE_PROBLEM } : {}),
  };
}

export function HoursSection(editor: EditorProps) {
  const section = useSection({ id: 'hours', editor, read: readHours, toPatch: hoursSectionPatch, validate: validateHours });
  return (
    <SectionForm form={section.form} title="Часы работы"
      description="Свободное время для записи перестроится по новым часам. Уже созданные записи не изменятся.">
      <OpeningHoursEditor original={section.original.hours} value={section.draft.hours} error={section.errors.hours} disabled={section.saving}
        onChange={(hours) => section.change({ hours })} />
      <Field label="Часовой пояс" hint="Например, Europe/Warsaw" error={section.errors.time_zone} className="sm:max-w-sm">
        <Input name="time_zone" value={section.draft.time_zone} disabled={section.saving} aria-invalid={section.errors.time_zone ? true : undefined}
          onChange={(event) => section.change({ time_zone: event.target.value })} />
      </Field>
    </SectionForm>
  );
}

interface StatusDraft { is_active: boolean; verification_status: string; booking_mode: string }

const readStatus = ({ is_active, verification_status, booking_mode }: AdminPoint): StatusDraft => ({ is_active, verification_status, booking_mode });
const statusPatch = (original: StatusDraft, draft: StatusDraft): object =>
  Object.fromEntries(Object.entries(draft).filter(([key, value]) => value !== original[key as keyof StatusDraft]));

export function StatusSection(editor: EditorProps) {
  const section = useSection({ id: 'status', editor, read: readStatus, toPatch: statusPatch });
  return (
    <SectionForm form={section.form} title="Показ, проверка и запись">
      <label className="flex min-h-11 cursor-pointer items-center gap-3 text-sm font-semibold">
        <input type="checkbox" role="switch" checked={section.draft.is_active} disabled={section.saving}
          onChange={(event) => section.change({ is_active: event.target.checked })} />
        Показывать в каталоге и поиске
      </label>
      {!section.draft.is_active && (
        <Alert tone="info">Для закрывшегося сервиса. Карточка пропадёт из каталога, новые записи станут невозможны. Владелец по-прежнему видит кабинет.</Alert>
      )}
      <div className="grid gap-5 sm:grid-cols-2">
        <Field label="Проверка">
          <Select name="verification_status" value={section.draft.verification_status} disabled={section.saving} options={options(VERIFICATION_STATUS_LABELS)}
            onValueChange={(verification_status) => section.change({ verification_status })} />
        </Field>
        <Field label="Онлайн-запись" hint="После ручного выбора режим сам не меняется">
          <Select name="booking_mode" value={section.draft.booking_mode} disabled={section.saving} options={options(BOOKING_MODE_LABELS)}
            onValueChange={(booking_mode) => section.change({ booking_mode })} />
        </Field>
      </div>
    </SectionForm>
  );
}
