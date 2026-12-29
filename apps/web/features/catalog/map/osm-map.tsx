"use client";

import L from "leaflet";
import "leaflet/dist/leaflet.css";
import { useEffect, useRef, useState } from "react";
import { appConfig } from "@/config/app";
import { displayName } from "@/lib/auto-service-points";
import type { CatalogItem } from "@/features/catalog/search-types";
import { MARKER_COLOR, SELECTED_MARKER_COLOR, MAX_FIT_ZOOM, ORIGIN_COLOR, SELECTED_ZOOM, markerPrice, type ServicesMapProps } from "./map-types";

const REMOVE_DELAY_MS = 500;
const DOT = { radius: 8, weight: 2.5, color: "#ffffff", fillColor: MARKER_COLOR };
const HOVERED_DOT = { ...DOT, radius: 11 };
const SELECTED_DOT = { radius: 13, weight: 4, color: "#ffffff", fillColor: SELECTED_MARKER_COLOR };
/** Room for one price label in pixels. Where labels would overlap, the later services stay dots. */
const LABEL = { width: 96, height: 32 };

type Look = "plain" | "hovered" | "selected";
type Marker = { layer: L.Marker | L.CircleMarker; look: (look: Look) => void };

function dot(point: L.LatLngTuple): Marker {
  const layer = L.circleMarker(point, { ...DOT, fillOpacity: 1 });
  return {
    layer,
    look: (look) => {
      const style = look === "selected" ? SELECTED_DOT : look === "hovered" ? HOVERED_DOT : DOT;
      layer.setStyle(style);
      layer.setRadius(style.radius);
      if (look !== "plain") layer.bringToFront();
    },
  };
}

function priceLabel(point: L.LatLngTuple, price: string, name: string): Marker {
  const label = document.createElement("span");
  label.className = "map-price";
  label.textContent = price;
  const layer = L.marker(point, { icon: L.divIcon({ html: label, className: "", iconSize: [0, 0] }), title: name, alt: `${name}, ${price}`, riseOnHover: true });
  return {
    layer,
    look: (look) => {
      label.dataset.look = look;
      layer.setZIndexOffset(look === "plain" ? 0 : 10_000);
    },
  };
}

/** Points come in the order of the results, so the best ones get their labels first. */
function labelled(map: L.Map, points: CatalogItem[]): Set<string> {
  const taken: L.Point[] = [];
  const result = new Set<string>();
  for (const point of points) {
    if (!markerPrice(point)) continue;
    const place = map.project([point.latitude, point.longitude]);
    if (taken.some((other) => Math.abs(other.x - place.x) < LABEL.width && Math.abs(other.y - place.y) < LABEL.height)) continue;
    taken.push(place);
    result.add(point.id);
  }
  return result;
}

