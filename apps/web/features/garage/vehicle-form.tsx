"use client";

import { useState } from "react";
import { Button } from "@/components/ui/button";
import { Combobox } from "@/components/ui/combobox";
import { Field, Input, Textarea } from "@/components/ui/field";
import type { GarageVehicle, GarageVehicleInput } from "@/lib/garage";
import { useDelete, useGarageSave } from "./api";
import { useMakeOptions } from "./dictionary";
import { FormDialog } from "./form-dialog";
import { optionalNumber, useDraft } from "./use-draft";

export function VehicleForm({ vehicle, onSaved, onClose }: {
  vehicle?: GarageVehicle;
  onSaved: (vehicle: GarageVehicle) => void;
  onClose: () => void;
}) {
  const makes = useMakeOptions();
  const [detailed, setDetailed] = useState(vehicle !== undefined);
  const [problem, setProblem] = useState("");
  const { values, change, dirty } = useDraft(() => ({
    make: vehicle?.make ?? "",
    makeId: vehicle?.make_tag_id ?? "",
    model: vehicle?.model ?? "",
    year: vehicle?.model_year?.toString() ?? "",
    plate: vehicle?.license_plate ?? "",
    vin: vehicle?.vin ?? "",
    odometer: vehicle?.current_odometer_km?.toString() ?? "",
    notes: vehicle?.notes ?? "",
  }));
  const save = useGarageSave<GarageVehicleInput, GarageVehicle>({
    path: vehicle ? `/api/garage/vehicles/${vehicle.id}` : "/api/garage/vehicles",
    method: vehicle ? "PATCH" : "POST",
    fallback: "Не удалось сохранить автомобиль. Попробуйте ещё раз",
    onSaved,
  });
  const remove = useDelete({ kind: "vehicles", message: "Автомобиль удалён. Записи на сервис остались", onDeleted: onClose });

  function submit() {
    const vin = values.vin.replace(/\s/g, "").toUpperCase();
    if (vin && !/^[A-Z0-9]{5,17}$/.test(vin)) {
      setProblem("VIN состоит из латинских букв и цифр, не больше 17 знаков");
      return;
    }
    setProblem("");
    save.mutate({
      make: values.make.trim(),
      make_tag_id: values.makeId || null,
      model: values.model.trim(),
      model_year: optionalNumber(values.year),
      license_plate: values.plate.trim(),
      vin,
      current_odometer_km: optionalNumber(values.odometer),
      notes: values.notes.trim(),
    });
  }

  return (
    <FormDialog
      title={vehicle ? "Изменить автомобиль" : "Добавить автомобиль"}
      dirty={dirty}
      saving={save.isPending}
      error={problem || save.error}
      submitLabel={vehicle ? "Сохранить" : "Добавить автомобиль"}
      onSubmit={submit}
      onDelete={vehicle && (() => remove.mutate(vehicle.id))}
      deleting={remove.isPending}
      onClose={onClose}
    >
      <div className="grid gap-4 sm:grid-cols-2">
        <Field label="Марка">
          <Combobox options={makes} value={values.makeId} text={values.make} allowCustom onChange={({ value, text }) => change({ makeId: value, make: text })} maxLength={80} placeholder="Volkswagen" required autoFocus />
        </Field>
        <Field label="Модель"><Input value={values.model} onChange={(event) => change({ model: event.target.value })} maxLength={120} placeholder="Passat B3" required /></Field>
      </div>
      <Field label="Текущий пробег, км" hint="По нему считаем, сколько осталось до следующих работ. Можно указать позже.">
        <Input type="number" inputMode="numeric" value={values.odometer} onChange={(event) => change({ odometer: event.target.value })} min={0} max={2000000} />
      </Field>
      {!detailed && <Button className="w-full sm:w-fit" size="sm" variant="secondary" onClick={() => setDetailed(true)}>Год, номер, VIN и заметки</Button>}
      {detailed && (
        <>
          <div className="grid gap-4 sm:grid-cols-2">
            <Field label="Год выпуска"><Input type="number" inputMode="numeric" value={values.year} onChange={(event) => change({ year: event.target.value })} min={1900} max={2200} placeholder="1991" /></Field>
            <Field label="Госномер"><Input value={values.plate} onChange={(event) => change({ plate: event.target.value })} maxLength={32} autoComplete="off" /></Field>
          </div>
          <Field label="VIN"><Input className="uppercase" value={values.vin} onChange={(event) => change({ vin: event.target.value })} maxLength={24} autoComplete="off" spellCheck={false} /></Field>
          <Field label="Заметки"><Textarea value={values.notes} onChange={(event) => change({ notes: event.target.value })} maxLength={5000} rows={4} placeholder="Двигатель, комплектация, особенности" /></Field>
        </>
      )}
    </FormDialog>
  );
}
