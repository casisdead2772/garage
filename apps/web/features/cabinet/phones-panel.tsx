"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Trash2 } from "lucide-react";
import { useState, type FormEvent } from "react";
import { Alert } from "@/components/ui/alert";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { SectionHeader } from "@/components/ui/card";
import { ConfirmDialog } from "@/components/ui/confirm-dialog";
import { Field, Input, PhoneInput } from "@/components/ui/field";
import { appConfig } from "@/config/app";
import { errorText } from "@/lib/api-client";
import { fullPhone } from "@/lib/phone";
import { pointPath, useCabinetRequest } from "./api";

type PhoneList = { items: { id: string; phone: string; label: string; is_primary: boolean }[] };

export function PhonesPanel({ pointId, publicPhone }: { pointId: string; publicPhone: string | null }) {
  const client = useQueryClient();
  const request = useCabinetRequest();
  const path = `${pointPath(pointId)}/phones`;
  // The public number is edited in the contacts form and changes this list too.
  const key = ["cabinet", "phones", pointId, publicPhone];
  const phones = useQuery({ queryKey: key, queryFn: () => request<PhoneList>(path) });
  const [phone, setPhone] = useState("");
  const [label, setLabel] = useState("");

  const change = useMutation({
    mutationFn: (action: { remove: string } | { add: { phone: string; label: string } }) => "remove" in action
      ? request<PhoneList>(`${path}/${action.remove}`, { method: "DELETE" })
      : request<PhoneList>(path, {
        method: "POST",
        body: action.add,
        messages: { 400: `Введите номер в международном формате, например ${appConfig.regional.phoneExample}`, 409: "Этот номер уже есть или номеров слишком много" },
      }),
    onSuccess: (list, action) => {
      client.setQueryData(key, list);
      if ("add" in action) {
        setPhone("");
        setLabel("");
      }
    },
  });

  function submit(event: FormEvent) {
    event.preventDefault();
    change.mutate({ add: { phone: fullPhone(phone), label: label.trim() } });
  }

  return (
    <section className="grid gap-5">
      <SectionHeader title="Другие телефоны" description="Например, приёмка или бухгалтерия. Основной номер меняется в контактах выше." />
      {phones.isError && <Alert>{errorText(phones.error)}</Alert>}
      <ul className="grid gap-2">
        {phones.data?.items.map((item) => (
          <li className="flex min-h-14 flex-wrap items-center gap-x-3 gap-y-1 rounded-xl border border-line px-4 py-2" key={item.id}>
            <span className="font-semibold">{item.phone}</span>
            {item.label && <span className="min-w-0 break-words text-sm text-muted">{item.label}</span>}
            {item.is_primary ? <Badge className="ml-auto">Основной</Badge> : (
              <ConfirmDialog
                trigger={<Button className="ml-auto" variant="ghost" size="icon" aria-label={`Удалить номер ${item.phone}`} disabled={change.isPending}><Trash2 className="size-4" aria-hidden="true" /></Button>}
                title="Удалить номер?"
                description={item.phone}
                confirmLabel="Удалить"
                destructive
                onConfirm={() => change.mutate({ remove: item.id })}
              />
            )}
          </li>
        ))}
      </ul>
      <form className="grid items-end gap-3 sm:grid-cols-[1fr_1fr_auto]" onSubmit={submit}>
        <Field label="Номер"><PhoneInput value={phone} onChange={(event) => setPhone(event.target.value)} placeholder={appConfig.regional.phoneExample} required /></Field>
        <Field label="Подпись"><Input value={label} onChange={(event) => setLabel(event.target.value)} placeholder="Приёмка" maxLength={60} /></Field>
        <Button type="submit" variant="secondary" loading={change.isPending}>Добавить</Button>
      </form>
      {change.isError && <Alert>{errorText(change.error)}</Alert>}
    </section>
  );
}