export default function OsmMap({ points, updating, fitKey, initialPosition, selected, hoveredId, selectionVersion, origin, onSelect, onMove }: ServicesMapProps) {
  const containerRef = useRef<HTMLDivElement>(null);
  const mapRef = useRef<L.Map | null>(null);
  const layerRef = useRef<L.LayerGroup | null>(null);
  const markersRef = useRef(new Map<string, Marker>());
  const fittedRef = useRef<string | null | undefined>(undefined);
  const initialRef = useRef(initialPosition);
  /** The choice that is already centred: new points must not pull the map back to it. */
  const centredRef = useRef("");
  /** The visitor has touched the map since the page last moved it. */
  const touchedRef = useRef(false);
  const onMoveRef = useRef(onMove);
  const [zoom, setZoom] = useState<number | null>(null);
  const selectedId = selected?.id ?? null;

  useEffect(() => { onMoveRef.current = onMove; }, [onMove]);

  useEffect(() => {
    const container = containerRef.current;
    if (!container) return;
    // Its own element, so that a new map can start while the old one is still being removed.
    const element = document.createElement("div");
    element.className = "size-full";
    container.append(element);
    const { latitude, longitude, zoom } = initialRef.current ?? appConfig.regional.defaultMapCenter;
    // Canvas keeps a thousand markers fast; the tolerance widens the touch target.
    const map = L.map(element, { renderer: L.canvas({ tolerance: 10 }) }).setView([latitude, longitude], zoom);
    L.tileLayer("https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png", {
      maxZoom: 19,
      attribution: '&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap contributors</a>',
    }).addTo(map);
    const touch = () => { touchedRef.current = true; };
    for (const name of ["pointerdown", "wheel", "keydown"]) element.addEventListener(name, touch, { capture: true, passive: true });
    map.on("moveend", () => {
      const center = map.getCenter();
      const bounds = map.getBounds();
      onMoveRef.current({
        position: { latitude: center.lat, longitude: center.lng, zoom: map.getZoom() },
        area: { south: bounds.getSouth(), west: bounds.getWest(), north: bounds.getNorth(), east: bounds.getEast() },
        byUser: touchedRef.current,
      });
    });
    map.on("zoomend", () => setZoom(map.getZoom()));
    mapRef.current = map;
    layerRef.current = L.layerGroup().addTo(map);
    const markers = markersRef.current;
    const resizeObserver = new ResizeObserver(() => {
      // Hidden behind the list on a phone: an empty view must not become the searched area.
      if (element.offsetWidth === 0 || element.offsetHeight === 0) return;
      touchedRef.current = false;
      map.invalidateSize();
    });
    resizeObserver.observe(element);

    return () => {
      resizeObserver.disconnect();
      element.remove();
      // remove() does not cancel a scheduled canvas frame or the end of a zoom animation (250 ms).
      window.setTimeout(() => map.remove(), REMOVE_DELAY_MS);
      mapRef.current = null;
      layerRef.current = null;
      fittedRef.current = undefined;
      centredRef.current = "";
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
    const withPrice = labelled(map, points);
    for (const point of points) {
      const place: L.LatLngTuple = [point.latitude, point.longitude];
      const price = withPrice.has(point.id) ? markerPrice(point) : null;
      const marker = price ? priceLabel(place, price, displayName(point)) : dot(place);
      // As an element, not a string: Leaflet would parse a string as HTML.
      const tooltip = document.createElement("span");
      tooltip.textContent = displayName(point);
      marker.layer.bindTooltip(tooltip, { direction: "top", offset: [0, price ? -18 : -8] });
      marker.layer.on("click", () => onSelect(point.id));
      marker.layer.addTo(layer);
      markersRef.current.set(point.id, marker);
    }
  }, [points, updating, origin, onSelect, zoom]);

  useEffect(() => {
    const map = mapRef.current;
    if (!map || updating || fittedRef.current === fitKey) return;
    const restored = fittedRef.current === undefined && initialRef.current !== null;
    fittedRef.current = fitKey;
    if (restored || fitKey === null) return;
    touchedRef.current = false;
    if (points.length > 0) {
      map.fitBounds(L.latLngBounds(points.map((point): L.LatLngTuple => [point.latitude, point.longitude])), { padding: [32, 32], maxZoom: MAX_FIT_ZOOM });
    } else if (origin) {
      map.setView([origin.latitude, origin.longitude], MAX_FIT_ZOOM);
    }
  }, [points, updating, fitKey, origin]);

  // After the marker effect, which draws every marker plain.
  useEffect(() => {
    if (updating) return;
    const markers = markersRef.current;
    if (hoveredId) markers.get(hoveredId)?.look("hovered");
    if (selectedId) markers.get(selectedId)?.look("selected");
    return () => {
      if (hoveredId) markers.get(hoveredId)?.look("plain");
      if (selectedId) markers.get(selectedId)?.look("plain");
    };
  }, [selectedId, hoveredId, points, updating, origin, onSelect, zoom]);

  // Runs after the fitting, so a selected point wins over the fitted view.
  useEffect(() => {
    const map = mapRef.current;
    if (!map || !selected || updating) return;
    // The map came back where it was left: the service is already in view.
    if (selectionVersion === 0 && initialRef.current) return;
    const choice = `${selected.id}:${selectionVersion}`;
    if (centredRef.current === choice) return;
    centredRef.current = choice;
    touchedRef.current = false;
    map.setView([selected.latitude, selected.longitude], Math.max(map.getZoom(), SELECTED_ZOOM));
  }, [selected, selectionVersion, updating]);

  return <div ref={containerRef} className="size-full bg-canvas" role="region" aria-label="Карта сервисов" />;
}
