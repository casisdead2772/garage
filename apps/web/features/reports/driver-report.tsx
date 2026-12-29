"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { ArrowLeft, BellPlus, CarFront, Check } from "lucide-react";
import Link from "next/link";
import { useState } from "react";
import { Alert } from "@/components/ui/alert";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, SectionHeader } from "@/components/ui/card";
import { Field } from "@/components/ui/field";
import { Select } from "@/components/ui/select";
import { Skeleton } from "@/components/ui/states";
import { appConfig } from "@/config/app";
import { useGarageSave, useVehicles } from "@/features/garage/api";
import { errorText } from "@/lib/api-client";
import { addMonths, formatDate, formatMoney, formatOdometer, type MaintenanceReminder, type MaintenanceReminderInput } from "@/lib/garage";
import { isInGarage, reportTitle, type AcceptedReport, type DriverReport, type ReportItem } from "@/lib/reports";
import { acceptReport, fetchMyReport, myPhotoUrl, reportKeys, type ReminderChoice } from "./api";
import { PhotoList } from "./photo-list";

export function DriverReportPage({ reportId }: { reportId: string }) {
  const query = useQuery({ queryKey: reportKeys.myDetail(reportId), queryFn: () => fetchMyReport(reportId), gcTime: 0 });
  return (
    <div className="grid min-w-0 gap-5">
      <p><Link className="inline-flex min-h-11 items-center gap-2 text-sm font-semibold text-brand underline-offset-4 hover:underline" href="/bookings"><ArrowLeft className="size-4" aria-hidden="true" />Мои записи</Link></p>
      {query.isPending && <div className="grid gap-4" role="status" aria-label="Загружаем отчёт"><Skeleton className="h-10 w-1/2" /><Skeleton className="h-72" /></div>}
      {query.isError && <Alert title="Не удалось открыть отчёт" action={<Button size="sm" variant="secondary" loading={query.isFetching} onClick={() => void query.refetch()}>Повторить</Button>}>{errorText(query.error)}</Alert>}
      {query.data && (
        <>
          <SectionHeader as="h1" title={query.data.service_point_name} description={reportTitle(query.data)} />
          <ReportFacts report={query.data} />
          <AddToGarage report={query.data} key={query.data.version} />
        </>
      )}
    </div>
  );
}

function ReportFacts({ report }: { report: DriverReport }) {
  const labor = report.items.filter((item) => item.kind === "labor");
  const parts = report.items.filter((item) => item.kind === "part");
  return (
    <Card>
      <p className="break-words text-sm leading-6 text-muted">
        {[report.vehicle_description, report.vehicle_plate].filter(Boolean).join(", ") || "Автомобиль не указан"}
        <span className="block">{report.odometer_km === null ? "Пробег не указан" : `Пробег: ${formatOdometer(report.odometer_km)}`}</span>
      </p>
      <Lines title="Работы" items={labor} currency={report.currency} />
      <Lines title="Запчасти" items={parts} currency={report.currency} />
      <p className="mt-5 flex justify-between gap-4 border-t border-line pt-4 text-lg font-bold"><span>Итого</span><span>{formatMoney(report.total_minor, report.currency)}</span></p>
      {report.recommendations && <div className="mt-5 rounded-xl bg-canvas p-4"><h2 className="text-sm font-bold">Рекомендации</h2><p className="mt-1 whitespace-pre-wrap break-words text-sm leading-6">{report.recommendations}</p></div>}
      {report.photos.length > 0 && <div className="mt-5"><h2 className="mb-3 text-sm font-bold">Фото</h2><PhotoList photos={report.photos} url={myPhotoUrl(report.id)} /></div>}
    </Card>
  );
}

