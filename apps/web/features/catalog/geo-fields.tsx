"use client";

import { LocateFixed } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Select } from "@/components/ui/select";
import { appConfig } from "@/config/app";
import { RADIUS_OPTIONS_KM, type GeoFilter } from "./filters";
import type { Geolocation } from "./use-geolocation";

/** A radius from a shared link stays selectable even when it is not one of the presets. */
export function RadiusSelect({ geo, onChange, className }: {
  geo: GeoFilter;
  onChange: (geo: GeoFilter) => void;
  className?: string;
}) {
  const current = geo.radiusMeters / 1000;
  const options = RADIUS_OPTIONS_KM.includes(current) ? RADIUS_OPTIONS_KM : [current, ...RADIUS_OPTIONS_KM];
  return (
    <Select
      aria-label="Радиус поиска"
      className={className}
      value={String(current)}
      options={options.map((value) => ({ value: String(value), label: `До ${value.toLocaleString(appConfig.regional.locale)} км` }))}
      onValueChange={(value) => onChange({ ...geo, radiusMeters: Math.round(Number(value) * 1000) })}
    />
  );
}

export function GeoFields({ geo, geolocation, onChange }: {
  geo: GeoFilter | null;
  geolocation: Geolocation;
  onChange: (geo: GeoFilter | null) => void;
}) {
  return (
    <section aria-labelledby="filter-geo">
      <h3 className="text-base font-bold text-ink" id="filter-geo">Рядом со мной</h3>
      <p className="mt-1 text-sm leading-6 text-muted">Расстояние считается по прямой.</p>
      <div className="mt-3 flex flex-wrap items-center gap-2">
        <Button variant="secondary" size="sm" className="min-h-11" loading={geolocation.locating} onClick={geolocation.locate}>
          {!geolocation.locating && <LocateFixed className="size-4 text-brand" aria-hidden="true" />}
          {geo ? "Обновить место" : "Определить место"}
        </Button>
        {geo && <RadiusSelect geo={geo} onChange={onChange} className="min-h-11 w-auto py-2" />}
        {geo && <Button variant="ghost" size="sm" className="min-h-11" onClick={() => onChange(null)}>Искать везде</Button>}
      </div>
      {geolocation.error && <p className="mt-2 text-sm leading-6 text-danger" role="alert">{geolocation.error}</p>}
    </section>
  );
}
