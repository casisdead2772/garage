import { CarFront, Plus } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { cn } from "@/lib/cn";
import { formatMoney, formatOdometer, type GarageVehicleList } from "@/lib/garage";

export function VehicleList({ list, selectedId, onSelect, onAdd }: {
  list: GarageVehicleList;
  selectedId: string;
  onSelect: (id: string) => void;
  onAdd: () => void;
}) {
  return (
    <Card className="p-4 sm:p-4 lg:sticky lg:top-24" aria-labelledby="garage-vehicles-title">
      <h2 className="px-1 text-base font-bold" id="garage-vehicles-title">Автомобили</h2>
      {/* relative: hidden labels inside must scroll with the list and not widen the page. */}
      <ul className="relative -mx-1 mt-3 flex gap-2 overflow-x-auto p-1 lg:grid lg:grid-cols-[minmax(0,1fr)] lg:overflow-visible">
        {list.items.map((vehicle) => {
          const selected = vehicle.id === selectedId;
          return (
            <li
              className="w-64 shrink-0 lg:w-auto"
              // On phones the list scrolls; the open car must be in view.
              ref={selected ? (node) => { if (node?.parentElement) node.parentElement.scrollLeft = node.offsetLeft - 4; } : undefined}
              key={vehicle.id}
            >
              <button
                className={cn("flex w-full items-center gap-3 rounded-2xl border p-3 text-left transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-plate focus-visible:ring-offset-2", selected ? "border-brand/20 bg-brand-soft text-brand-dark" : "border-transparent hover:bg-canvas")}
                type="button"
                onClick={() => onSelect(vehicle.id)}
                aria-pressed={selected}
              >
                <span className={cn("inline-flex size-11 shrink-0 items-center justify-center rounded-xl", selected ? "bg-white text-brand" : "bg-canvas text-muted")} aria-hidden="true"><CarFront className="size-5" /></span>
                <span className="min-w-0">
                  <span className="block truncate text-sm font-bold">{vehicle.make} {vehicle.model}</span>
                  <span className="mt-0.5 block truncate text-xs text-muted">{vehicle.current_odometer_km === null ? "Пробег не указан" : formatOdometer(vehicle.current_odometer_km)}</span>
                </span>
                {vehicle.overdue_count > 0 && <Badge className="ml-auto shrink-0" tone="danger"><span className="sr-only">Просрочено: </span>{vehicle.overdue_count}</Badge>}
              </button>
            </li>
          );
        })}
      </ul>
      <Button className="mt-2 border-dashed" variant="secondary" block onClick={onAdd}><Plus className="size-4" aria-hidden="true" />Добавить автомобиль</Button>
      {list.items.length > 1 && (
        <p className="mt-4 flex flex-wrap items-baseline justify-between gap-x-3 gap-y-1 border-t border-line px-1 pt-4 text-sm text-muted">
          Расходы по всем <strong className="text-ink">{formatMoney(list.total_cost_minor, list.currency)}</strong>
        </p>
      )}
    </Card>
  );
}
