"use client";

import { useMutation } from "@tanstack/react-query";
import { CarFront } from "lucide-react";
import Link from "next/link";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { errorText } from "@/lib/api-client";
import type { GarageVehicleInput } from "@/lib/garage";
import { fetchVehicleMakes, saveGarageVehicle } from "./api";

/** "Volkswagen Passat 1991" -> make, model and year. Null when the model is missing. */
export function parseVehicle(car: string, plate: string, makes: string[]): GarageVehicleInput | null {
  let text = car.replace(/[\s,]+/g, " ").trim();
  let year: number | null = null;
  const found = /(?:^|\s)(19[5-9]\d|20\d\d)(?=\s|$)/.exec(text);
  if (found && Number(found[1]) <= new Date().getFullYear() + 1) {
    year = Number(found[1]);
    text = text.replace(found[0], " ").replace(/\s+/g, " ").trim();
  }
  const known = makes
    .filter((make) => text.toLowerCase().startsWith(`${make.toLowerCase()} `))
    .sort((a, b) => b.length - a.length)[0];
  const make = known ?? text.split(" ")[0];
  const model = text.slice(make.length).trim();
  if (!make || !model) return null;
  return { make, model, model_year: year, license_plate: plate, current_odometer_km: null, notes: "" };
}

export function SaveVehicle({ car, plate }: { car: string; plate: string }) {
  const mutation = useMutation({
    mutationFn: async () => {
      // The dictionary only helps with makes of several words, so its failure is not important.
      const makes = await fetchVehicleMakes().then(({ items }) => items.map((item) => item.name_ru), () => []);
      const input = parseVehicle(car, plate, makes);
      return input && saveGarageVehicle(input);
    },
  });

  if (mutation.data) {
    return <Alert tone="success" className="mt-4" action={<Link className="font-semibold underline underline-offset-4" href="/garage">Открыть гараж</Link>}>Автомобиль сохранён в гараже.</Alert>;
  }
  return (
    <div className="mt-4 rounded-2xl border border-line p-4">
      <p className="text-sm leading-6"><strong>{[car, plate].filter(Boolean).join(", ")}</strong> пока нет в гараже. Сохраните, и в следующий раз не придётся вводить.</p>
      {mutation.isError && <Alert className="mt-3">{errorText(mutation.error, "Не удалось сохранить автомобиль")}</Alert>}
      {mutation.data === null
        ? <p className="mt-3 text-sm text-muted">Не хватает марки или модели. <Link className="font-semibold text-brand underline underline-offset-4" href="/garage">Добавьте автомобиль в гараже</Link>.</p>
        : <Button className="mt-3" size="sm" variant="soft" loading={mutation.isPending} onClick={() => mutation.mutate()}>{!mutation.isPending && <CarFront className="size-4" aria-hidden="true" />}Сохранить машину в гараж</Button>}
    </div>
  );
}
