"use client";

import { useState } from "react";
import { Alert } from "@/components/ui/alert";
import { DatePicker } from "@/components/ui/date-picker";
import { Field, Input } from "@/components/ui/field";
import { addMonths, formatDate, todayInRegion, type GarageVehicle, type MaintenanceReminder, type MaintenanceReminderInput } from "@/lib/garage";
import { useDelete, useGarageSave } from "./api";
import type { DictionaryWork } from "./dictionary";
import { FormDialog } from "./form-dialog";
import { optionalNumber, useDraft } from "./use-draft";
import { WorkField } from "./work-field";

export function ReminderForm({ vehicle, reminder, onSaved, onClose }: {
  vehicle: GarageVehicle;
  reminder?: MaintenanceReminder;
  onSaved: () => void;
  onClose: () => void;
}) {
  const [problem, setProblem] = useState("");
  const { values, change, dirty } = useDraft(() => ({
    workId: reminder?.work_tag_id ?? "",
    title: reminder?.title ?? "",
    dueDate: reminder?.next_due_date ?? "",
    dueOdometer: reminder?.next_due_odometer_km?.toString() ?? "",
    repeatKm: reminder?.repeat_every_km?.toString() ?? "",
    repeatMonths: reminder?.repeat_every_months?.toString() ?? "",
    active: reminder?.is_active ?? true,
  }));
  const save = useGarageSave<MaintenanceReminderInput, MaintenanceReminder>({
    path: reminder ? `/api/garage/reminders/${reminder.id}` : `/api/garage/vehicles/${vehicle.id}/reminders`,
    method: reminder ? "PATCH" : "POST",
    fallback: "Не удалось сохранить напоминание. Попробуйте ещё раз",
    onSaved,
  });
  const remove = useDelete({ kind: "reminders", message: "Напоминание удалено", onDeleted: onClose });

  /** Fills in only what is still empty. */
  function suggestInterval({ default_interval_km: km, default_interval_months: months }: DictionaryWork) {
    if (values.repeatKm || values.repeatMonths || !km && !months) return;
    const odometer = vehicle.current_odometer_km;
    const setDue = !values.dueDate && !values.dueOdometer;
    change({
      repeatKm: km?.toString() ?? "",
      repeatMonths: months?.toString() ?? "",
      ...(setDue && km && odometer !== null && { dueOdometer: (odometer + km).toString() }),
      ...(setDue && months && { dueDate: addMonths(todayInRegion(), months) }),
    });
  }

  function submit() {
    if (!values.dueDate && !values.dueOdometer) {
      setProblem("Укажите дату или пробег следующего обслуживания");
      return;
    }
    setProblem("");
    save.mutate({
      title: values.title.trim(),
      next_due_date: values.dueDate || null,
      next_due_odometer_km: optionalNumber(values.dueOdometer),
      repeat_every_km: optionalNumber(values.repeatKm),
      repeat_every_months: optionalNumber(values.repeatMonths),
      is_active: values.active,
      work_tag_id: values.workId || null,
    });
  }

  return (
    <FormDialog
      wide
      title={reminder ? "Изменить напоминание" : "Добавить напоминание"}
      dirty={dirty}
      saving={save.isPending}
      error={problem || save.error}
      submitLabel={reminder ? "Сохранить" : "Добавить напоминание"}
      onSubmit={submit}
      onDelete={reminder && (() => remove.mutate(reminder.id))}
      deleting={remove.isPending}
      onClose={onClose}
    >
      <WorkField workId={values.workId} title={values.title} titleLabel="О чём напомнить" placeholder="Заменить моторное масло" onChange={change} onPick={suggestInterval} />
      <fieldset className="grid min-w-0 gap-4 rounded-2xl border border-line bg-canvas p-4">
        <legend className="px-2 text-sm font-bold">Срок</legend>
        <div className="grid gap-4 sm:grid-cols-2">
          <Field label="Дата"><DatePicker value={values.dueDate} onValueChange={(dueDate) => change({ dueDate })} clearable /></Field>
          <Field label="На пробеге, км"><Input type="number" inputMode="numeric" value={values.dueOdometer} onChange={(event) => change({ dueOdometer: event.target.value })} min={0} max={2000000} placeholder="258500" /></Field>
        </div>
        <p className="text-xs leading-5 text-muted">Достаточно одного поля. Если заполнены оба, сработает то, что наступит раньше.</p>
        {reminder?.last_performed_on && (values.repeatKm || values.repeatMonths) && (
          <Alert tone="info">Срок считается от работы за {formatDate(reminder.last_performed_on)}. Если задать его вручную, он будет действовать до следующей выполненной работы.</Alert>
        )}
      </fieldset>
      <fieldset className="grid min-w-0 gap-4 rounded-2xl border border-line p-4">
        <legend className="px-2 text-sm font-bold">Повтор, если нужен</legend>
        <div className="grid gap-4 sm:grid-cols-2">
          <Field label="Каждые, км"><Input type="number" inputMode="numeric" value={values.repeatKm} onChange={(event) => change({ repeatKm: event.target.value })} min={1} max={2000000} placeholder="10000" /></Field>
          <Field label="Каждые, месяцев"><Input type="number" inputMode="numeric" value={values.repeatMonths} onChange={(event) => change({ repeatMonths: event.target.value })} min={1} max={240} placeholder="12" /></Field>
        </div>
        <p className="text-xs leading-5 text-muted">Интервалы из списка работ обычные. Сверьтесь с руководством по автомобилю.</p>
      </fieldset>
      <label className="flex min-h-11 w-fit cursor-pointer items-center gap-3 text-sm font-medium">
        <input type="checkbox" role="switch" checked={values.active} onChange={(event) => change({ active: event.target.checked })} />
        Напоминание включено
      </label>
    </FormDialog>
  );
}
