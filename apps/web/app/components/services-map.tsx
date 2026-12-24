"use client";

import L from "leaflet";
import { appConfig } from "../../config/app";
import "leaflet/dist/leaflet.css";
import { useEffect, useRef } from "react";
import {
  CATEGORY_LABELS,
  displayName,
  formatAddress,
  formatDistance,
  type AutoServicePointListItem,
} from "../../lib/auto-service-points";

const MARKER_COLORS = {
  car_repair: "#9e1b32",
  car_wash: "#256b78",
  tyres: "#8a5a18",
  vehicle_inspection: "#6d3ba8",
  car_detailing: "#c44b62",
} as const;

const POPUP_LINK_CLASS = "w-fit font-semibold text-brand no-underline hover:text-brand-dark hover:underline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand";
const SELECTED_ZOOM = 14;

type ServicesMapProps = {
  services: AutoServicePointListItem[];
  selectedId: string | null;
  selectionVersion: number;
  onSelect: (id: string) => void;
};

function safeExternalUrl(value: string): string | null {
  try {
    const url = new URL(value);
    return url.protocol === "http:" || url.protocol === "https:" ? url.href : null;
  } catch {
    return null;
  }
}

function popupContent(point: AutoServicePointListItem): HTMLElement {
  const container = document.createElement("div");
  container.className = "map-popup grid gap-1.5 font-sans text-sm leading-relaxed text-ink";

  const title = document.createElement("strong");
  title.className = "text-sm font-extrabold text-ink";
  title.textContent = displayName(point);
  container.append(title);

  const category = document.createElement("div");
  category.className = "text-xs font-semibold text-muted";
  category.textContent = CATEGORY_LABELS[point.category];
  container.append(category);

  if (point.address) {
    const address = document.createElement("div");
    address.className = "max-w-56 text-xs text-muted";
    address.textContent = formatAddress(point.address, point.city);
    container.append(address);
  }

  const distance = formatDistance(point.distance_meters);
  if (distance) {
    const distanceElement = document.createElement("div");
    distanceElement.className = "text-xs font-semibold text-ink";
    distanceElement.textContent = `≈ ${distance} от выбранной точки`;
    container.append(distanceElement);
  }

  if (point.phone) {
    const phone = document.createElement("a");
    phone.className = POPUP_LINK_CLASS;
    phone.href = `tel:${point.phone.replace(/[^+\d]/g, "")}`;
    phone.textContent = point.phone;
    container.append(phone);
  }

  const details = document.createElement("a");
  details.className = POPUP_LINK_CLASS;
  details.href = `/services/${point.id}`;
  details.textContent = "Открыть карточку";
  container.append(details);

  const website = safeExternalUrl(point.website);
  if (website) {
    const link = document.createElement("a");
    link.className = POPUP_LINK_CLASS;
    link.href = website;
    link.target = "_blank";
    link.rel = "noreferrer";
    link.textContent = "Сайт организации";
    container.append(link);
  }

  const source = safeExternalUrl(point.source_url);
  if (source) {
    const link = document.createElement("a");
    link.className = POPUP_LINK_CLASS;
    link.href = source;
    link.target = "_blank";
    link.rel = "noreferrer";
    link.textContent = "Источник данных";
    container.append(link);
  }

  return container;
}

export default function ServicesMap({ services, selectedId, selectionVersion, onSelect }: ServicesMapProps) {
  const containerRef = useRef<HTMLDivElement>(null);
  const mapRef = useRef<L.Map | null>(null);
  const markersRef = useRef<L.LayerGroup | null>(null);
  const markersByIdRef = useRef(new globalThis.Map<string, L.CircleMarker>());

  useEffect(() => {
    if (!containerRef.current || mapRef.current) return;

    const { latitude, longitude, zoom } = appConfig.regional.defaultMapCenter;
    const map = L.map(containerRef.current).setView([latitude, longitude], zoom);
    L.tileLayer("https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png", {
      maxZoom: 19,
      attribution: '&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap contributors</a>',
    }).addTo(map);
    markersRef.current = L.layerGroup().addTo(map);
    mapRef.current = map;
    const markersById = markersByIdRef.current;
    const resizeObserver = new ResizeObserver(() => map.invalidateSize());
    resizeObserver.observe(containerRef.current);

    return () => {
      resizeObserver.disconnect();
      map.remove();
      mapRef.current = null;
      markersRef.current = null;
      markersById.clear();
    };
  }, []);

  useEffect(() => {
    const map = mapRef.current;
    const markers = markersRef.current;
    if (!map || !markers) return;

    markers.clearLayers();
    markersByIdRef.current.clear();

    for (const point of services) {
      const marker = L.circleMarker([point.latitude, point.longitude], {
        radius: 8,
        color: "#ffffff",
        weight: 3,
        fillColor: MARKER_COLORS[point.category],
        fillOpacity: 0.95,
      });
      marker.bindPopup(popupContent(point));
      marker.on("click", () => onSelect(point.id));
      marker.addTo(markers);
      markersByIdRef.current.set(point.id, marker);
    }

    if (services.length > 0) {
      const bounds = L.latLngBounds(
        services.map((point) => [point.latitude, point.longitude] as [number, number]),
      );
      map.fitBounds(bounds, { padding: [28, 28], maxZoom: 14 });
    }
  }, [services, onSelect]);

  useEffect(() => {
    if (!selectedId) return;
    const marker = markersByIdRef.current.get(selectedId);
    if (marker && mapRef.current) {
      mapRef.current.setView(marker.getLatLng(), Math.max(mapRef.current.getZoom(), SELECTED_ZOOM), { animate: true });
      marker.openPopup();
    }
  }, [selectedId, selectionVersion]);

  return (
    <div
      ref={containerRef}
      className="services-map h-full min-h-[320px] w-full bg-[#e9ebe3] font-sans"
      role="region"
      aria-label="Карта точек обслуживания автомобилей в городе"
    />
  );
}
