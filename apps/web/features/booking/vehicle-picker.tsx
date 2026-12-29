import { Field, Input } from "@/components/ui/field";
import { Select } from "@/components/ui/select";
import type { GarageVehicle } from "@/lib/garage";
import { vehicleLabel, vehicleName } from "./form";

export const CUSTOM_VEHICLE = "custom";
export const NO_VEHICLE = "none";

/** choice is a garage vehicle id or one of the two constants above. */
export type VehicleDraft = { choice: string; car: string; plate: string };

export const EMPTY_VEHICLE: VehicleDraft = { choice: CUSTOM_VEHICLE, car: "", plate: "" };

export function draftFromVehicle(vehicle: GarageVehicle): VehicleDraft {
  return { choice: vehicle.id, car: vehicleName(vehicle), plate: vehicle.license_plate.trim() };
}

export function vehicleFields({ choice, car, plate }: VehicleDraft) {
  if (choice === NO_VEHICLE) return { garage_vehicle_id: null, vehicle_description: "", vehicle_plate: "" };
  return {
    garage_vehicle_id: choice === CUSTOM_VEHICLE ? null : choice,
    vehicle_description: car.trim(),
    vehicle_plate: plate.trim(),
  };
}

const optional = <span className="font-normal text-muted">(необязательно)</span>;

/** The garage list is a convenience: without it only the two text fields are shown. */
export function VehiclePicker({ vehicles, loading, draft, disabled, onChange }: {
  vehicles: GarageVehicle[];
  loading: boolean;
  draft: VehicleDraft;
  disabled: boolean;
  onChange: (draft: VehicleDraft) => void;
}) {
  const fromGarage = vehicles.some((vehicle) => vehicle.id === draft.choice);

  function choose(choice: string) {
    const vehicle = vehicles.find((item) => item.id === choice);
    // Text typed for another car stays; text filled from the garage does not belong to it.
    onChange(vehicle ? draftFromVehicle(vehicle) : fromGarage ? { ...EMPTY_VEHICLE, choice } : { ...draft, choice });
  }

  return (
    <>
      {vehicles.length > 0 && (
        <Field label={<>Автомобиль из гаража {optional}</>} className="sm:col-span-2">
          <Select
            value={draft.choice}
            options={[
              ...vehicles.map((vehicle) => ({ value: vehicle.id, label: vehicleLabel(vehicle) })),
              { value: CUSTOM_VEHICLE, label: "Другой автомобиль" },
              { value: NO_VEHICLE, label: "Не указывать" },
            ]}
            disabled={disabled}
            onValueChange={choose}
          />
        </Field>
      )}
      {draft.choice !== NO_VEHICLE && (
        <>
          <Field label={<>Марка, модель и год {optional}</>} hint={loading ? "Загружаем автомобили из гаража…" : undefined}>
            <Input value={draft.car} maxLength={500} placeholder="Volkswagen Passat 1991" disabled={disabled} onChange={(event) => onChange({ ...draft, car: event.target.value })} />
          </Field>
          <Field label={<>Госномер {optional}</>} hint={fromGarage ? "Изменения только для этой записи, гараж не изменится" : undefined}>
            <Input value={draft.plate} maxLength={32} autoCapitalize="characters" placeholder="WA 12345" disabled={disabled} onChange={(event) => onChange({ ...draft, plate: event.target.value })} />
          </Field>
        </>
      )}
    </>
  );
}
