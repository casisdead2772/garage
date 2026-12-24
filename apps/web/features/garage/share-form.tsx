"use client";

import { useState } from "react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Copy, ExternalLink } from "lucide-react";
import { toast } from "sonner";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Dialog } from "@/components/ui/dialog";
import { Field, Input } from "@/components/ui/field";
import { Select } from "@/components/ui/select";
import { apiRequest, errorText } from "@/lib/api-client";
import { formatDay, type GarageVehicleDetail, type HistoryShare, type HistoryShareFields } from "@/lib/garage";
import { useGarageSave, useHistoryShares } from "./api";

const FIELDS: Record<keyof HistoryShareFields, string> = {
  show_plate: "Госномер",
  show_vin: "VIN",
  show_prices: "Цены",
  show_notes: "Заметки к работам",
};
const fieldNames = Object.keys(FIELDS) as (keyof HistoryShareFields)[];
const HIDDEN: HistoryShareFields = { show_plate: false, show_vin: false, show_prices: false, show_notes: false };
const PERIODS = [["7", "7 дней"], ["30", "30 дней"], ["90", "90 дней"]].map(([value, label]) => ({ value, label }));

function describeShown(share: HistoryShareFields): string {
  const shown = fieldNames.filter((name) => share[name]).map((name) => FIELDS[name].toLowerCase().replace("vin", "VIN"));
  return shown.length === 0 ? "Личное скрыто" : `Видно: ${shown.join(", ")}`;
}

export function ShareForm({ vehicle, onClose }: { vehicle: GarageVehicleDetail; onClose: () => void }) {
  const [shown, setShown] = useState(HIDDEN);
  const [days, setDays] = useState("30");
  const [link, setLink] = useState("");
  const queryClient = useQueryClient();
  const shares = useHistoryShares(vehicle.id);
  const create = useGarageSave<HistoryShareFields & { expires_in_days: number }, HistoryShare>({
    path: `/api/garage/vehicles/${vehicle.id}/shares`,
    method: "POST",
    fallback: "Не удалось создать ссылку. Попробуйте ещё раз",
    messages: { 409: "Слишком много действующих ссылок. Сначала отключите лишние" },
    onSaved: (share) => setLink(`${window.location.origin}/garage/history/${share.token}`),
  });
  const revoke = useMutation({
    mutationFn: (id: string) => apiRequest<void>(`/api/garage/shares/${id}`, { method: "DELETE", fallback: "Не удалось отключить ссылку" }),
    onSuccess: () => { setLink(""); toast.success("Ссылка больше не работает"); },
    onError: (reason) => toast.error(errorText(reason)),
    onSettled: () => queryClient.invalidateQueries({ queryKey: ["garage", "shares", vehicle.id] }),
  });

  async function copy() {
    try {
      await navigator.clipboard.writeText(link);
      toast.success("Ссылка скопирована");
    } catch {
      toast.error("Не удалось скопировать. Выделите ссылку и скопируйте вручную");
    }
  }

  return (
    <Dialog
      open
      onOpenChange={(open) => { if (!open) onClose(); }}
      title="Поделиться историей"
      description={`${vehicle.make} ${vehicle.model}. Покупатель увидит работы, даты и пробег.`}
      footer={!link && <Button loading={create.isPending} onClick={() => create.mutate({ ...shown, expires_in_days: Number(days) })}>Создать ссылку</Button>}
    >
      <div className="grid gap-5">
        {link ? (
          <Alert tone="success" title="Ссылка готова. Скопируйте её сейчас: второй раз мы её не покажем">
            <Input className="mt-3 text-ink" value={link} readOnly aria-label="Ссылка на историю" onFocus={(event) => event.target.select()} />
            <div className="mt-3 flex flex-wrap gap-2">
              <Button size="sm" onClick={() => void copy()}><Copy className="size-4" aria-hidden="true" />Скопировать</Button>
              <Button asChild size="sm" variant="secondary"><a href={link} target="_blank" rel="noreferrer"><ExternalLink className="size-4" aria-hidden="true" />Открыть и сохранить в PDF</a></Button>
            </div>
          </Alert>
        ) : (
          <>
            <fieldset className="grid gap-1">
              <legend className="mb-2 text-sm font-semibold">Что ещё показать</legend>
              {fieldNames.map((name) => (
                <label className="flex min-h-11 cursor-pointer items-center justify-between gap-3 text-sm" key={name}>
                  {FIELDS[name]}
                  <input type="checkbox" role="switch" checked={shown[name]} onChange={(event) => setShown((current) => ({ ...current, [name]: event.target.checked }))} />
                </label>
              ))}
            </fieldset>
            <Field label="Сколько работает ссылка"><Select value={days} options={PERIODS} onValueChange={setDays} /></Field>
            {create.error && <Alert>{errorText(create.error)}</Alert>}
          </>
        )}
        {shares.error && <Alert>{errorText(shares.error)}</Alert>}
        {shares.data && shares.data.items.length > 0 && (
          <section aria-labelledby="active-shares">
            <h3 className="text-sm font-semibold" id="active-shares">Действующие ссылки</h3>
            <ul className="mt-1 divide-y divide-line">
              {shares.data.items.map((share) => (
                <li className="flex items-center justify-between gap-3 py-3" key={share.id}>
                  <div className="min-w-0 text-sm leading-6"><p>До {formatDay(share.expires_at)}</p><p className="text-xs text-muted">{describeShown(share)}</p></div>
                  <Button size="sm" variant="danger" disabled={revoke.isPending} onClick={() => revoke.mutate(share.id)} aria-label={`Отключить ссылку до ${formatDay(share.expires_at)}`}>Отключить</Button>
                </li>
              ))}
            </ul>
          </section>
        )}
      </div>
    </Dialog>
  );
}
