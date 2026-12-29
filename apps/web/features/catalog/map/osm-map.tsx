"use client";

import L from "leaflet";
import "leaflet/dist/leaflet.css";
import { useEffect, useRef } from "react";
import { appConfig } from "@/config/app";
import { displayName } from "@/lib/auto-service-points";
import { MARKER_COLORS, MAX_FIT_ZOOM, ORIGIN_COLOR, SELECTED_ZOOM, type ServicesMapProps } from "./map-types";

const MARKER = { radius: 8, weight: 2.5, color: "#ffffff" };
const REMOVE_DELAY_MS = 500;
const SELECTED_MARKER = { radius: 13, weight: 4, color: "#ffffff" };

export default function OsmMap({ points, updating, fitKey, selected, selectionVersion, origin, onSelect }: ServicesMapProps) {
  const containerRef = useRef<HTMLDivElement>(null);
  const mapRef = useRef<L.Map | null>(null);
  const layerRef = useRef<L.LayerGroup | null>(null);
  const markersRef = useRef(new Map<string, L.CircleMarker>());
  const fittedRef = useRef<string | null>(null);
  const selectedId = selected?.id ?? null;

  useEffect(() => {
    const container = containerRef.current;
    if (!container) return;
    // Its own element, so that a new map can start while the old one is still being removed.
    const element = document.createElement("div");
    element.className = "size-full";
    container.append(element);
    const { latitude, longitude, zoom } = appConfig.regional.defaultMapCenter;
    // Canvas keeps a thousand markers fast; the tolerance widens the touch target.
    const map = L.map(element, { renderer: L.canvas({ tolerance: 10 }) }).setView([latitude, longitude], zoom);
    L.tileLayer("https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png", {
      maxZoom: 19,
      attribution: '&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap contributors</a>',
    }).addTo(map);
    mapRef.current = map;
    layerRef.current = L.layerGroup().addTo(map);
    const markers = markersRef.current;
    const resizeObserver = new ResizeObserver(() => map.invalidateSize());
    resizeObserver.observe(element);

    return () => {
      resizeObserver.disconnect();
      element.remove();
      // remove() does not cancel a scheduled canvas frame or the end of a zoom animation (250 ms).
      window.setTimeout(() => map.remove(), REMOVE_DELAY_MS);
      mapRef.current = null;
      layerRef.current = null;
      fittedRef.current = null;
      markers.clear();
    };
  }, []);

  useEffect(() => {
    const map = mapRef.current;
    const layer = layerRef.current;
    if (!map || !layer || updating) return;

    layer.clearLayers();
    markersRef.current.clear();
    if (origin) {
      L.circleMarker([origin.latitude, origin.longitude], { radius: 6, weight: 3, color: ORIGIN_COLOR, fillColor: "#ffffff", fillOpacity: 1 })
        .bindTooltip("Точка поиска")
        .addTo(layer);
    }
    for (const point of points) {
      const marker = L.circleMarker([point.latitude, point.longitude], { ...MARKER, fillColor: MARKER_COLORS[point.category], fillOpacity: 1 });
      // As an element, not a string: Leaflet would parse a string as HTML.
      const tooltip = document.createElement("span");
      tooltip.textContent = displayName(point);
      marker.bindTooltip(tooltip, { direction: "top", offset: [0, -8] });
      marker.on("click", () => onSelect(point.id));
      marker.addTo(layer);
      markersRef.current.set(point.id, marker);
    }

    if (fittedRef.current !== fitKey) {
      fittedRef.current = fitKey;
      if (points.length > 0) {
        map.fitBounds(L.latLngBounds(points.map((point): L.LatLngTuple => [point.latitude, point.longitude])), { padding: [32, 32], maxZoom: MAX_FIT_ZOOM });
      } else if (origin) {
        map.setView([origin.latitude, origin.longitude], MAX_FIT_ZOOM);
      }
    }
  }, [points, updating, fitKey, origin, onSelect]);

  // Runs after the marker effect, so a selected point wins over the fitted view.
  useEffect(() => {
    if (!selectedId || updating) return;
    const marker = markersRef.current.get(selectedId);
    if (!marker) return;
    marker.setStyle(SELECTED_MARKER);
    marker.setRadius(SELECTED_MARKER.radius);
    marker.bringToFront();
    return () => {
      marker.setStyle(MARKER);
      marker.setRadius(MARKER.radius);
    };
  }, [selectedId, points, updating]);

  useEffect(() => {
    const map = mapRef.current;
    if (!map || !selected || updating) return;
    map.setView([selected.latitude, selected.longitude], Math.max(map.getZoom(), SELECTED_ZOOM));
  }, [selected, selectionVersion, updating]);

  return <div ref={containerRef} className="size-full bg-canvas" role="region" aria-label="Карта сервисов" />;
}
