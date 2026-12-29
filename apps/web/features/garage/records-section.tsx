"use client";

import { useState, type ReactNode } from "react";
import { BadgeCheck, Fuel, Pencil, Plus, Wrench } from "lucide-react";
import Link from "next/link";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { EmptyState } from "@/components/ui/states";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { formatConsumption, formatDate, formatLiters, formatMoney, formatOdometer, type GarageFile } from "@/lib/garage";
import type { CostSummary } from "./costs";
import type { SectionProps } from "./editor";
import { FileLink } from "./files-field";

const PAGE_SIZE = 10;

export function RecordsSection({ vehicle, costs, onEdit }: SectionProps & { costs: CostSummary }) {
  return (
    <Card>
      <Tabs defaultValue="history">
        <TabsList className="w-full sm:w-auto" aria-label="Записи по автомобилю">
          <TabsTrigger value="history">Работы ({vehicle.entries.length})</TabsTrigger>
          <TabsTrigger value="fuel">Заправки ({vehicle.fuel_entries.length})</TabsTrigger>
        </TabsList>
        <TabsContent className="mt-5" value="history"><History vehicle={vehicle} onEdit={onEdit} /></TabsContent>
        <TabsContent className="mt-5" value="fuel"><FuelLog vehicle={vehicle} costs={costs} onEdit={onEdit} /></TabsContent>
      </Tabs>
    </Card>
  );
}

function History({ vehicle, onEdit }: SectionProps) {
  const add = () => onEdit({ kind: "entry", vehicle });
  if (vehicle.entries.length === 0) {
    return <EmptyState icon={<Wrench className="size-6" />} title="Работ пока нет" description="Запишите последнее ТО или ремонт: дату, пробег и цену." action={<Button onClick={add}>Записать работу</Button>} />;
  }
  return (
    <>
      <AddButton label="Записать работу" onClick={add} />
      <RecordList items={vehicle.entries}>
        {(entry) => (
          <Record
            key={entry.id}
            title={entry.title}
            meta={`${formatDate(entry.performed_on)}, ${entry.odometer_km === null ? "пробег не указан" : formatOdometer(entry.odometer_km)}`}
            cost={formatMoney(entry.cost_minor, vehicle.currency)}
            notes={entry.notes}
            files={entry.files}
            onEdit={() => onEdit({ kind: "entry", vehicle, entry })}
          >
            {entry.work_order_id && (
              <p className="mt-1 flex flex-wrap items-center gap-x-3">
                {entry.service_confirmed && <Badge tone="success"><BadgeCheck aria-hidden="true" />Подтверждено сервисом</Badge>}
                <Link className="inline-flex min-h-11 items-center text-sm font-semibold text-brand underline-offset-4 hover:underline" href={`/bookings/reports/${entry.work_order_id}`}>Открыть отчёт</Link>
              </p>
            )}
          </Record>
        )}
      </RecordList>
    </>
  );
}

