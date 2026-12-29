'use client';

import { Check, X } from 'lucide-react';
import { useRouter } from 'next/navigation';
import { useRef, useState } from 'react';
import { RequestError } from '@/components/request-error';
import { Button } from '@/components/ui/button';
import { ConfirmDialog } from '@/components/ui/confirm-dialog';
import { Field, Textarea } from '@/components/ui/field';

export type Decision = 'approve' | 'reject';

export function ModerationDecision({ approveLabel, approveDisabled = false, approveConfirm, reasonRequired, reasonHint = 'Укажите причину, её увидит владелец сервиса', reasonTemplates, onDecide }: {
  approveLabel: string;
  approveDisabled?: boolean;
  /** Asks before approving. */
  approveConfirm?: { title: string; description: string };
  reasonRequired: boolean;
  /** Shown when a required reason is missing. */
  reasonHint?: string;
  reasonTemplates: readonly string[];
  /** Sends the decision; a rejected promise is shown next to the buttons. */
  onDecide: (decision: Decision, reason: string) => Promise<void>;
}) {
  const router = useRouter();
  const panelRef = useRef<HTMLDivElement>(null);
  const [rejecting, setRejecting] = useState(false);
  const [reason, setReason] = useState('');
  const [reasonError, setReasonError] = useState('');
  const [sending, setSending] = useState<Decision | null>(null);
  const [error, setError] = useState<unknown>(null);

  async function decide(decision: Decision) {
    const text = decision === 'reject' ? reason.trim() : '';
    if (decision === 'reject' && reasonRequired && !text) {
      setReasonError(reasonHint);
      return;
    }
    setSending(decision);
    setError(null);
    try {
      await onDecide(decision, text);
    } catch (failure) {
      setError(failure);
      setSending(null);
      // The pressed button was disabled while sending and has lost focus.
      panelRef.current?.focus();
    }
  }

  const approveButton = (
    <Button
      loading={sending === 'approve'}
      disabled={approveDisabled || sending !== null}
      onClick={approveConfirm ? undefined : () => decide('approve')}
    >
      {sending !== 'approve' && <Check className="size-4" aria-hidden="true" />}
      {approveLabel}
    </Button>
  );

  return (
    <div ref={panelRef} tabIndex={-1} className="mt-5 grid gap-4 border-t border-line pt-5 outline-none">
      {error !== null && (
        <RequestError
          error={error}
          conflictAction={<Button variant="secondary" size="sm" className="min-h-11" onClick={() => router.refresh()}>Обновить очередь</Button>}
        />
      )}
      {rejecting ? (
        <form
          className="grid gap-4"
          onSubmit={(event) => {
            event.preventDefault();
            void decide('reject');
          }}
        >
          <div className="flex flex-wrap gap-2" role="group" aria-label="Шаблоны причины">
            {reasonTemplates.map((template) => (
              <Button key={template} variant="soft" size="sm" className="min-h-11 text-left" disabled={sending !== null}
                onClick={() => { setReason(template); setReasonError(''); }}>
                {template}
              </Button>
            ))}
          </div>
          <Field label={reasonRequired ? 'Причина отклонения' : 'Причина отклонения (необязательно)'} error={reasonError}>
            <Textarea
              value={reason}
              onChange={(event) => { setReason(event.target.value); setReasonError(''); }}
              maxLength={2000}
              rows={3}
              autoFocus
              aria-invalid={reasonError ? true : undefined}
              disabled={sending !== null}
            />
          </Field>
          <div className="flex flex-wrap gap-3">
            <Button type="submit" variant="danger" loading={sending === 'reject'}>Отклонить заявку</Button>
            <Button variant="ghost" disabled={sending !== null} onClick={() => { setRejecting(false); setReasonError(''); panelRef.current?.focus(); }}>
              Отмена
            </Button>
          </div>
        </form>
      ) : (
        <div className="flex flex-wrap gap-3">
          {approveConfirm ? (
            <ConfirmDialog
              trigger={approveButton}
              title={approveConfirm.title}
              description={approveConfirm.description}
              confirmLabel={approveLabel}
              onConfirm={() => void decide('approve')}
            />
          ) : approveButton}
          <Button variant="secondary" disabled={sending !== null} onClick={() => setRejecting(true)}>
            <X className="size-4" aria-hidden="true" />
            Отклонить
          </Button>
        </div>
      )}
    </div>
  );
}
