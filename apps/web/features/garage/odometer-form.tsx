"use client";

import { Alert } from "@/components/ui/alert";
import { Field, Input } from "@/components/ui/field";
import { formatDate, formatOdometer, type GarageVehicle, type GarageVehicleDetail } from "@/lib/garage";
import { useGarageSave } from "./api";
import { FormDialog } from "./form-dialog";
import { useDraft } from "./use-draft";

export function OdometerForm({ vehicle, onSaved, onClose }: { vehicle: GarageVehicleDetail; onSaved: () => void; onClose: () => void }) {
  const known = vehicle.current_odometer_km;
  const estimate = vehicle.odometer_estimate;
  const { values, change, dirty } = useDraft(() => ({ odometer: "", lower: false as boolean }));
  const lower = known !== null && values.odometer !== "" && Number(values.odometer) < known;
  const save = useGarageSave<{ odometer_km: number; allow_decrease: boolean }, GarageVehicle>({
    path: `/api/garage/vehicles/${vehicle.id}/odometer`,
    method: "POST",
    fallback: "Не удалось обновить пробег. Попробуйте ещё раз",
    messages: { 409: "Этот пробег меньше сохранённого. Проверьте число или подтвердите его" },
    onSaved,
  });

  return (
    <FormDialog
      title="Обновить пробег"
      dirty={dirty}
      saving={save.isPending}
      error={save.error}
      submitLabel="Сохранить пробег"
      onSubmit={() => save.mutate({ odometer_km: Number(values.odometer), allow_decrease: lower && values.lower })}
      onClose={onClose}
    >
      <Field
        label="Пробег сейчас, км"
        hint={known !== null && `Сохранено${vehicle.odometer_updated_on ? ` ${formatDate(vehicle.odometer_updated_on)}` : ""}: ${formatOdometer(known)}.${estimate ? ` По нашей оценке, сейчас около ${formatOdometer(estimate.odometer_km)}.` : ""}`}
      >
        <Input type="number" inputMode="numeric" value={values.odometer} onChange={(event) => change({ odometer: event.target.value })} min={0} max={2000000} placeholder={(estimate?.odometer_km ?? known ?? 120000).toString()} required autoFocus />
      </Field>
      {lower && (
        <Alert tone="warning" title="Это меньше сохранённого пробега">
          <label className="mt-1 flex min-h-11 cursor-pointer items-center gap-3">
            <input type="checkbox" checked={values.lower} onChange={(event) => change({ lower: event.target.checked })} />
            Прежнее число было ошибкой
          </label>
        </Alert>
      )}
    </FormDialog>
  );
}
