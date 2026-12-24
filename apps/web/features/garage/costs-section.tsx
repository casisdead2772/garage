"use client";

import { useState } from "react";
import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { appConfig } from "@/config/app";
import { formatConsumption, formatCount, formatMoney, formatOdometer, type GarageVehicleDetail } from "@/lib/garage";
import type { CostSummary } from "./costs";
import { workGroupName } from "./dictionary";

const MONTHS_SHOWN = 6;
const monthFormatter = new Intl.DateTimeFormat(appConfig.regional.locale, { month: "long", year: "numeric", timeZone: "UTC" });

const typeName = (type: string) => type === "fuel" ? "Топливо" : workGroupName(type);

export function CostsSection({ vehicle, costs }: { vehicle: GarageVehicleDetail; costs: CostSummary }) {
  const [allMonths, setAllMonths] = useState(false);
  const { by_month: months, by_type: types, per_km_minor: perKm, distance_km: distance, unpriced_count: unpriced } = vehicle.costs;
  const consumption = vehicle.fuel_stats.average_consumption_l_100km;
  const money = (minor: number) => formatMoney(minor, vehicle.currency);

  return (
    <Card aria-labelledby="garage-costs-title">
      <h3 className="text-xl font-bold tracking-[-0.025em]" id="garage-costs-title">Расходы</h3>
      <p className="mt-4 text-3xl font-extrabold tracking-[-0.03em]">{money(costs.total)}</p>
      <p className="mt-1 text-sm text-muted">за всё время, в этом году {money(vehicle.costs.this_year_minor)}</p>
      {unpriced > 0 && <p className="mt-2 text-xs leading-5 text-muted">Не учтено: {formatCount(unpriced, "запись", "записи", "записей")} без цены.</p>}
      {types.length > 0 && (
        <div className="mt-6 grid gap-x-10 gap-y-6 md:grid-cols-2">
          <div className="grid content-start gap-6">
            <CostList title="На что" rows={types.map((item) => [typeName(item.type), money(item.amount_minor)])} />
            <CostList
              title="На дорогу"
              rows={[
                ["Один километр", perKm === null ? "Нужна история от 1000 км" : money(perKm), perKm === null ? undefined : `топливо и работы за ${formatOdometer(distance)}`],
                ["Средний расход", consumption === null ? "Мало данных" : formatConsumption(consumption)],
                ...(costs.fuelPer100Km === null ? [] : [["Топливо на 100 км, примерно", money(costs.fuelPer100Km)] as const]),
              ]}
            />
          </div>
          <div>
            <CostList title="По месяцам" rows={months.slice(0, allMonths ? undefined : MONTHS_SHOWN).map((item) => [monthFormatter.format(new Date(`${item.month}-01T00:00:00Z`)), money(item.maintenance_minor + item.fuel_minor), item.maintenance_minor > 0 && item.fuel_minor > 0 ? `работы ${money(item.maintenance_minor)}, топливо ${money(item.fuel_minor)}` : undefined])} />
            {months.length > MONTHS_SHOWN && !allMonths && <Button className="mt-3" size="sm" variant="soft" block onClick={() => setAllMonths(true)}>Показать все месяцы</Button>}
          </div>
        </div>
      )}
    </Card>
  );
}

function CostList({ title, rows }: { title: string; rows: readonly (readonly [label: string, value: string, detail?: string])[] }) {
  return (
    <div>
      <h4 className="font-bold">{title}</h4>
      <dl className="mt-2 text-sm">
        {rows.map(([label, value, detail]) => (
          <div className="flex items-baseline justify-between gap-x-4 border-b border-line py-2 last:border-b-0" key={label}>
            <dt className="min-w-0 text-muted first-letter:uppercase">{label}{detail && <span className="block text-xs leading-5">{detail}</span>}</dt>
            <dd className="shrink-0 text-right font-bold">{value}</dd>
          </div>
        ))}
      </dl>
    </div>
  );
}
