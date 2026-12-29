"use client";

import type { YMap, YMapMarker } from "@yandex/ymaps3-types";
import { useEffect, useRef, useState } from "react";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { appConfig } from "@/config/app";
import { displayName } from "@/lib/auto-service-points";
import { MARKER_COLOR, MAX_FIT_ZOOM, ORIGIN_COLOR, SELECTED_ZOOM, markerPrice, type ServicesMapProps } from "./map-types";

/** Smaller spans would make Yandex zoom in to the maximum. */
const MIN_FIT_SPAN_DEGREES = 0.02;

let yandexMapsLoader: Promise<void> | null = null;

function loadYandexMaps(apiKey: string): Promise<void> {
  yandexMapsLoader ??= new Promise<void>((resolve, reject) => {
    const script = document.createElement("script");
    script.src = `https://api-maps.yandex.ru/v3/?apikey=${encodeURIComponent(apiKey)}&lang=${appConfig.regional.mapLocale}`;
    script.async = true;
    script.onload = () => {
      // With a rejected key the script loads but does not define the global.
      if (typeof ymaps3 === "undefined") reject(new Error("Yandex Maps is not available"));
      else ymaps3.ready.then(resolve, reject);
    };
    script.onerror = () => {
      script.remove();
      reject(new Error("Yandex Maps script failed to load"));
    };
    document.head.append(script);
  }).catch((reason: unknown) => {
    // Forget the failure so that the next attempt loads the script again.
    yandexMapsLoader = null;
    throw reason;
  });
  return yandexMapsLoader;
}

function fitLocation(points: ServicesMapProps["points"]) {
  const longitudes = points.map((point) => point.longitude);
  const latitudes = points.map((point) => point.latitude);
  const west = Math.min(...longitudes);
  const east = Math.max(...longitudes);
  const south = Math.min(...latitudes);
  const north = Math.max(...latitudes);
  if (east - west < MIN_FIT_SPAN_DEGREES && north - south < MIN_FIT_SPAN_DEGREES) {
    return { center: [(west + east) / 2, (south + north) / 2] as [number, number], zoom: MAX_FIT_ZOOM, duration: 200 };
  }
  return { bounds: [[west, south], [east, north]] as [[number, number], [number, number]], duration: 200 };
}

function markerElement(color: string, label: string, onClick: () => void): HTMLButtonElement {
  const element = document.createElement("button");
  element.type = "button";
  element.className = "block size-[22px] -translate-x-1/2 -translate-y-1/2 cursor-pointer rounded-full border-[3px] border-white p-0 shadow-md transition-transform after:absolute after:-inset-2.5 aria-pressed:z-10 data-[hovered]:z-10 data-[hovered]:scale-125 aria-pressed:scale-150 aria-pressed:!bg-mark";
  element.style.backgroundColor = color;
  element.title = label;
  element.setAttribute("aria-label", label);
  element.addEventListener("click", onClick);
  return element;
}

