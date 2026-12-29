"use client";

import { useState } from "react";
import { Alert } from "@/components/ui/alert";
import { Field, Input } from "@/components/ui/field";
import { Spinner } from "@/components/ui/states";
import { addMonths, todayInRegion, type GarageVehicle, type MaintenanceReminderInput } from "@/lib/garage";
import { useGarageSave } from "./api";
import { useWorks, type DictionaryWork } from "./dictionary";
import { FormDialog } from "./form-dialog";
import { optionalNumber } from "./use-draft";

/** Works that suit almost any car, in the order of the form. The intervals come from the dictionary. */
const USUAL_WORKS = ["oil-change", "technical-inspection", "brake-fluid-replacement", "air-filter-replacement", "cabin-filter-replacement", "tyre-fitting"];

type Row = { work: DictionaryWork; on: boolean; km: string; months: string };

/** A set of reminders for a new car. Nothing is saved until the driver agrees. */
export function UsualReminders({ vehicle, onSaved, onClose }: { vehicle: GarageVehicle; onSaved: () => void; onClose: () => void }) {
  const works = useWorks();
  const [changes, setChanges] = useState<Record<string, Partial<Omit<Row, "work">>>>({});
  const [problem, setProblem] = useState("");
  const save = useGarageSave<{ items: MaintenanceReminderInput[] }, unknown>({
    path: `/api/garage/vehicles/${vehicle.id}/reminders/batch`,
    method: "POST",
    fallback: "Не удалось сохранить напоминания. Попробуйте ещё раз",
    onSaved,
  });
  const rows = USUAL_WORKS.flatMap((slug): Row[] => {
    const work = works.find((item) => item.slug === slug);
    return work ? [{ work, on: true, km: work.default_interval_km?.toString() ?? "", months: work.default_interval_months?.toString() ?? "", ...changes[slug] }] : [];
  });
  const chosen = rows.filter((row) => row.on);
  const odometer = vehicle.current_odometer_km;

  function change(row: Row, patch: Partial<Omit<Row, "work">>) {
    setChanges((current) => ({ ...current, [row.work.slug]: { ...current[row.work.slug], ...patch } }));
  }

  function submit() {
    const today = todayInRegion();
    const items = chosen.map(({ work, km, months }): MaintenanceReminderInput => {
      const everyKm = optionalNumber(km);
      const everyMonths = optionalNumber(months);
      return {
        title: work.name_ru,
        work_tag_id: work.id,
        repeat_every_km: everyKm,
        repeat_every_months: everyMonths,
        next_due_odometer_km: everyKm !== null && odometer !== null ? odometer + everyKm : null,
        next_due_date: everyMonths === null ? null : addMonths(today, everyMonths),
        is_active: true,
      };
    });
    const empty = items.find((item) => item.next_due_date === null && item.next_due_odometer_km === null);
    if (items.length === 0) onClose();
    else if (empty) setProblem(odometer === null && empty.repeat_every_km !== null
      ? `Пробег автомобиля не указан, поэтому задайте срок в месяцах: ${empty.title}`
      : `Задайте километры или месяцы: ${empty.title}`);
    else {
      setProblem("");
      save.mutate({ items });
    }
  }

  return (
    <FormDialog
      title="Напоминать о регулярных работах?"
      description={`${vehicle.make} ${vehicle.model}. Лишнее отключите, сроки поправьте.`}
      dirty={Object.keys(changes).length > 0}
      saving={save.isPending}
      error={problem || save.error}
      submitLabel={chosen.length > 0 ? `Включить: ${chosen.length}` : "Не включать"}
      onSubmit={submit}
      onClose={onClose}
    >
      <Alert tone="info">Это обычные сроки, а не требования для вашей модели. Сверьтесь с руководством по автомобилю.</Alert>
      {rows.length === 0 && <Spinner label="Загружаем список работ…" />}
      <ul className="grid gap-3">
        {rows.map((row) => (
          <li className="rounded-2xl border border-line p-4" key={row.work.slug}>
            <label className="flex min-h-8 cursor-pointer items-center justify-between gap-3 font-semibold">
              {row.work.name_ru}
              <input type="checkbox" role="switch" checked={row.on} onChange={(event) => change(row, { on: event.target.checked })} />
            </label>
            {row.on && (
              <div className="mt-3 grid grid-cols-2 gap-3">
                <Field label="Каждые, км"><Input type="number" inputMode="numeric" value={row.km} onChange={(event) => change(row, { km: event.target.value })} min={1} max={2000000} placeholder="Не важно" /></Field>
                <Field label="Каждые, мес."><Input type="number" inputMode="numeric" value={row.months} onChange={(event) => change(row, { months: event.target.value })} min={1} max={240} placeholder="Не важно" /></Field>
              </div>
            )}
          </li>
        ))}
      </ul>
      <p className="text-xs leading-5 text-muted">Считаем от сегодняшнего дня и пробега. Когда запишете последнюю работу, срок пересчитается от неё.</p>
    </FormDialog>
  );
}
