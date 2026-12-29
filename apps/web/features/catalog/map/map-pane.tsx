"use client";

import { List, X } from "lucide-react";
import dynamic from "next/dynamic";
import Link from "next/link";
import { useState } from "react";
import OpenStatus from "@/app/components/open-status";
import { Button } from "@/components/ui/button";
import { bookingActionLabel, displayName, formatAddress, formatDistance, isBookable } from "@/lib/auto-service-points";
import { cn } from "@/lib/cn";
import { servicesCount } from "@/lib/plural";
import { bookingPath, formatOfferPrice, servicePath } from "@/lib/service-offers";
import { NearestSlotText, type NearestSlot } from "@/features/catalog/nearest-slots";
import type { CatalogItem } from "@/features/catalog/search-types";
import type { ServicesMapProps } from "./map-types";

const YANDEX_KEY = process.env.NEXT_PUBLIC_YANDEX_MAPS_API_KEY;
const PROVIDERS = [{ id: "osm", label: "OpenStreetMap" }, { id: "yandex", label: "Яндекс" }] as const;

function MapLoading() {
  return <p className="grid size-full place-items-center bg-canvas text-sm text-muted" role="status">Загружаем карту…</p>;
}

const OsmMap = dynamic(() => import("./osm-map"), { ssr: false, loading: MapLoading });
const YandexMap = dynamic(() => import("./yandex-map"), { ssr: false, loading: MapLoading });

type MapPaneProps = ServicesMapProps & {
  /** Garage car to book with. */
  vehicleId?: string;
  /** The first free time of the selected service. */
  nearest?: NearestSlot;
  /** The map is mounted only while it is on screen. */
  active: boolean;
  total: number;
  /** Services in the visible part, once the list follows the map. */
  visible: number | null;
  failed: boolean;
  renderedAt: number;
  onRetry: () => void;
  onClearSelection: () => void;
  onShowList: () => void;
};

function SelectedPoint({ point, vehicleId, nearest, renderedAt, onClose }: { point: CatalogItem; vehicleId?: string; nearest?: NearestSlot; renderedAt: number; onClose: () => void }) {
  const distance = formatDistance(point.distance_meters);
  const offer = point.matched_offers[0];
  const choice = { serviceId: offer?.id, vehicleId };
  return (
    <section className="absolute inset-x-3 bottom-6 z-[1000] rounded-2xl bg-white p-4 shadow-card" aria-label="Выбранный сервис">
      <Button variant="ghost" size="icon" className="absolute right-1 top-1" onClick={onClose} aria-label="Закрыть карточку">
        <X className="size-5" aria-hidden="true" />
      </Button>
      <h3 className="pr-10 text-base font-bold leading-snug text-ink wrap-anywhere">{displayName(point)}</h3>
      <OpenStatus className="mt-1 text-sm" rules={point.opening_hours_rules} timeZone={point.time_zone} renderedAt={renderedAt} />
      <p className="mt-1 text-sm leading-5 text-muted">
        {distance && <strong className="mr-2 font-semibold text-ink">{distance}</strong>}
        {formatAddress(point.address, point.city) || "Адрес не указан"}
      </p>
      {offer && (
        <p className="mt-1 flex justify-between gap-3 text-sm leading-6 text-ink">
          <span className="min-w-0 truncate">{offer.name}</span>
          <strong className="shrink-0 font-semibold">{formatOfferPrice(offer)}</strong>
        </p>
      )}
      {nearest && <NearestSlotText slot={nearest} pointId={point.id} choice={choice} />}
      <div className="mt-3 flex flex-wrap gap-2">
        {isBookable(point) && <Button asChild size="sm" className="min-h-11"><Link href={bookingPath(point.id, choice)}>{bookingActionLabel(point)}</Link></Button>}
        <Button asChild size="sm" variant="secondary" className="min-h-11"><Link href={servicePath(point.id, choice)}>Подробнее</Link></Button>
      </div>
    </section>
  );
}

export function MapPane({ active, vehicleId, nearest, total, visible, failed, renderedAt, onRetry, onClearSelection, onShowList, ...map }: MapPaneProps) {
  const [provider, setProvider] = useState<(typeof PROVIDERS)[number]["id"]>("osm");
  const shown = map.points.length;

  return (
    <div className="isolate flex size-full flex-col overflow-hidden rounded-2xl border border-line bg-white lg:rounded-none lg:border-y-0 lg:border-r-0">
      <div className="flex min-h-12 flex-wrap items-center justify-between gap-x-3 gap-y-1 px-4 py-2 text-sm">
        <p className="text-muted" aria-live="polite">
          {map.updating ? "Обновляем карту…" : shown < total ? `Показано ${shown} из ${total}` : visible !== null ? `${servicesCount(visible)} в этой части карты` : `${servicesCount(shown)} на карте`}
        </p>
        <Button size="sm" className="-mr-2 border-ink bg-ink hover:border-ink/90 hover:bg-ink/90 lg:hidden" onClick={onShowList}>
          <List className="size-4" aria-hidden="true" />Список
        </Button>
        {YANDEX_KEY && (
          <div className="flex rounded-xl bg-canvas p-1" role="group" aria-label="Карта">
            {PROVIDERS.map(({ id, label }) => (
              <button
                key={id}
                type="button"
                aria-pressed={provider === id}
                className={cn("min-h-9 rounded-lg px-3 text-xs font-semibold text-muted transition hover:text-ink", provider === id && "bg-white text-brand-dark shadow-sm")}
                onClick={() => setProvider(id)}
              >
                {label}
              </button>
            ))}
          </div>
        )}
        {!map.updating && shown < total && (
          <p className="w-full text-xs leading-5 text-warning">
            {failed ? "Остальные точки не загрузились. " : "Уточните фильтры, чтобы увидеть остальные."}
            {failed && <button type="button" className="min-h-9 font-semibold underline underline-offset-4" onClick={onRetry}>Повторить</button>}
          </p>
        )}
      </div>
      <div className="relative min-h-0 flex-1">
        {!active ? <MapLoading /> : provider === "yandex" && YANDEX_KEY
          ? <YandexMap apiKey={YANDEX_KEY} onUseOsm={() => setProvider("osm")} {...map} />
          : <OsmMap {...map} />}
        {map.selected && <SelectedPoint point={map.selected} vehicleId={vehicleId} nearest={nearest} renderedAt={renderedAt} onClose={onClearSelection} />}
      </div>
    </div>
  );
}