export function Lines({ title, items, currency }: { title: string; items: ReportItem[]; currency: string }) {
  if (items.length === 0) return null;
  return (
    <div className="mt-5">
      <h2 className="text-sm font-bold">{title}</h2>
      <ul className="mt-2 divide-y divide-line">
        {items.map((item) => (
          <li className="flex items-start justify-between gap-4 py-2 text-sm leading-6" key={item.id}>
            <span className="min-w-0 break-words">{item.title}{item.quantity !== 1 && <span className="text-muted"> · {item.quantity.toLocaleString(appConfig.regional.locale)} {item.unit} × {formatMoney(item.unit_price_minor, currency)}</span>}</span>
            <span className="shrink-0 font-semibold">{formatMoney(item.total_minor, currency)}</span>
          </li>
        ))}
      </ul>
    </div>
  );
}

function AddToGarage({ report }: { report: DriverReport }) {
  const queryClient = useQueryClient();
  const vehicles = useVehicles();
  const cars = vehicles.data?.items ?? [];
  const [chosen, setChosen] = useState("");
  const [choices, setChoices] = useState<ReminderChoice[]>([]);
  const [result, setResult] = useState<AcceptedReport | null>(null);
  // The record stays with its car; a new one goes to the car of the booking first.
  const suggested = [report.garage_vehicle_id, cars.length === 1 ? cars[0].id : null].find((id) => cars.some((car) => car.id === id)) ?? "";
  const vehicleId = report.garage?.vehicle_id ?? (chosen || suggested);

  const accept = useMutation({
    mutationFn: (reminders: ReminderChoice[]) => acceptReport(report.id, { version: report.version, vehicle_id: vehicleId, reminders }),
    onSuccess: async (accepted, reminders) => {
      setChoices(reminders);
      setResult(accepted);
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: reportKeys.mine }),
        queryClient.invalidateQueries({ queryKey: ["garage"] }),
      ]);
    },
  });

  if (result) {
    return (
      <Card>
        <SectionHeader title="Запись в гараже" icon={<Check className="size-5" />} />
        <div className="mt-4 grid gap-4">
          {result.moved.length > 0 && (
            <div>
              <h3 className="text-sm font-bold">Напоминания передвинуты</h3>
              <ul className="mt-2 grid gap-2">
                {result.moved.map((reminder) => (
                  <li className="rounded-xl bg-canvas p-3 text-sm leading-6" key={reminder.id}>
                    <strong>{reminder.title}</strong>
                    <span className="block text-muted">{nextDue(reminder)}</span>
                    {reminder.needs_odometer && <span className="block text-warning">В отчёте нет пробега, поэтому срок по километрам остался прежним.</span>}
                  </li>
                ))}
              </ul>
            </div>
          )}
          {result.unmatched.map((work) => work.candidates.length > 0 ? (
            <ChooseReminder work={work} pending={accept.isPending} onChoose={(reminderId) => accept.mutate([...choices.filter((choice) => choice.item_id !== work.item_id), { item_id: work.item_id, reminder_id: reminderId }])} key={work.item_id} />
          ) : <NewReminder work={work} report={report} vehicleId={result.vehicle_id} key={work.item_id} />)}
          {accept.isError && <Alert>{errorText(accept.error)}</Alert>}
          <Button asChild className="w-full sm:w-fit"><Link href={`/garage?vehicle=${result.vehicle_id}`}><CarFront className="size-4" aria-hidden="true" />Открыть гараж</Link></Button>
        </div>
      </Card>
    );
  }

  if (isInGarage(report)) {
    return <Alert tone="success" title="Отчёт уже в гараже" action={<Button asChild size="sm" variant="secondary"><Link href="/garage">Открыть гараж</Link></Button>} />;
  }
  const isUpdate = report.garage !== null && !report.garage.is_deleted;
  return (
    <Card>
      <SectionHeader
        title={isUpdate ? "Запись в гараже отличается от отчёта" : "Добавьте отчёт в гараж"}
        description={isUpdate
          ? report.garage?.accepted_version === null ? "Вы изменили её. Данные сервиса заменят ваши." : "Сервис исправил отчёт. Проверьте изменения и обновите запись."
          : "Работы попадут в историю машины, а напоминания передвинутся сами."}
      />
      <div className="mt-4 grid gap-4">
        {vehicles.isPending && <Skeleton className="h-12" />}
        {vehicles.isError && <Alert action={<Button size="sm" variant="secondary" onClick={() => void vehicles.refetch()}>Повторить</Button>}>{errorText(vehicles.error)}</Alert>}
        {vehicles.data && cars.length === 0 && <Alert tone="info" action={<Button asChild size="sm" variant="secondary"><Link href="/garage">Добавить машину</Link></Button>}>В гараже ещё нет машины. Добавьте её и вернитесь к отчёту: он останется в «Моих записях».</Alert>}
        {cars.length > 0 && (
          <>
            <Field label="Автомобиль">
              <Select value={vehicleId} placeholder="Выберите машину" disabled={report.garage !== null || accept.isPending} onValueChange={setChosen} options={cars.map((car) => ({ value: car.id, label: [`${car.make} ${car.model}`, car.license_plate].filter(Boolean).join(", ") }))} />
            </Field>
            {accept.isError && <Alert>{errorText(accept.error)}</Alert>}
            <Button className="w-full sm:w-fit" size="lg" disabled={!vehicleId} loading={accept.isPending} onClick={() => accept.mutate([])}>{isUpdate ? "Обновить запись" : "Добавить в гараж"}</Button>
          </>
        )}
      </div>
    </Card>
  );
}

