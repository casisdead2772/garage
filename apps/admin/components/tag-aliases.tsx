'use client';

import { SearchX, X } from 'lucide-react';
import { useState, type FormEvent } from 'react';
import { toast } from 'sonner';
import { Button } from '@/components/ui/button';
import { Card } from '@/components/ui/card';
import { Field, Input } from '@/components/ui/field';
import { EmptyState } from '@/components/ui/states';
import { apiRequest, errorText } from '@/lib/api-client';
import type { AliasTag, TagAlias } from '@/lib/tag-aliases';

const MAX_ALIAS_LENGTH = 80;

function TagCard({ tag, onChange }: { tag: AliasTag; onChange: (aliases: TagAlias[]) => void }) {
  const [text, setText] = useState('');
  const [error, setError] = useState('');
  const [busy, setBusy] = useState<string | null>(null);
  const path = `/api/tags/${encodeURIComponent(tag.id)}/aliases`;

  async function add(event: FormEvent) {
    event.preventDefault();
    if (!text.trim()) return setError('Введите слово');
    setBusy('new');
    setError('');
    try {
      const alias = await apiRequest<TagAlias>(path, {
        method: 'POST',
        body: { alias: text.trim(), locale: 'ru' },
        messages: { 400: 'Нужны буквы или цифры, не длиннее 80 знаков', 409: 'Такое слово здесь уже есть' },
      });
      onChange([...tag.aliases, alias]);
      setText('');
    } catch (reason) {
      setError(errorText(reason));
    } finally {
      setBusy(null);
    }
  }

  async function remove(alias: TagAlias) {
    setBusy(alias.id);
    try {
      await apiRequest(`${path}/${encodeURIComponent(alias.id)}`, { method: 'DELETE' });
      onChange(tag.aliases.filter((item) => item.id !== alias.id));
      toast.success(`Удалено: ${alias.alias}`);
    } catch (reason) {
      toast.error(errorText(reason));
    } finally {
      setBusy(null);
    }
  }

  return (
    <Card>
      <h2 className="break-words text-lg font-bold tracking-[-0.02em]">{tag.name_ru}</h2>
      {tag.aliases.length > 0 && (
        <ul className="mt-3 flex flex-wrap gap-2" aria-label={`Слова: ${tag.name_ru}`}>
          {tag.aliases.map((alias) => (
            <li className="flex max-w-full items-center rounded-full bg-canvas pl-4 text-sm" key={alias.id}>
              <span className="min-w-0 break-words">{alias.alias}</span>
              <Button variant="ghost" size="icon" className="rounded-full" aria-label={`Удалить слово ${alias.alias}`} loading={busy === alias.id} disabled={busy !== null} onClick={() => remove(alias)}>
                {busy !== alias.id && <X className="size-4" aria-hidden="true" />}
              </Button>
            </li>
          ))}
        </ul>
      )}
      <form className="mt-4 flex flex-wrap items-start gap-2" onSubmit={add} noValidate>
        <div className="min-w-0 flex-1 basis-52">
          <Input
            aria-label={`Новое слово: ${tag.name_ru}`}
            aria-invalid={error ? true : undefined}
            placeholder="Новое слово"
            maxLength={MAX_ALIAS_LENGTH}
            value={text}
            onChange={(event) => {
              setText(event.target.value);
              setError('');
            }}
          />
          {error && <p className="mt-2 text-xs font-medium leading-5 text-danger" role="alert">{error}</p>}
        </div>
        <Button type="submit" variant="secondary" loading={busy === 'new'} disabled={busy !== null}>Добавить</Button>
      </form>
    </Card>
  );
}

export function TagAliases({ tags: loaded }: { tags: AliasTag[] }) {
  const [tags, setTags] = useState(loaded);
  const [search, setSearch] = useState('');
  const needle = search.trim().toLocaleLowerCase('ru');
  const visible = tags.filter((tag) => [tag.name_ru, ...tag.aliases.map((item) => item.alias)].some((text) => text.toLocaleLowerCase('ru').includes(needle)));

  return (
    <div className="grid gap-4">
      <Field label="Найти" className="max-w-md">
        <Input type="search" value={search} onChange={(event) => setSearch(event.target.value)} />
      </Field>
      {visible.length === 0 && <EmptyState icon={<SearchX className="size-6" />} title="Ничего не нашлось" />}
      <ul className="grid items-start gap-4 lg:grid-cols-2">
        {visible.map((tag) => (
          <li key={tag.id}>
            <TagCard tag={tag} onChange={(aliases) => setTags((current) => current.map((item) => item.id === tag.id ? { ...item, aliases } : item))} />
          </li>
        ))}
      </ul>
    </div>
  );
}
