"use client";

import type { LngLatBounds, YMap, YMapMarker } from "@yandex/ymaps3-types";
import { appConfig } from "../../config/app";
import { useEffect, useRef, useState } from "react";
import { displayName, type AutoServicePoint, type AutoServicePointCategory } from "../../lib/auto-service-points";

let yandexMapsLoader: Promise<void> | null = null;

const SELECTED_ZOOM = 14;
const YANDEX_MARKER_CLASSES: Record<AutoServicePointCategory, string> = {
  car_repair: "yandex-map-marker block h-[22px] w-[22px] cursor-pointer rounded-full border-[3px] border-white bg-brand p-0 shadow-md transition hover:scale-110 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand",
  car_wash: "yandex-map-marker block h-[22px] w-[22px] cursor-pointer rounded-full border-[3px] border-white bg-[#256b78] p-0 shadow-md transition hover:scale-110 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand",
  tyres: "yandex-map-marker block h-[22px] w-[22px] cursor-pointer rounded-full border-[3px] border-white bg-[#8a5a18] p-0 shadow-md transition hover:scale-110 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand",
  vehicle_inspection: "yandex-map-marker block h-[22px] w-[22px] cursor-pointer rounded-full border-[3px] border-white bg-[#6d3ba8] p-0 shadow-md transition hover:scale-110 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand",
  car_detailing: "yandex-map-marker block h-[22px] w-[22px] cursor-pointer rounded-full border-[3px] border-white bg-[#c44b62] p-0 shadow-md transition hover:scale-110 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand",
};

function loadYandexMaps(apiKey: string): Promise<void> {
  if (yandexMapsLoader) return yandexMapsLoader;

  yandexMapsLoader = new Promise((resolve, reject) => {
    const existingMaps = (window as unknown as {
      ymaps3?: typeof import("@yandex/ymaps3-types");
    }).ymaps3;
    if (existingMaps) {
      existingMaps.ready.then(resolve, reject);
      return;
    }

    const script = document.createElement("script");
    script.src = `https://api-maps.yandex.ru/v3/?apikey=${encodeURIComponent(apiKey)}&lang=${appConfig.regional.mapLocale}`;
    script.async = true;
    script.onload = () => ymaps3.ready.then(resolve, reject);
    script.onerror = () => reject(new Error("Yandex Maps script failed to load"));
    document.head.append(script);
  });

  return yandexMapsLoader;
}

type YandexServicesMapProps = {
  services: AutoServicePoint[];
  selectedId: string | null;
  selectionVersion: number;
  onSelect: (id: string) => void;
};

export default function YandexServicesMap({ services, selectedId, selectionVersion, onSelect }: YandexServicesMapProps) {
  const apiKey = process.env.NEXT_PUBLIC_YANDEX_MAPS_API_KEY;
  const containerRef = useRef<HTMLDivElement>(null);
  const mapRef = useRef<YMap | null>(null);
  const markersRef = useRef<YMapMarker[]>([]);
  const coordinatesRef = useRef(new globalThis.Map<string, [number, number]>());
  const [error, setError] = useState("");
  const [isMapReady, setIsMapReady] = useState(false);

  useEffect(() => {
    if (!apiKey || !containerRef.current) return;
    let cancelled = false;

    loadYandexMaps(apiKey)
      .then(() => {
        if (cancelled || !containerRef.current || mapRef.current) return;
        const { YMap, YMapDefaultSchemeLayer, YMapDefaultFeaturesLayer } = ymaps3;
        mapRef.current = new YMap(
          containerRef.current,
          {
            location: {
              center: [appConfig.regional.defaultMapCenter.longitude, appConfig.regional.defaultMapCenter.latitude],
              zoom: appConfig.regional.defaultMapCenter.zoom,
            },
            showScaleInCopyrights: true,
          },
          [new YMapDefaultSchemeLayer({}), new YMapDefaultFeaturesLayer({})],
        );
        setIsMapReady(true);
      })
      .catch(() => {
        if (!cancelled) setError("Не удалось загрузить Яндекс Карту. Проверьте ключ и HTTP Referer.");
      });

    const coordinatesById = coordinatesRef.current;
    return () => {
      cancelled = true;
      mapRef.current?.destroy();
      mapRef.current = null;
      markersRef.current = [];
      coordinatesById.clear();
    };
  }, [apiKey]);

  useEffect(() => {
    const map = mapRef.current;
    if (!map) return;

    for (const marker of markersRef.current) map.removeChild(marker);
    markersRef.current = [];
    coordinatesRef.current.clear();

    for (const point of services) {
      const element = document.createElement("button");
      element.type = "button";
      element.className = YANDEX_MARKER_CLASSES[point.category];
      element.title = displayName(point);
      element.dataset.serviceId = point.id;
      element.setAttribute("aria-label", displayName(point));
      element.addEventListener("click", () => onSelect(point.id));

      const marker = new ymaps3.YMapMarker(
        { coordinates: [point.longitude, point.latitude] },
        element,
      );
      map.addChild(marker);
      markersRef.current.push(marker);
      coordinatesRef.current.set(point.id, [point.longitude, point.latitude]);
    }

    if (services.length > 0) {
      const longitudes = services.map((point) => point.longitude);
      const latitudes = services.map((point) => point.latitude);
      const bounds: LngLatBounds = [
        [Math.min(...longitudes), Math.min(...latitudes)],
        [Math.max(...longitudes), Math.max(...latitudes)],
      ];
      map.update({ location: { bounds, duration: 200 } });
    }
  }, [isMapReady, services, onSelect]);

  useEffect(() => {
    if (!selectedId || !mapRef.current) return;
    const coordinates = coordinatesRef.current.get(selectedId);
    if (coordinates) {
      mapRef.current.setLocation({
        center: coordinates,
        zoom: Math.max(mapRef.current.zoom, SELECTED_ZOOM),
        duration: 300,
      });
    }
  }, [isMapReady, selectedId, selectionVersion]);

  if (!apiKey) {
    return (
      <div className="services-map grid h-full min-h-[320px] place-content-center gap-2 bg-[#e9ebe3] p-8 text-center text-sm text-muted">
        <strong className="text-ink">Нужен ключ Яндекс JS API 3.0</strong>
        <span>Задайте NEXT_PUBLIC_YANDEX_MAPS_API_KEY и пересоберите web.</span>
        <span>В кабинете Яндекса разрешите HTTP Referer: localhost.</span>
      </div>
    );
  }

  return (
    <div className="relative h-full min-h-[320px] w-full">
      <div ref={containerRef} className="services-map h-full min-h-[320px] w-full bg-[#e9ebe3]" role="region" aria-label="Точки обслуживания на Яндекс Карте" />
      {error && <div className="absolute inset-0 grid place-content-center bg-canvas p-8 text-center text-sm text-brand-dark" role="alert">{error}</div>}
    </div>
  );
}