export default function YandexMap({ apiKey, points, updating, fitKey, initialPosition, selected, hoveredId, selectionVersion, origin, onSelect, onMove, onUseOsm }: ServicesMapProps & {
  apiKey: string;
  onUseOsm: () => void;
}) {
  const containerRef = useRef<HTMLDivElement>(null);
  const markersRef = useRef<YMapMarker[]>([]);
  const elementsRef = useRef(new Map<string, HTMLButtonElement>());
  const fittedRef = useRef<string | null | undefined>(undefined);
  const initialRef = useRef(initialPosition);
  /** The choice that is already centred: new points must not pull the map back to it. */
  const centredRef = useRef("");
  const onMoveRef = useRef(onMove);
  const [map, setMap] = useState<YMap | null>(null);
  const [failed, setFailed] = useState(false);
  const [attempt, setAttempt] = useState(0);
  const selectedId = selected?.id ?? null;

  useEffect(() => { onMoveRef.current = onMove; }, [onMove]);

  useEffect(() => {
    let cancelled = false;
    let created: YMap | null = null;
    const elements = elementsRef.current;

    loadYandexMaps(apiKey)
      .then(() => {
        if (cancelled || !containerRef.current) return;
        const { YMap, YMapDefaultSchemeLayer, YMapDefaultFeaturesLayer, YMapListener } = ymaps3;
        const { latitude, longitude, zoom } = initialRef.current ?? appConfig.regional.defaultMapCenter;
        created = new YMap(
          containerRef.current,
          { location: { center: [longitude, latitude], zoom }, margin: [40, 40, 40, 40], showScaleInCopyrights: true },
          [new YMapDefaultSchemeLayer({}), new YMapDefaultFeaturesLayer({})],
        );
        const shown = created;
        created.addChild(new YMapListener({
          // Only for the actions of the visitor.
          onActionEnd: () => {
            const [[west, north], [east, south]] = shown.bounds;
            onMoveRef.current({
              position: { longitude: shown.center[0], latitude: shown.center[1], zoom: Math.round(shown.zoom) },
              area: { south: Math.min(south, north), north: Math.max(south, north), west, east },
              byUser: true,
            });
          },
        }));
        setMap(created);
      })
      .catch(() => {
        if (!cancelled) setFailed(true);
      });

    return () => {
      cancelled = true;
      created?.destroy();
      markersRef.current = [];
      fittedRef.current = undefined;
      centredRef.current = "";
      elements.clear();
      setMap(null);
    };
  }, [apiKey, attempt]);

  useEffect(() => {
    if (!map || updating) return;
    for (const marker of markersRef.current) map.removeChild(marker);
    markersRef.current = [];
    elementsRef.current.clear();

    const add = (longitude: number, latitude: number, element: HTMLElement) => {
      const marker = new ymaps3.YMapMarker({ coordinates: [longitude, latitude] }, element);
      map.addChild(marker);
      markersRef.current.push(marker);
    };
    if (origin) {
      const element = document.createElement("span");
      element.className = "block size-4 -translate-x-1/2 -translate-y-1/2 rounded-full border-4 bg-white";
      element.style.borderColor = ORIGIN_COLOR;
      element.title = "Точка поиска";
      add(origin.longitude, origin.latitude, element);
    }
    for (const point of points) {
      const element = markerElement(MARKER_COLOR, [displayName(point), markerPrice(point)].filter(Boolean).join(", "), () => onSelect(point.id));
      elementsRef.current.set(point.id, element);
      add(point.longitude, point.latitude, element);
    }

    if (fittedRef.current !== fitKey) {
      const restored = fittedRef.current === undefined && initialRef.current !== null;
      fittedRef.current = fitKey;
      if (restored || fitKey === null) return;
      if (points.length > 0) map.setLocation(fitLocation(points));
      else if (origin) map.setLocation({ center: [origin.longitude, origin.latitude], zoom: MAX_FIT_ZOOM });
    }
  }, [map, points, updating, fitKey, origin, onSelect]);

  useEffect(() => {
    if (!map || !selectedId || updating) return;
    const element = elementsRef.current.get(selectedId);
    element?.setAttribute("aria-pressed", "true");
    return () => element?.removeAttribute("aria-pressed");
  }, [map, selectedId, points, updating]);

  useEffect(() => {
    if (!map || !hoveredId || updating) return;
    const element = elementsRef.current.get(hoveredId);
    element?.setAttribute("data-hovered", "");
    return () => element?.removeAttribute("data-hovered");
  }, [map, hoveredId, points, updating]);

  useEffect(() => {
    if (!map || !selected || updating || selectionVersion === 0 && initialRef.current) return;
    const choice = `${selected.id}:${selectionVersion}`;
    if (centredRef.current === choice) return;
    centredRef.current = choice;
    map.setLocation({ center: [selected.longitude, selected.latitude], zoom: Math.max(map.zoom, SELECTED_ZOOM), duration: 300 });
  }, [map, selected, selectionVersion, updating]);

  return (
    <div className="relative size-full">
      <div ref={containerRef} className="size-full bg-canvas" role="region" aria-label="Карта сервисов" />
      {!map && !failed && <p className="absolute inset-0 grid place-items-center bg-canvas text-sm text-muted" role="status">Загружаем карту…</p>}
      {failed && (
        <div className="absolute inset-0 grid place-items-center bg-canvas p-6">
          <Alert
            title="Яндекс Карта не загрузилась"
            action={(
              <div className="flex flex-wrap gap-2">
                <Button size="sm" variant="secondary" onClick={() => { setFailed(false); setAttempt((value) => value + 1); }}>Повторить</Button>
                <Button size="sm" variant="ghost" onClick={onUseOsm}>Открыть OpenStreetMap</Button>
              </div>
            )}
          />
        </div>
      )}
    </div>
  );
}