function FuelLog({ vehicle, costs, onEdit }: SectionProps & { costs: CostSummary }) {
  const add = () => onEdit({ kind: "fuel", vehicle });
  const stats = vehicle.fuel_stats;
  if (vehicle.fuel_entries.length === 0) {
    return <EmptyState icon={<Fuel className="size-6" />} title="Заправок пока нет" description="Добавьте две заправки до полного бака, и мы посчитаем расход на 100 км." action={<Button onClick={add}>Добавить заправку</Button>} />;
  }
  const facts = [
    ["Последний расход", stats.latest_consumption_l_100km === null ? "Мало данных" : formatConsumption(stats.latest_consumption_l_100km)],
    ["Средний расход", stats.average_consumption_l_100km === null ? "Мало данных" : formatConsumption(stats.average_consumption_l_100km)],
    ["Средняя цена литра", costs.literPrice === null ? "Нет цен" : formatMoney(costs.literPrice, vehicle.currency)],
    ["Всего залито", formatLiters(stats.total_liters)],
  ];
  return (
    <>
      <dl className="mb-4 grid grid-cols-2 gap-x-4 gap-y-3 rounded-2xl bg-canvas p-4 lg:grid-cols-4">
        {facts.map(([label, value]) => (
          <div className="min-w-0" key={label}><dt className="text-xs leading-5 text-muted">{label}</dt><dd className="break-words text-sm font-bold">{value}</dd></div>
        ))}
      </dl>
      <p className="mb-4 text-xs leading-5 text-muted">
        {stats.tracked_distance_km > 0
          ? `Расход посчитан на ${formatOdometer(stats.tracked_distance_km)} между полными баками.`
          : "Для расчёта расхода нужны две заправки до полного бака с растущим пробегом."}
      </p>
      <AddButton label="Добавить заправку" onClick={add} />
      <RecordList items={vehicle.fuel_entries}>
        {(entry) => (
          <Record
            key={entry.id}
            title={`${formatLiters(entry.liters)}, ${entry.full_tank ? "полный бак" : "неполный бак"}`}
            meta={[formatDate(entry.fueled_on), formatOdometer(entry.odometer_km), entry.station].filter(Boolean).join(", ")}
            cost={formatMoney(entry.cost_minor, vehicle.currency)}
            costHint={entry.cost_minor === null ? undefined : `${formatMoney(entry.cost_minor / entry.liters, vehicle.currency)} за литр`}
            notes={entry.notes}
            files={entry.files}
            onEdit={() => onEdit({ kind: "fuel", vehicle, entry })}
          >
            {entry.consumption_l_100km !== null && (
              <Badge className="mt-2 whitespace-normal" tone="success">
                {formatConsumption(entry.consumption_l_100km)}{entry.distance_from_previous_full_km !== null && ` за ${formatOdometer(entry.distance_from_previous_full_km)}`}
              </Badge>
            )}
            {entry.missed_previous && <p className="mt-2 text-xs leading-5 text-muted">Перед ней пропущена заправка, поэтому расход до неё не считаем.</p>}
            {entry.possible_missed_refuel && <p className="mt-2 text-xs leading-5 text-warning">Расход заметно ниже обычного. Если вы не записали заправку перед этой, отметьте это в записи.</p>}
          </Record>
        )}
      </RecordList>
    </>
  );
}

function AddButton({ label, onClick }: { label: string; onClick: () => void }) {
  return <Button className="w-full sm:w-auto" size="sm" variant="secondary" onClick={onClick}><Plus className="size-4" aria-hidden="true" />{label}</Button>;
}

function RecordList<Item>({ items, children }: { items: Item[]; children: (item: Item) => ReactNode }) {
  const [limit, setLimit] = useState(PAGE_SIZE);
  const hidden = items.length - limit;
  return (
    <>
      <ol className="mt-2 divide-y divide-line">{items.slice(0, limit).map(children)}</ol>
      {hidden > 0 && <Button className="mt-3" variant="soft" block onClick={() => setLimit((current) => current + PAGE_SIZE)}>Показать ещё {Math.min(hidden, PAGE_SIZE)}</Button>}
    </>
  );
}

function Record({ title, meta, cost, costHint, notes, files, onEdit, children }: {
  title: string;
  meta: string;
  cost: string;
  costHint?: string;
  notes: string;
  files: GarageFile[];
  onEdit: () => void;
  children?: ReactNode;
}) {
  return (
    <li className="flex items-start gap-2 py-4">
      <div className="min-w-0 flex-1">
        <div className="flex flex-col gap-x-4 gap-y-1 sm:flex-row sm:items-start sm:justify-between">
          <div className="min-w-0">
            <h4 className="break-words text-sm font-bold leading-6">{title}</h4>
            <p className="break-words text-xs leading-5 text-muted">{meta}</p>
          </div>
          <p className="shrink-0 text-sm font-bold leading-6 sm:text-right">
            {cost}
            {costHint && <span className="block text-xs font-normal leading-5 text-muted">{costHint}</span>}
          </p>
        </div>
        {children}
        {notes && <p className="mt-2 whitespace-pre-wrap break-words text-sm leading-6 text-muted">{notes}</p>}
        {files.length > 0 && <ul className="mt-1 flex flex-wrap gap-x-5">{files.map((file) => <li className="flex min-w-0 max-w-full" key={file.id}><FileLink file={file} /></li>)}</ul>}
      </div>
      <Button className="-mr-2 -mt-2" size="icon" variant="ghost" onClick={onEdit} aria-label={`Изменить: ${title}, ${meta}`}><Pencil className="size-4" aria-hidden="true" /></Button>
    </li>
  );
}
