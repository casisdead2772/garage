"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Card, SectionHeader } from "@/components/ui/card";
import { Field } from "@/components/ui/field";
import { Skeleton } from "@/components/ui/states";
import { TimeInput } from "@/components/ui/time-input";
import { errorText } from "@/lib/api-client";
import { fetchPreferences, notificationKeys, savePreferences, type Preferences } from "./api";
import { SwitchRow } from "./switch-row";

function QuietTimes({ saved, saving, onSave }: { saved: Preferences; saving: boolean; onSave: (from: string, to: string) => void }) {
  const [from, setFrom] = useState(saved.quiet_from);
  const [to, setTo] = useState(saved.quiet_to);
  const same = from !== "" && from === to;
  const changed = from !== saved.quiet_from || to !== saved.quiet_to;
  return (
    <form className="flex flex-wrap items-end gap-3 pb-2" onSubmit={(event) => { event.preventDefault(); onSave(from, to); }}>
      <Field className="w-32" label="С"><TimeInput value={from} onValueChange={setFrom} aria-invalid={same || undefined} /></Field>
      <Field className="w-32" label="До"><TimeInput value={to} onValueChange={setTo} aria-invalid={same || undefined} /></Field>
      {changed && <Button type="submit" loading={saving} disabled={!from || !to || same}>Сохранить</Button>}
      {same && <p className="w-full text-xs font-medium text-danger" role="alert">Начало и конец должны отличаться</p>}
    </form>
  );
}

/** Settings of the person: they apply to visits as a driver and to work in a service. */
export function PersonalSettings() {
  const client = useQueryClient();
  const query = useQuery({ queryKey: notificationKeys.preferences, queryFn: fetchPreferences });
  const save = useMutation({
    mutationFn: savePreferences,
    onSuccess: (saved) => {
      client.setQueryData(notificationKeys.preferences, saved);
      toast.success("Настройки сохранены");
    },
    onError: (reason) => toast.error(errorText(reason)),
  });
  const saved = query.data;
  // The switch follows the finger at once and returns if saving fails.
  const shown = save.isPending ? save.variables : saved;

  return (
    <Card>
      <SectionHeader title="Настройки" description="На сайте уведомления видны всегда. SMS приходят на номер, с которым вы входите." />
      {query.isPending && <Skeleton className="mt-5 h-40" />}
      {query.isError && <Alert className="mt-5" action={<Button size="sm" variant="secondary" className="min-h-11" onClick={() => void query.refetch()}>Повторить</Button>}>{errorText(query.error)}</Alert>}
      {saved && shown && (
        <div className="mt-4 grid divide-y divide-line">
          <SwitchRow label="SMS о важных изменениях" hint="Сервис подтвердил, отклонил, отменил запись или предложил другое время" checked={shown.sms_changes} disabled={save.isPending} onChange={(value) => save.mutate({ ...saved, sms_changes: value })} />
          <SwitchRow label="SMS с напоминанием о визите" hint="За день и за 2 часа" checked={shown.sms_reminders} disabled={save.isPending} onChange={(value) => save.mutate({ ...saved, sms_reminders: value })} />
          <div>
            <SwitchRow label="Тихие часы" hint="SMS и Telegram подождут до утра. Срочное о скором визите придёт сразу." checked={shown.quiet_enabled} disabled={save.isPending} onChange={(value) => save.mutate({ ...saved, quiet_enabled: value })} />
            {shown.quiet_enabled && (
              <QuietTimes key={`${saved.quiet_from}-${saved.quiet_to}`} saved={saved} saving={save.isPending} onSave={(from, to) => save.mutate({ ...saved, quiet_from: from, quiet_to: to })} />
            )}
          </div>
        </div>
      )}
    </Card>
  );
}
