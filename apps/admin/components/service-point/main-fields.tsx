import { Field, Input, Textarea } from '@/components/ui/field';
import { Select } from '@/components/ui/select';
import { CATEGORY_LABELS } from '@/lib/auto-service-points';
import type { FieldErrors, ProfileFields } from '@/lib/service-point-draft';

export interface ProfileFieldsProps {
  fields: ProfileFields;
  errors: FieldErrors;
  disabled: boolean;
  onChange: (changes: Partial<ProfileFields>) => void;
}

export function MainFields({ fields, errors, disabled, onChange }: ProfileFieldsProps) {
  return (
    <div className="grid gap-5 sm:grid-cols-2">
      <Field label="Название в источнике *" error={errors.name}>
        <Input name="name" value={fields.name} maxLength={300} disabled={disabled} aria-required aria-invalid={errors.name ? true : undefined}
          onChange={(event) => onChange({ name: event.target.value })} />
      </Field>
      <Field label="Название на русском" hint="Если заполнено, показывается вместо названия из источника">
        <Input name="name_ru" value={fields.name_ru} maxLength={300} disabled={disabled}
          onChange={(event) => onChange({ name_ru: event.target.value })} />
      </Field>
      <Field label="Категория *">
        <Select name="category" value={fields.category} disabled={disabled}
          options={Object.entries(CATEGORY_LABELS).map(([value, label]) => ({ value, label }))}
          onValueChange={(category) => onChange({ category })} />
      </Field>
      <Field label="Бренд">
        <Input name="brand" value={fields.brand} disabled={disabled}
          onChange={(event) => onChange({ brand: event.target.value })} />
      </Field>
      <Field label="Описание" className="sm:col-span-2">
        <Textarea name="description" value={fields.description} rows={5} maxLength={5000} disabled={disabled}
          onChange={(event) => onChange({ description: event.target.value })} />
      </Field>
    </div>
  );
}
