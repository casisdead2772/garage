'use client';

import { useEffect, useMemo, useRef, useState, type FormEvent, type ReactNode, type RefObject } from 'react';
import { toast } from 'sonner';
import { RequestError } from '@/components/request-error';
import { Button } from '@/components/ui/button';
import { Card, SectionHeader } from '@/components/ui/card';
import { fromResponse, type AdminPoint, type AdminPointResponse } from '@/lib/admin-point';
import { ApiError, apiRequest } from '@/lib/api-client';

export type ReportDirty = (section: string, dirty: boolean) => void;

export interface EditorProps {
  /** The last state confirmed by the API. Its updated_at goes with every change. */
  point: AdminPoint;
  onSaved: (point: AdminPoint) => void;
  onDirty: ReportDirty;
}

export const CARD_CONFLICT = 'Карточку изменили в другом окне. Скопируйте свои правки и обновите страницу.';

export function pointPath(id: string): string {
  return `/api/services/${encodeURIComponent(id)}`;
}

export function useReportDirty(section: string, dirty: boolean, report: ReportDirty) {
  useEffect(() => {
    report(section, dirty);
    return () => report(section, false);
  }, [dirty, report, section]);
}

export function ReloadButton() {
  return <Button variant="secondary" size="sm" className="min-h-11" onClick={() => window.location.reload()}>Обновить без сохранения правок</Button>;
}

type Errors = Partial<Record<string, string>>;

interface SectionFormProps {
  id: string;
  formRef: RefObject<HTMLFormElement | null>;
  changed: boolean;
  saving: boolean;
  error: unknown;
  onSubmit: (event: FormEvent) => void;
  onReset: () => void;
}

/**
 * One independently saved part of the card. `read`, `toPatch` and `validate` must be module-level functions.
 * The draft survives saving of other parts, and only changed values are sent.
 */
export function useSection<D extends object>({ id, editor, read, toPatch, validate }: {
  id: string;
  editor: EditorProps;
  read: (point: AdminPoint) => D;
  toPatch: (original: D, draft: D) => object;
  validate?: (patch: object, draft: D) => Errors;
}) {
  const { point, onSaved, onDirty } = editor;
  const formRef = useRef<HTMLFormElement>(null);
  const original = useMemo(() => read(point), [point, read]);
  const [draft, setDraft] = useState(original);
  const [errors, setErrors] = useState<Errors>({});
  const [error, setError] = useState<unknown>(null);
  const [saving, setSaving] = useState(false);
  const patch = toPatch(original, draft);
  const changed = Object.keys(patch).length > 0;
  useReportDirty(id, changed, onDirty);

  function change(changes: Partial<D>) {
    setDraft((current) => ({ ...current, ...changes }));
    setErrors((current) => Object.fromEntries(Object.entries(current).filter(([field]) => !(field in changes))));
  }

  async function save(event: FormEvent) {
    event.preventDefault();
    if (!changed || saving) return;
    const problems = validate?.(patch, draft) ?? {};
    setErrors(problems);
    setError(null);
    const [first] = Object.keys(problems);
    if (first) {
      formRef.current?.querySelector<HTMLElement>(`[name="${first}"]`)?.focus();
      return;
    }
    setSaving(true);
    try {
      const saved = fromResponse(await apiRequest<AdminPointResponse>(pointPath(point.id), {
        method: 'PATCH',
        body: { updated_at: point.updated_at, ...patch },
        messages: { 409: CARD_CONFLICT },
      }));
      setDraft(read(saved));
      onSaved(saved);
      toast.success('Изменения сохранены');
    } catch (reason) {
      setError(reason);
    } finally {
      setSaving(false);
    }
  }

  function reset() {
    setDraft(original);
    setErrors({});
    setError(null);
  }

  const form: SectionFormProps = { id, formRef, changed, saving, error, onSubmit: save, onReset: reset };
  return { draft, original, errors, saving, change, form };
}

export function SectionForm({ form, title, description, children }: {
  form: SectionFormProps;
  title: string;
  description?: ReactNode;
  children: ReactNode;
}) {
  const { id, formRef, changed, saving, error, onSubmit, onReset } = form;
  const conflict = error instanceof ApiError && error.status === 409;
  return (
    <SectionCard id={id} title={title} description={description}>
      <form ref={formRef} className="grid gap-5" noValidate onSubmit={onSubmit}>
        {children}
        {error !== null && <RequestError error={error} conflictAction={<ReloadButton />} />}
        <SaveBar changed={changed} saving={saving} blocked={conflict} onReset={onReset} />
      </form>
    </SectionCard>
  );
}

export function SaveBar({ changed, saving, blocked = false, text = 'Есть несохранённые изменения', onReset }: {
  changed: boolean;
  saving: boolean;
  blocked?: boolean;
  text?: string;
  onReset: () => void;
}) {
  return (
    <div className="flex flex-wrap items-center justify-end gap-3">
      <p className="min-w-0 flex-1 basis-40 text-sm text-muted" role="status">{changed ? text : ''}</p>
      {changed && <Button variant="ghost" disabled={saving} onClick={onReset}>Отменить</Button>}
      <Button type="submit" loading={saving} disabled={!changed || blocked}>Сохранить</Button>
    </div>
  );
}

export function SectionCard({ id, title, description, action, children }: {
  id: string;
  title: string;
  description?: ReactNode;
  action?: ReactNode;
  children: ReactNode;
}) {
  return (
    <Card id={id} aria-label={title} className="min-w-0 scroll-mt-20">
      <SectionHeader title={title} description={description} action={action} className="mb-5" />
      {children}
    </Card>
  );
}
