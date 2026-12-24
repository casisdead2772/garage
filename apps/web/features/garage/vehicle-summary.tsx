import Image from "next/image";
import { Gauge, Pencil } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { Plate } from "@/components/ui/plate";
import { formatDate, formatMoney, formatOdometer, type GarageVehicleDetail } from "@/lib/garage";
import { AddMenu } from "./add-menu";
import type { SectionProps } from "./editor";
import { describeDue, planReminders } from "./reminder-plan";

const STALE_DAYS = 30;
const DAY_MS = 86_400_000;

export function VehicleSummary({ vehicle, today, onEdit }: SectionProps & { today: string }) {
  const next = planReminders(vehicle.reminders, today).find((item) => item.status !== "paused" && item.status !== "done");
  const last = vehicle.entries[0];

  return (
    <>
      <section className="relative isolate overflow-hidden rounded-2xl bg-sky p-5 sm:p-7" aria-labelledby="garage-vehicle-title">
        <div className="lg:pr-60">
          <h2 className="break-words text-2xl font-extrabold tracking-[-0.035em] sm:text-3xl" id="garage-vehicle-title">{vehicle.make} {vehicle.model}</h2>
          <div className="mt-3 flex flex-wrap items-center gap-x-4 gap-y-2 text-sm text-ink/75">
            {vehicle.license_plate && <Plate>{vehicle.license_plate}</Plate>}
            {vehicle.model_year !== null && <span>{vehicle.model_year} год</span>}
            {vehicle.vin && <span className="break-all">VIN {vehicle.vin}</span>}
          </div>
          <Odometer vehicle={vehicle} today={today} />
          {vehicle.notes && <p className="mt-4 max-w-2xl whitespace-pre-wrap break-words text-sm leading-6 text-ink/75">{vehicle.notes}</p>}
          <div className="mt-6 flex flex-col gap-2 sm:flex-row sm:flex-wrap">
            <AddMenu vehicle={vehicle} onEdit={onEdit} />
            <Button variant="secondary" onClick={() => onEdit({ kind: "odometer", vehicle })}><Gauge className="size-4" aria-hidden="true" />Обновить пробег</Button>
            <Button variant="secondary" onClick={() => onEdit({ kind: "vehicle", vehicle })}><Pencil className="size-4" aria-hidden="true" />Изменить</Button>
          </div>
        </div>
        <Image className="pointer-events-none absolute -bottom-5 right-1 -z-10 hidden h-60 w-auto max-w-none object-contain object-bottom lg:block" src="/passat-mascot.webp" width={900} height={784} sizes="240px" loading="eager" alt="" />
      </section>

      <Card aria-label="Коротко об автомобиле">
        <dl className="grid gap-5 sm:grid-cols-3">
          <Fact label="Ближайшая работа" value={next ? next.reminder.title : "Ничего не запланировано"} detail={next && describeDue(next)} />
          <Fact label="Потрачено в этом году" value={formatMoney(vehicle.costs.this_year_minor, vehicle.currency)} />
          <Fact label="Последняя работа" value={last ? last.title : "Записей пока нет"} detail={last && formatDate(last.performed_on)} />
        </dl>
      </Card>
    </>
  );
}

function Odometer({ vehicle, today }: { vehicle: GarageVehicleDetail; today: string }) {
  const { current_odometer_km: known, odometer_estimate: estimate, odometer_updated_on: updatedOn } = vehicle;
  if (known === null) return <p className="mt-5 text-xl font-bold text-ink/75">Пробег не указан</p>;
  const stale = updatedOn !== null && Date.parse(today) - Date.parse(updatedOn) > STALE_DAYS * DAY_MS;
  return (
    <div className="mt-5">
      <p className="text-3xl font-extrabold tracking-[-0.03em] sm:text-4xl">{formatOdometer(known)}</p>
      {updatedOn && <p className="mt-1 text-sm text-ink/75">Записан {formatDate(updatedOn)}{stale && ", возможно, пора обновить"}</p>}
      {estimate && <p className="mt-1 text-sm text-ink/75">Оценка на сегодня: около {formatOdometer(estimate.odometer_km)}, если ездить как раньше</p>}
    </div>
  );
}

function Fact({ label, value, detail }: { label: string; value: string; detail?: string }) {
  return (
    <div className="min-w-0">
      <dt className="text-sm text-muted">{label}</dt>
      <dd className="mt-1 break-words text-lg font-bold leading-6">{value}{detail && <span className="mt-1 block text-sm font-normal leading-5 text-muted">{detail}</span>}</dd>
    </div>
  );
}
