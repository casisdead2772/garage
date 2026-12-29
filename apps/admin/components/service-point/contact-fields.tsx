import type { ProfileFieldsProps } from './main-fields';
import { Field, Input, PhoneInput } from '@/components/ui/field';
import { Select } from '@/components/ui/select';
import { appConfig } from '@/config/app';
import { PRICE_CATEGORY_LABELS } from '@/lib/auto-service-points';

export function ContactFields({ fields, errors, disabled, onChange }: ProfileFieldsProps) {
  return (
    <div className="grid gap-5 sm:grid-cols-2">
      <Field label="Телефон" hint={`Например, ${appConfig.regional.phoneExample}`} error={errors.phone}>
        <PhoneInput name="phone" value={fields.phone} disabled={disabled} aria-invalid={errors.phone ? true : undefined}
          onChange={(event) => onChange({ phone: event.target.value })} />
      </Field>
      <Field label="Сайт" error={errors.website}>
        <Input name="website" type="url" value={fields.website} maxLength={2048} placeholder="https://" disabled={disabled} aria-invalid={errors.website ? true : undefined}
          onChange={(event) => onChange({ website: event.target.value })} />
      </Field>
      <Field label="Ценовая категория">
        <Select name="price_category" value={fields.price_category} disabled={disabled}
          options={[{ value: '', label: 'Не указана' }, ...Object.entries(PRICE_CATEGORY_LABELS).map(([value, label]) => ({ value, label }))]}
          onValueChange={(price_category) => onChange({ price_category })} />
      </Field>
    </div>
  );
}
