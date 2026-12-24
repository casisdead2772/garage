"use client";

import { useState } from "react";
import { DatePicker } from "@/components/ui/date-picker";
import { Field, Input, Textarea } from "@/components/ui/field";
import { todayInRegion, type FuelEntry, type FuelEntryInput, type GarageVehicle } from "@/lib/garage";
import { useDelete, useRecordSave, useVehicle } from "./api";
import { FilesField } from "./files-field";
import { FormDialog } from "./form-dialog";
import { inputToMinor, minorToInput, useDraft } from "./use-draft";

export function FuelForm({ vehicle, entry, onSaved, onClose }: {
  vehicle: GarageVehicle;
  entry?: FuelEntry;
  onSaved: () => void;
  onClose: () => void;
}) {
  const [today] = useState(() => todayInRegion());
  const [files, setFiles] = useState<File[]>([]);
  const { values, change, dirty } = useDraft(() => ({
    fueledOn: entry?.fueled_on ?? today,
    odometer: (entry?.odometer_km ?? vehicle.current_odometer_km)?.toString() ?? "",
    liters: entry?.liters.toString() ?? "",
    cost: minorToInput(entry?.cost_minor),
    fullTank: entry?.full_tank ?? true,
    missed: entry?.missed_previous ?? false,
    station: entry?.station ?? "",
    notes: entry?.notes ?? "",
  }));
  const save = useRecordSave<FuelEntryInput>({
    owner: "fuel-entries",
    files,
    path: entry ? `/api/garage/fuel-entries/${entry.id}` : `/api/garage/vehicles/${vehicle.id}/fuel-entries`,
    method: entry ? "PATCH" : "POST",
    fallback: "Не удалось сохранить заправку. Попробуйте ещё раз",
    onSaved,
  });
  const remove = useDelete({ kind: "fuel-entries", message: "Заправка удалена", onDeleted: onClose });
  const savedFiles = useVehicle(vehicle.id).data?.fuel_entries.find((item) => item.id === entry?.id)?.files ?? entry?.files ?? [];

  function submit() {
    save.mutate({
      fueled_on: values.fueledOn,
      odometer_km: Number(values.odometer),
      liters: Number(values.liters),
      cost_minor: inputToMinor(values.cost),
      full_tank: values.fullTank,
      missed_previous: values.missed,
      station: values.station.trim(),
      notes: values.notes.trim(),
    });
  }

  return (
    <FormDialog
      title={entry ? "Изменить заправку" : "Добавить заправку"}
      wide
      dirty={dirty || files.length > 0}
      saving={save.isPending}
      error={save.error}
      submitLabel="Сохранить заправку"
      onSubmit={submit}
      onDelete={entry && (() => remove.mutate(entry.id))}
      deleting={remove.isPending}
      onClose={onClose}
    >
      <div className="grid gap-4 sm:grid-cols-3">
        <Field label="Пробег, км"><Input type="number" inputMode="numeric" value={values.odometer} onChange={(event) => change({ odometer: event.target.value })} min={0} max={2000000} required autoFocus /></Field>
        <Field label="Литры"><Input type="number" inputMode="decimal" value={values.liters} onChange={(event) => change({ liters: event.target.value })} min={0.001} max={2000} step="0.001" placeholder="42.5" required /></Field>
        <Field label={`Стоимость, ${vehicle.currency}`}><Input type="number" inputMode="decimal" value={values.cost} onChange={(event) => change({ cost: event.target.value })} min={0} step="0.01" placeholder="105.00" /></Field>
      </div>
      <label className="flex min-h-11 cursor-pointer items-start gap-3 rounded-xl border border-line bg-canvas p-4 text-sm font-semibold">
        <input className="mt-0.5" type="checkbox" role="switch" checked={values.fullTank} onChange={(event) => change({ fullTank: event.target.checked })} />
        <span>
          Залит полный бак
          <span className="mt-1 block text-xs font-normal leading-5 text-muted">Расход считается между двумя полными баками. Неполные заправки между ними тоже учитываются.</span>
        </span>
      </label>
      <label className="flex min-h-11 cursor-pointer items-start gap-3 rounded-xl border border-line bg-canvas p-4 text-sm font-semibold">
        <input className="mt-0.5" type="checkbox" role="switch" checked={values.missed} onChange={(event) => change({ missed: event.target.checked })} />
        <span>
          Перед этой заправкой была ещё одна, её нет в записях
          <span className="mt-1 block text-xs font-normal leading-5 text-muted">Тогда расход на этом отрезке не считаем: он получился бы слишком низким.</span>
        </span>
      </label>
      <div className="grid gap-4 sm:grid-cols-2">
        <Field label="Дата"><DatePicker value={values.fueledOn} onValueChange={(fueledOn) => change({ fueledOn })} max={today} /></Field>
        <Field label="АЗС"><Input value={values.station} onChange={(event) => change({ station: event.target.value })} maxLength={200} placeholder="Название или адрес" /></Field>
      </div>
      <Field label="Заметка"><Textarea value={values.notes} onChange={(event) => change({ notes: event.target.value })} maxLength={10000} rows={3} placeholder="Марка топлива, особенности поездок" /></Field>
      <FilesField saved={savedFiles} added={files} onAdd={setFiles} />
    </FormDialog>
  );
}
