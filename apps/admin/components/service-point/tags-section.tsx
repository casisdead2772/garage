'use client';

import Link from 'next/link';
import { useMemo, useState, type FormEvent } from 'react';
import { toast } from 'sonner';
import { pointPath, SaveBar, SectionCard, useReportDirty, type ReportDirty } from './section';
import { RequestError } from '@/components/request-error';
import { Alert } from '@/components/ui/alert';
import { Button } from '@/components/ui/button';
import { MultiCombobox, type ComboboxOption } from '@/components/ui/combobox';
import { Field } from '@/components/ui/field';
import type { DictionaryTag, PointTag } from '@/lib/admin-point';
import { apiRequest } from '@/lib/api-client';

const GROUP_LABELS: Record<string, string> = {
  maintenance: 'Обслуживание',
  engine: 'Двигатель и трансмиссия',
  brakes: 'Тормоза',
  wheels: 'Колёса и подвеска',
  electrics: 'Электрика',
  body: 'Кузов',
  care: 'Мойка и уход',
};

type Kind = 'vehicle_make' | 'specialization';

const verifiedIds = (tags: PointTag[]) => tags.filter((item) => item.status === 'verified').map((item) => item.tag.id);

/** Tags switched off in the dictionary stay on the card and must keep their names. */
function toOptions(dictionary: DictionaryTag[], tags: PointTag[], kind: Kind): ComboboxOption[] {
  const known = new Set(dictionary.map((tag) => tag.id));
  return [
    ...dictionary.map((tag) => ({
      value: tag.id, label: tag.name_ru, keywords: tag.aliases,
      ...(kind === 'specialization' ? { group: GROUP_LABELS[tag.work_group ?? ''] ?? 'Другое' } : {}),
    })),
    ...tags.filter((item) => item.tag.kind === kind && !known.has(item.tag.id))
      .map((item) => ({ value: item.tag.id, label: item.tag.name_ru, group: 'Нет в справочнике', disabled: true })),
  ];
}

export function TagsSection({ pointId, initialTags, makes, works, onDirty }: {
  pointId: string;
  initialTags: PointTag[];
  makes: DictionaryTag[];
  works: DictionaryTag[];
  onDirty: ReportDirty;
}) {
  const [tags, setTags] = useState(initialTags);
  const [selected, setSelected] = useState(() => verifiedIds(initialTags));
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<unknown>(null);
  const makeOptions = useMemo(() => toOptions(makes, tags, 'vehicle_make'), [makes, tags]);
  const workOptions = useMemo(() => toOptions(works, tags, 'specialization'), [works, tags]);

  const saved = verifiedIds(tags);
  const add = selected.filter((id) => !saved.includes(id));
  const remove = saved.filter((id) => !selected.includes(id));
  const changed = add.length + remove.length > 0;
  const pending = tags.filter((item) => item.status === 'pending');
  useReportDirty('tags', changed, onDirty);

  async function save(event: FormEvent) {
    event.preventDefault();
    if (!changed || saving) return;
    setSaving(true);
    setError(null);
    try {
      const { items } = await apiRequest<{ items: PointTag[] }>(`${pointPath(pointId)}/tags`, {
        method: 'PATCH',
        body: { add, remove },
        messages: { 404: 'Марку или работу отключили в справочнике. Обновите страницу.' },
      });
      setTags(items);
      setSelected(verifiedIds(items));
      toast.success('Марки и работы сохранены');
    } catch (reason) {
      setError(reason);
    } finally {
      setSaving(false);
    }
  }

  function field(label: string, hint: string, options: ComboboxOption[], placeholder: string) {
    const own = new Set(options.map((option) => option.value));
    return (
      <Field label={label} hint={hint}>
        <MultiCombobox options={options} values={selected.filter((id) => own.has(id))} placeholder={placeholder} disabled={saving}
          onValuesChange={(values) => setSelected([...selected.filter((id) => !own.has(id)), ...values])} />
      </Field>
    );
  }

  return (
    <SectionCard id="tags" title="Марки и работы" description="Сразу видны в карточке и находятся в поиске, заявка не нужна.">
      <form className="grid gap-5" onSubmit={save}>
        {field('Марки автомобилей', 'Можно искать и по-другому: «бмв», «мерс»', makeOptions, 'Начните вводить марку')}
        {field('Работы', 'Например, «масло» или «развал»', workOptions, 'Начните вводить работу')}
        {pending.length > 0 && (
          <Alert tone="info" title="Сервис просит добавить" action={(
            <Button asChild variant="secondary" size="sm" className="min-h-11"><Link href="/tag-requests" prefetch={false}>Открыть заявки</Link></Button>
          )}>
            {pending.map((item) => item.tag.name_ru).join(', ')}. Если выбрать это здесь, заявка будет одобрена.
          </Alert>
        )}
        {error !== null && <RequestError error={error} />}
        <SaveBar changed={changed} saving={saving} text={`Не сохранено: добавить ${add.length}, убрать ${remove.length}`}
          onReset={() => { setSelected(saved); setError(null); }} />
      </form>
    </SectionCard>
  );
}
