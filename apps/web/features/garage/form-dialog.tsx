"use client";

import { useId, useState, type FormEvent, type ReactNode } from "react";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Dialog } from "@/components/ui/dialog";
import { ApiError, errorText } from "@/lib/api-client";

/** Dialog with a form. Asks before dropping unsaved input and keeps it when saving fails. */
export function FormDialog({ title, description, wide = false, dirty, saving, error, submitLabel, onSubmit, onDelete, deleting = false, onClose, children }: {
  title: string;
  description?: string;
  wide?: boolean;
  dirty: boolean;
  saving: boolean;
  /** A validation text or a failed request. */
  error: unknown;
  submitLabel: string;
  onSubmit: () => void;
  /** Shows "Удалить". It needs no confirmation, because every deletion can be undone. */
  onDelete?: () => void;
  deleting?: boolean;
  onClose: () => void;
  children: ReactNode;
}) {
  const formId = useId();
  const [confirming, setConfirming] = useState(false);

  function requestClose() {
    if (saving) return;
    if (dirty) setConfirming(true);
    else onClose();
  }

  function submit(event: FormEvent) {
    event.preventDefault();
    if (saving) return;
    setConfirming(false);
    onSubmit();
  }

  const signedOut = error instanceof ApiError && error.status === 401;

  return (
    <Dialog
      open
      onOpenChange={(open) => { if (!open) requestClose(); }}
      title={title}
      description={description}
      className={wide ? "sm:max-w-3xl" : undefined}
      footer={confirming ? (
        <div className="flex w-full flex-col gap-3 sm:flex-row sm:items-center sm:justify-between" role="group" aria-labelledby={`${formId}-unsaved`}>
          <p className="text-sm font-semibold" id={`${formId}-unsaved`} role="alert">Закрыть без сохранения? Введённые данные пропадут.</p>
          <div className="flex shrink-0 flex-col gap-2 sm:flex-row">
            <Button variant="secondary" onClick={() => setConfirming(false)} autoFocus>Продолжить ввод</Button>
            <Button variant="danger" onClick={onClose}>Закрыть</Button>
          </div>
        </div>
      ) : (
        <div className="flex w-full flex-col-reverse gap-3 sm:flex-row sm:justify-end">
          {onDelete && <Button className="sm:mr-auto" variant="danger" onClick={onDelete} loading={deleting} disabled={saving}>Удалить</Button>}
          <Button variant="secondary" onClick={requestClose} disabled={saving}>Отмена</Button>
          <Button type="submit" form={formId} loading={saving}>{saving ? "Сохраняем…" : submitLabel}</Button>
        </div>
      )}
    >
      <form className="grid gap-5" id={formId} onSubmit={submit}>
        {children}
        {Boolean(error) && (
          <Alert action={signedOut && <a className="font-semibold underline underline-offset-4" href="/login?next=%2Fgarage" target="_blank" rel="noreferrer">Войти в новой вкладке</a>}>
            {typeof error === "string" ? error : errorText(error)}
            {signedOut && ". Введённые данные останутся здесь."}
          </Alert>
        )}
      </form>
    </Dialog>
  );
}