function nextDue({ next_due_date: date, next_due_odometer_km: odometer }: { next_due_date: string | null; next_due_odometer_km: number | null }): string {
  const due = [date && formatDate(date), odometer !== null && `на ${formatOdometer(odometer)}`].filter(Boolean).join(" или ");
  return due ? `В следующий раз: ${due}` : "Выполнено, повтор не задан";
}

function ChooseReminder({ work, pending, onChoose }: { work: AcceptedReport["unmatched"][number]; pending: boolean; onChoose: (reminderId: string) => void }) {
  const [reminderId, setReminderId] = useState("");
  return (
    <div className="grid gap-3 rounded-xl border border-line p-3">
      <Field label={`${work.title}: какое напоминание выполнено?`}>
        <Select value={reminderId} placeholder="Выберите напоминание" disabled={pending} onValueChange={setReminderId} options={work.candidates.map((item) => ({ value: item.id, label: item.title }))} />
      </Field>
      <Button className="w-full sm:w-fit" size="sm" disabled={!reminderId} loading={pending} onClick={() => onChoose(reminderId)}>Отметить выполненным</Button>
    </div>
  );
}

/** Offered only when the next time can be counted from the report. */
function NewReminder({ work, report, vehicleId }: { work: AcceptedReport["unmatched"][number]; report: DriverReport; vehicleId: string }) {
  const [saved, setSaved] = useState(false);
  const save = useGarageSave<MaintenanceReminderInput, MaintenanceReminder>({
    path: `/api/garage/vehicles/${vehicleId}/reminders`, method: "POST",
    fallback: "Не удалось создать напоминание. Попробуйте ещё раз", onSaved: () => setSaved(true),
  });
  const { repeat_every_km: km, repeat_every_months: months } = work;
  const due = {
    next_due_date: months ? addMonths(report.performed_on, months) : null,
    next_due_odometer_km: km && report.odometer_km !== null ? report.odometer_km + km : null,
  };
  if (!due.next_due_date && due.next_due_odometer_km === null) return null;
  return (
    <div className="grid gap-3 rounded-xl border border-line p-3 text-sm leading-6">
      <p><strong>{work.title}</strong><span className="block text-muted">{nextDue(due)}</span></p>
      {save.isError && <Alert>{errorText(save.error)}</Alert>}
      {saved ? <Badge tone="success">Напоминание создано</Badge> : (
        <Button className="w-full sm:w-fit" size="sm" variant="secondary" loading={save.isPending} onClick={() => save.mutate({ title: work.title, work_tag_id: work.work_tag_id, repeat_every_km: km, repeat_every_months: months, is_active: true, ...due })}>
          <BellPlus className="size-4" aria-hidden="true" />Напомнить
        </Button>
      )}
    </div>
  );
}
