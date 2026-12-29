"use client";

import { useMutation } from "@tanstack/react-query";
import { FilePlus2 } from "lucide-react";
import { useRouter } from "next/navigation";
import { useState, type FormEvent } from "react";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Dialog } from "@/components/ui/dialog";
import { Field, Input } from "@/components/ui/field";
import { appConfig } from "@/config/app";
import { errorText } from "@/lib/api-client";
import { fullPhone } from "@/lib/phone";
import { openReport } from "./api";
import { reportUrl } from "./report-button";

/** A report for a customer who came without a booking. */
export function WalkInReport({ pointId }: { pointId: string }) {
  const router = useRouter();
  const [open, setOpen] = useState(false);
  const [values, setValues] = useState({ customer_name: "", customer_phone: "", vehicle_description: "", vehicle_plate: "" });
  const mutation = useMutation({
    mutationFn: () => openReport(pointId, { ...values, customer_phone: fullPhone(values.customer_phone) }),
    onSuccess: (report) => router.push(reportUrl(pointId, report.id)),
  });
  const input = (name: keyof typeof values) => ({
    value: values[name],
    onChange: (event: { target: { value: string } }) => setValues((current) => ({ ...current, [name]: event.target.value })),
  });

  function submit(event: FormEvent) {
    event.preventDefault();
    mutation.mutate();
  }

  return (
    <>
      <Button variant="secondary" onClick={() => { mutation.reset(); setOpen(true); }}><FilePlus2 className="size-4" aria-hidden="true" />Отчёт без записи</Button>
      <Dialog open={open} onOpenChange={(next) => { if (!mutation.isPending) setOpen(next); }} title="Отчёт без записи" description="Клиент увидит отчёт на сайте по номеру телефона или по ссылке от вас.">
        <form className="grid gap-4" onSubmit={submit}>
          <Field label="Телефон клиента" hint="Необязательно: отчёт можно отправить ссылкой"><Input {...input("customer_phone")} type="tel" inputMode="tel" maxLength={32} placeholder={appConfig.regional.phoneExample} /></Field>
          <Field label="Имя клиента"><Input {...input("customer_name")} required maxLength={200} /></Field>
          <Field label="Автомобиль"><Input {...input("vehicle_description")} maxLength={500} placeholder="Skoda Octavia, 2018" /></Field>
          <Field label="Номер автомобиля"><Input {...input("vehicle_plate")} maxLength={32} /></Field>
          {mutation.isError && <Alert>{errorText(mutation.error)}</Alert>}
          <Button type="submit" loading={mutation.isPending || mutation.isSuccess}>Перейти к отчёту</Button>
        </form>
      </Dialog>
    </>
  );
}
