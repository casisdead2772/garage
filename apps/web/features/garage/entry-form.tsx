"use client";

import { useState } from "react";
import { Alert } from "@/components/ui/alert";
import { DatePicker } from "@/components/ui/date-picker";
import { Field, Input, Textarea } from "@/components/ui/field";
import { Select } from "@/components/ui/select";
import { todayInRegion, type GarageVehicleDetail, type MaintenanceEntry, type MaintenanceEntryInput, type MaintenanceReminder } from "@/lib/garage";
import { useDelete, useRecordSave, useVehicle } from "./api";
import { useWorks, type DictionaryWork } from "./dictionary";
import type { VisitRecord } from "./editor";
import { FilesField } from "./files-field";
import { FormDialog } from "./form-dialog";
import { WorkField } from "./work-field";
import { inputToMinor, minorToInput, optionalNumber, useDraft } from "./use-draft";

const NEW_REMINDER = "new";

export function EntryForm({ vehicle, entry, completed, visit, onSaved, onClose }: {
  vehicle: GarageVehicleDetail;
  entry?: MaintenanceEntry;
  /** The reminder whose work has just been done; it prefills a new entry. */
  completed?: MaintenanceReminder;
  /** A visit booked here; it prefills a new entry. */
  visit?: VisitRecord;
  onSaved: () => void;
  onClose: () => void;
}) {
  const [today] = useState(() => todayInRegion());
  const [problem, setProblem] = useState("");
  const [files, setFiles] = useState<File[]>([]);
  const { values, change, dirty } = useDraft(() => {
    const linked = completed ?? vehicle.reminders.find((item) => item.id === entry?.reminder_id);
    return {
      workId: (entry ?? completed)?.work_tag_id ?? "",
      title: entry?.title ?? completed?.title ?? visit?.title ?? "",
      performedOn: entry?.performed_on ?? visit?.performedOn ?? today,
      odometer: (entry ? entry.odometer_km : vehicle.current_odometer_km)?.toString() ?? "",
      cost: minorToInput(entry?.cost_minor),
      notes: entry?.notes ?? visit?.notes ?? "",
      reminder: entry?.reminder_id ?? completed?.id ?? "",
      repeatKm: linked?.repeat_every_km?.toString() ?? "",
      repeatMonths: linked?.repeat_every_months?.toString() ?? "",
    };
  });
  const save = useRecordSave<MaintenanceEntryInput>({
    owner: "entries",
    files,
    path: entry ? `/api/garage/entries/${entry.id}` : `/api/garage/vehicles/${vehicle.id}/entries`,
    method: entry ? "PATCH" : "POST",
    fallback: "Не удалось сохранить запись. Попробуйте ещё раз",
    onSaved,
  });
  const remove = useDelete({ kind: "entries", message: "Запись удалена", onDeleted: onClose });
  const works = useWorks();
  const linked = vehicle.reminders.find((item) => item.id === values.reminder);

  function selectReminder(id: string, work = works.find((item) => item.id === values.workId)) {
    const source = id === NEW_REMINDER
      ? { repeat_every_km: work?.default_interval_km, repeat_every_months: work?.default_interval_months }
      : vehicle.reminders.find((item) => item.id === id);
    change({ reminder: id, repeatKm: source?.repeat_every_km?.toString() ?? "", repeatMonths: source?.repeat_every_months?.toString() ?? "" });
  }

  /** The work finds its reminder. Without one, a new record offers to create it with the usual interval. */
  function suggestReminder(work: DictionaryWork) {
    const own = vehicle.reminders.filter((item) => item.is_active && item.work_tag_id === work.id);
    if (own.length === 1) selectReminder(own[0].id, work);
    else if (own.length === 0 && !entry && (work.default_interval_km || work.default_interval_months)) selectReminder(NEW_REMINDER, work);
    else if (!entry) selectReminder("", work);
  }

  // A file deleted in this form disappears at once, while the rest of the form keeps its values.
  const savedFiles = useVehicle(vehicle.id).data?.entries.find((item) => item.id === entry?.id)?.files ?? entry?.files ?? [];

  function submit() {
    const repeatKm = values.reminder ? optionalNumber(values.repeatKm) : null;
    const repeatMonths = values.reminder ? optionalNumber(values.repeatMonths) : null;
    if (values.reminder === NEW_REMINDER && repeatKm === null && repeatMonths === null) {
      setProblem("Укажите, через сколько километров или месяцев повторить работу");
      return;
    }
    setProblem("");
    save.mutate({
      title: values.title.trim(),
      performed_on: values.performedOn,
      odometer_km: optionalNumber(values.odometer),
      cost_minor: inputToMinor(values.cost),
      notes: values.notes.trim(),
      reminder_id: values.reminder && values.reminder !== NEW_REMINDER ? values.reminder : null,
      repeat_every_km: repeatKm,
      repeat_every_months: repeatMonths,
      work_tag_id: values.workId || null,
    });
  }

  return (
    <FormDialog
      title={entry ? "Изменить запись" : "Добавить запись о работе"}
      wide
      dirty={dirty || files.length > 0}
      saving={save.isPending}
      error={problem || save.error}
      submitLabel="Сохранить запись"
      onSubmit={submit}
      onDelete={entry && (() => remove.mutate(entry.id))}
      deleting={remove.isPending}
      onClose={onClose}
    >
      <WorkField workId={values.workId} title={values.title} titleLabel="Что сделали" placeholder="Замена моторного масла" onChange={change} onPick={suggestReminder} />
      <div className="grid gap-4 sm:grid-cols-3">
        <Field label="Дата"><DatePicker value={values.performedOn} onValueChange={(performedOn) => change({ performedOn })} max={today} /></Field>
        <Field label="Пробег, км"><Input type="number" inputMode="numeric" value={values.odometer} onChange={(event) => change({ odometer: event.target.value })} min={0} max={2000000} /></Field>
        <Field label={`Стоимость, ${vehicle.currency}`}><Input type="number" inputMode="decimal" value={values.cost} onChange={(event) => change({ cost: event.target.value })} min={0} step="0.01" placeholder="180.00" /></Field>
      </div>
      <Field label="Заметка"><Textarea value={values.notes} onChange={(event) => change({ notes: event.target.value })} maxLength={10000} rows={3} placeholder="Масло, фильтры, запчасти, где делали" /></Field>
      <FilesField saved={savedFiles} added={files} onAdd={setFiles} />
      <fieldset className="grid min-w-0 gap-4 rounded-2xl border border-line bg-canvas p-4">
        <legend className="px-2 text-sm font-bold">Когда повторить</legend>
        <Field label="Напоминание">
          <Select
            value={values.reminder}
            options={[
              { value: "", label: "Не нужно" },
              { value: NEW_REMINDER, label: "Создать новое" },
              ...vehicle.reminders.map((reminder) => ({ value: reminder.id, label: `Выполнено: ${reminder.title}` })),
            ]}
            onValueChange={(id) => selectReminder(id)}
          />
        </Field>
        {values.reminder && (
          <>
            <div className="grid gap-4 sm:grid-cols-2">
              <Field label="Через, км"><Input type="number" inputMode="numeric" value={values.repeatKm} onChange={(event) => change({ repeatKm: event.target.value })} min={1} max={2000000} placeholder="10000" /></Field>
              <Field label="Или через, месяцев"><Input type="number" inputMode="numeric" value={values.repeatMonths} onChange={(event) => change({ repeatMonths: event.target.value })} min={1} max={240} placeholder="12" /></Field>
            </div>
            <p className="text-xs leading-5 text-muted">
              Срок считается от этой работы. {values.reminder === NEW_REMINDER ? "Достаточно одного поля. Интервал обычный, сверьтесь с руководством по автомобилю." : "Без интервала напоминание просто станет выполненным."}
            </p>
            {values.odometer === "" && (values.repeatKm !== "" || linked?.next_due_odometer_km != null) && (
              <Alert tone="warning">Без пробега сдвинется только дата. Срок по километрам останется прежним.</Alert>
            )}
          </>
        )}
      </fieldset>
    </FormDialog>
  );
}
