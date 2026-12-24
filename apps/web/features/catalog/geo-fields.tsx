"use client";

import { LocateFixed } from "lucide-react";
import { useState } from "react";
import { Button } from "@/components/ui/button";
import { Field, Input } from "@/components/ui/field";
import { Select } from "@/components/ui/select";
import { appConfig } from "@/config/app";
import { DEFAULT_RADIUS_KM, RADIUS_OPTIONS_KM, makeGeoFilter, type GeoFilter } from "./filters";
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

function toNumber(value: string): number {
  return value.trim() ? Number(value.trim().replace(",", ".")) : NaN;
}

export function GeoFields({ geo, geolocation, onChange }: {
  geo: GeoFilter | null;
  geolocation: Geolocation;
  onChange: (geo: GeoFilter | null) => void;
}) {
  const [latitude, setLatitude] = useState(geo ? String(geo.latitude) : "");
  const [longitude, setLongitude] = useState(geo ? String(geo.longitude) : "");
  const [error, setError] = useState("");
  const { defaultMapCenter } = appConfig.regional;

  function apply(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const next = makeGeoFilter(toNumber(latitude), toNumber(longitude), geo?.radiusMeters ?? DEFAULT_RADIUS_KM * 1000);
    setError(next ? "" : "Введите широту от −90 до 90 и долготу от −180 до 180.");
    if (next) onChange(next);
  }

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
      <details className="mt-1">
        <summary className="inline-flex min-h-11 items-center text-sm font-semibold text-brand">Ввести координаты вручную</summary>
        <form className="grid grid-cols-2 gap-3 pt-1" onSubmit={apply} noValidate>
          <Field label="Широта">
            <Input name="lat" inputMode="decimal" value={latitude} onChange={(event) => setLatitude(event.target.value)} placeholder={String(defaultMapCenter.latitude)} />
          </Field>
          <Field label="Долгота">
            <Input name="lng" inputMode="decimal" value={longitude} onChange={(event) => setLongitude(event.target.value)} placeholder={String(defaultMapCenter.longitude)} />
          </Field>
          {error && <p className="col-span-2 text-sm leading-6 text-danger" role="alert">{error}</p>}
          <Button type="submit" variant="secondary" className="col-span-2">Искать у этой точки</Button>
        </form>
      </details>
    </section>
  );
}
