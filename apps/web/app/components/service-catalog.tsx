"use client";

import { appConfig } from "../../config/app";

import dynamic from "next/dynamic";
import Image from "next/image";
import Link from "next/link";
import { useCallback, useDeferredValue, useEffect, useMemo, useState } from "react";
import {
  CATALOG_CATEGORIES,
  CATEGORY_LABELS,
  PRICE_CATEGORY_LABELS,
  bookingModeLabel,
  displayName,
  formatAddress,
  formatDistance,
  formatPriceCategory,
  type AutoServicePoint,
  type AutoServicePointCategory,
  type AutoServicePointListItem,
  type AutoServicePointListResponse,
  type ServiceTag,
  type SpecializationTagListResponse,
  type VehicleMakeListResponse,
} from "../../lib/auto-service-points";
import UiIcon, { type IconName } from "./ui-icon";
import VerificationBadge from "./verification-badge";
import { OpeningHoursSummary } from "./opening-hours";
import ServiceLogo from "./service-logo";
import FavoriteButton from "./favorite-button";
import { useFavorites } from "./use-favorites";
import { servicePointImageUrl } from "../../lib/service-point-image";

type GeoFilter = {
  latitude: string;
  longitude: string;
  radiusMeters: number;
};

type GeolocationStatus = "idle" | "locating" | "located" | "denied" | "unavailable";

const ServicesMap = dynamic(() => import("./services-map"), {
  ssr: false,
  loading: () => (
    <div className="services-map grid h-full min-h-[320px] place-content-center gap-2 bg-[#e9ebe3] p-8 text-center text-sm text-muted" role="status">
      Загружаем карту…
    </div>
  ),
});

const YandexServicesMap = dynamic(() => import("./yandex-services-map"), {
  ssr: false,
  loading: () => (
    <div className="services-map grid h-full min-h-[320px] place-content-center gap-2 bg-[#e9ebe3] p-8 text-center text-sm text-muted" role="status">
      Загружаем Яндекс Карту…
    </div>
  ),
});

const CATEGORY_ICONS: Record<AutoServicePointCategory, IconName> = {
  car_repair: "wrench",
  car_wash: "car",
  tyres: "history",
  vehicle_inspection: "calendar",
  car_detailing: "plus",
};

const PRIMARY_BUTTON =
  "inline-flex min-h-11 items-center justify-center gap-2 rounded-xl border border-brand bg-brand px-5 py-2.5 text-center text-sm font-bold text-white no-underline transition hover:border-brand-dark hover:bg-brand-dark focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand disabled:cursor-not-allowed disabled:border-line disabled:bg-line disabled:text-muted";
const SECONDARY_BUTTON =
  "inline-flex min-h-11 items-center justify-center gap-2 rounded-xl border border-line bg-white px-5 py-2.5 text-center text-sm font-bold text-ink no-underline transition hover:border-brand/30 hover:bg-brand-soft hover:text-brand-dark focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand";
const QUIET_BUTTON =
  "inline-flex min-h-10 items-center justify-center gap-2 rounded-xl border border-line bg-white px-3.5 py-2 text-sm font-semibold text-ink transition hover:border-brand/30 hover:bg-brand-soft hover:text-brand-dark focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand disabled:cursor-not-allowed disabled:bg-canvas disabled:text-muted";
const FILTER_INPUT =
  "min-h-11 w-full rounded-xl border border-line bg-white px-3.5 py-2.5 text-sm font-normal text-ink outline-none transition placeholder:text-muted focus:border-brand focus:ring-2 focus:ring-brand/20";
const RADIUS_OPTIONS = ["1", "3", "5", "10", "25", "50"];
const WORK_FILTER_GROUPS = [
  { level: "basic", label: "Базовые работы" },
  { level: "specialized", label: "Профильные работы" },
] as const;

function makeGeoFilter(latitude: string, longitude: string, radiusKm: string): { filter: GeoFilter | null; error: string } {
  if (!latitude.trim() || !longitude.trim()) {
    return { filter: null, error: "Укажите широту и долготу или определите местоположение." };
  }
  const lat = Number(latitude);
  const lng = Number(longitude);
  const radius = Number(radiusKm);
  if (!Number.isFinite(lat) || lat < -90 || lat > 90) {
    return { filter: null, error: "Широта должна быть числом от −90 до 90." };
  }
  if (!Number.isFinite(lng) || lng < -180 || lng > 180) {
    return { filter: null, error: "Долгота должна быть числом от −180 до 180." };
  }
  if (!Number.isFinite(radius) || radius <= 0 || radius > 100) {
    return { filter: null, error: "Радиус должен быть больше 0 и не больше 100 км." };
  }
  const radiusMeters = Math.round(radius * 1000);
  if (radiusMeters < 1) {
    return { filter: null, error: "Радиус должен быть не меньше 1 метра." };
  }
  return {
    filter: { latitude: String(lat), longitude: String(lng), radiusMeters },
    error: "",
  };
}

function isCategory(value: string): value is AutoServicePointCategory {
  return (CATALOG_CATEGORIES as string[]).includes(value);
}

function SearchIcon({ className = "h-5 w-5" }: { className?: string }) {
  return (
    <svg className={className} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" aria-hidden="true">
      <circle cx="11" cy="11" r="7" />
      <path d="m20 20-4-4" />
    </svg>
  );
}

function MapPinIcon({ className = "h-5 w-5" }: { className?: string }) {
  return (
    <svg className={className} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
      <path d="M20 10c0 5-8 11-8 11S4 15 4 10a8 8 0 1 1 16 0Z" />
      <circle cx="12" cy="10" r="2.5" />
    </svg>
  );
}

function SlidersIcon() {
  return (
    <svg className="h-4 w-4 shrink-0" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" aria-hidden="true">
      <path d="M4 6h16M4 12h16M4 18h16M8 4v4M16 10v4M10 16v4" />
    </svg>
  );
}

function ActiveFilter({ label, onRemove, title }: { label: string; onRemove: () => void; title?: string }) {
  return (
    <li>
      <button
        type="button"
        className="inline-flex min-h-8 items-center gap-1.5 rounded-full border border-brand/20 bg-white px-3 py-1 text-xs font-semibold text-brand-dark transition hover:border-brand focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand"
        onClick={onRemove}
        aria-label={`Убрать фильтр ${label}`}
        title={title}
      >
        {label}<span className="text-base leading-none" aria-hidden="true">×</span>
      </button>
    </li>
  );
}

function CatalogServiceCard({
  point,
  selected,
  favorite,
  favoritePending,
  favoritesDisabled,
  favoriteError,
  onToggleFavorite,
  onShowOnMap,
}: {
  point: AutoServicePointListItem;
  selected: boolean;
  favorite: boolean;
  favoritePending: boolean;
  favoritesDisabled: boolean;
  favoriteError?: string;
  onToggleFavorite: (pointId: string) => void;
  onShowOnMap: (pointId: string) => void;
}) {
  const name = displayName(point);
  const distance = formatDistance(point.distance_meters);
  const specializations = point.tags.filter((tag) => tag.kind !== "vehicle_make");
  const vehicleMakes = point.tags.filter((tag) => tag.kind === "vehicle_make");
  const phone = point.phone.replace(/[^+\d]/g, "");

  return (
    <article className={selected
      ? "relative rounded-2xl border border-brand bg-white p-4 shadow-card outline-1 outline-brand sm:p-5"
      : "relative rounded-2xl border border-line bg-white p-4 shadow-sm transition hover:border-brand/25 hover:shadow-card sm:p-5"}
    >
      <FavoriteButton
        pointId={point.id}
        serviceName={name}
        isFavorite={favorite}
        isPending={favoritePending}
        disabled={favoritesDisabled}
        error={favoriteError}
        className="absolute right-3 top-3 z-10"
        onToggle={onToggleFavorite}
      />
      <div className="point-card__body flex-col gap-4 sm:flex-row sm:gap-5">
        <div className="shrink-0">
          <ServiceLogo name={name} imageUrl={servicePointImageUrl(point.image_url) ?? ""} compact />
        </div>
        <div className="min-w-0 flex-1 pr-0 sm:pr-10">
          <div className="flex flex-wrap items-center gap-2 pr-11 sm:pr-0">
            <span className="inline-flex min-h-6 items-center rounded-full bg-canvas px-2.5 py-1 text-[11px] font-bold text-muted">{CATEGORY_LABELS[point.category]}</span>
            {point.verification_status === "verified" && <VerificationBadge />}
          </div>
          <h3 className="mt-2 break-words pr-11 text-xl font-extrabold leading-tight tracking-[-0.025em] text-ink sm:pr-0">
            <Link className="transition hover:text-brand focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-brand" href={`/services/${point.id}`}>{name}</Link>
          </h3>
          <div className="mt-2 flex flex-wrap items-start gap-x-3 gap-y-1 text-sm leading-relaxed text-muted">
            <p className="flex min-w-0 items-start gap-1.5">
              <MapPinIcon className="mt-0.5 h-4 w-4 shrink-0" />
              <span>{formatAddress(point.address, point.city) || "Адрес не указан"}</span>
            </p>
            {distance && (
              <span className="whitespace-nowrap font-semibold text-ink" title="Расстояние по прямой от выбранной точки">
                ≈ {distance}
              </span>
            )}
          </div>
          <div className="mt-2 flex flex-wrap gap-x-4 gap-y-1 text-xs text-muted">
            <OpeningHoursSummary
              openingHours={point.opening_hours}
              rules={point.opening_hours_rules}
              fallback={point.phone ? "Часы уточняйте по телефону" : "Часы работы не указаны"}
            />
            {point.phone && <a className="break-all text-muted no-underline hover:text-brand hover:underline" href={`tel:${phone}`}>{point.phone}</a>}
          </div>
          {specializations.length > 0 && (
            <ul className="mt-3 flex flex-wrap gap-1.5" aria-label="Специализации сервиса">
              {specializations.slice(0, 3).map((tag) => <li key={tag.slug} className="rounded-lg bg-brand-soft px-2.5 py-1 text-[11px] font-semibold text-brand-dark">{tag.name_ru}</li>)}
              {specializations.length > 3 && <li className="rounded-lg bg-canvas px-2.5 py-1 text-[11px] text-muted">+{specializations.length - 3}</li>}
            </ul>
          )}
          {vehicleMakes.length > 0 && (
            <ul className="mt-2 flex flex-wrap items-center gap-1.5" aria-label="Обслуживаемые марки">
              <li className="mr-0.5 text-[11px] font-semibold text-muted">Марки:</li>
              {vehicleMakes.slice(0, 3).map((tag) => <li key={tag.slug} className="rounded-lg bg-canvas px-2.5 py-1 text-[11px] font-semibold text-ink">{tag.name_ru}</li>)}
              {vehicleMakes.length > 3 && <li className="rounded-lg bg-canvas px-2.5 py-1 text-[11px] text-muted">+{vehicleMakes.length - 3}</li>}
            </ul>
          )}
          <div className="mt-3 flex flex-wrap gap-x-2 gap-y-1 text-xs leading-relaxed text-muted">
            {point.price_category && <span className="font-semibold text-ink">{formatPriceCategory(point.price_category)}</span>}
            <strong className="font-bold text-brand-dark">{bookingModeLabel(point.booking_mode)}</strong>
          </div>
          {point.quality_flags.includes("possible_duplicate") && <p className="mt-2 text-xs text-amber-700">Возможен дубль — данные проверяются</p>}
        </div>
      </div>
      <div className="mt-4 flex flex-wrap items-center gap-2 border-t border-line pt-4">
        {point.booking_mode !== "none" ? (
          <Link className={`${PRIMARY_BUTTON} flex-1 sm:flex-none`} href={`/services/${point.id}/booking`}>Записаться</Link>
        ) : point.phone ? (
          <a className={`${PRIMARY_BUTTON} flex-1 sm:flex-none`} href={`tel:${phone}`}>Позвонить</a>
        ) : null}
        <Link className={`${SECONDARY_BUTTON} flex-1 sm:flex-none`} href={`/services/${point.id}`}>Подробнее</Link>
        <button type="button" className="ml-auto inline-flex min-h-11 items-center gap-1.5 rounded-lg px-2 text-xs font-bold text-muted underline decoration-line underline-offset-4 transition hover:text-brand focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand" onClick={() => onShowOnMap(point.id)}>
          <MapPinIcon className="h-4 w-4" />На карте
        </button>
      </div>
    </article>
  );
}

export default function ServiceCatalog() {
  const [query, setQuery] = useState("");
  const deferredQuery = useDeferredValue(query);
  const [categories, setCategories] = useState<AutoServicePointCategory[]>([]);
  const [availableTags, setAvailableTags] = useState<ServiceTag[]>([]);
  const [selectedTags, setSelectedTags] = useState<string[]>([]);
  const [tagsLoading, setTagsLoading] = useState(true);
  const [tagsError, setTagsError] = useState(false);
  const [tagsReloadIndex, setTagsReloadIndex] = useState(0);
  const [availableMakes, setAvailableMakes] = useState<ServiceTag[]>([]);
  const [selectedMakes, setSelectedMakes] = useState<string[]>([]);
  const [makesLoading, setMakesLoading] = useState(true);
  const [makesError, setMakesError] = useState(false);
  const [makesReloadIndex, setMakesReloadIndex] = useState(0);
  const [latitude, setLatitude] = useState("");
  const [longitude, setLongitude] = useState("");
  const [radiusKm, setRadiusKm] = useState("5");
  const [geoFilter, setGeoFilter] = useState<GeoFilter | null>(null);
  const [geoError, setGeoError] = useState("");
  const [geolocationStatus, setGeolocationStatus] = useState<GeolocationStatus>("idle");
  const [hasPhone, setHasPhone] = useState(false);
  const [hasWebsite, setHasWebsite] = useState(false);
  const [hasAddress, setHasAddress] = useState(false);
  const [excludeDuplicates, setExcludeDuplicates] = useState(false);
  const [priceCategory, setPriceCategory] = useState<AutoServicePoint["price_category"]>("");
  const [openNow, setOpenNow] = useState(false);
  const [items, setItems] = useState<AutoServicePointListItem[]>([]);
  const [total, setTotal] = useState(0);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [selectedId, setSelectedId] = useState<string | null>(null);
  const [selectionVersion, setSelectionVersion] = useState(0);
  const [reloadIndex, setReloadIndex] = useState(0);
  const [mapProvider, setMapProvider] = useState<"osm" | "yandex">("yandex");
  const [mapVisible, setMapVisible] = useState(false);
  const [filtersVisible, setFiltersVisible] = useState(false);
  const [pagination, setPagination] = useState({ key: "", count: 24 });
  const [urlReady, setUrlReady] = useState(false);
  const favorites = useFavorites();
  const filtersKey = JSON.stringify([deferredQuery, categories, selectedTags, selectedMakes, hasPhone, hasWebsite, hasAddress, excludeDuplicates, priceCategory, openNow, geoFilter]);
  const visibleCount = pagination.key === filtersKey ? pagination.count : 24;
  const radiusOptions = Number(radiusKm) > 0 && Number(radiusKm) <= 100 && !RADIUS_OPTIONS.includes(radiusKm)
    ? [radiusKm, ...RADIUS_OPTIONS]
    : RADIUS_OPTIONS;
  const hasActiveFilters = Boolean(
    query.trim() || categories.length || selectedTags.length || selectedMakes.length || hasPhone || hasWebsite || hasAddress || excludeDuplicates || priceCategory || openNow || geoFilter,
  );

  useEffect(() => {
    function restoreFiltersFromUrl() {
      const params = new URLSearchParams(window.location.search);
      setQuery(params.get("q") ?? "");
      setCategories(params.getAll("category").flatMap((value) => value.split(",")).filter(isCategory));
      setSelectedTags(params.getAll("tag").flatMap((value) => value.split(",")).filter((value) => /^[a-z0-9]+(?:-[a-z0-9]+)*$/.test(value)));
      setSelectedMakes(params.getAll("make").flatMap((value) => value.split(",")).filter((value) => /^[a-z0-9]+(?:-[a-z0-9]+)*$/.test(value)));
      setHasPhone(params.get("has_phone") === "true" || params.get("has_phone") === "1");
      setHasWebsite(params.get("has_website") === "true" || params.get("has_website") === "1");
      setHasAddress(params.get("has_address") === "true" || params.get("has_address") === "1");
      setExcludeDuplicates(params.get("exclude_duplicates") === "true" || params.get("exclude_duplicates") === "1");
      setOpenNow(params.get("open_now") === "true" || params.get("open_now") === "1");
      const price = params.get("price_category") ?? "";
      setPriceCategory(price === "economy" || price === "medium" || price === "premium" ? price : "");

      const lat = params.get("lat") ?? "";
      const lng = params.get("lng") ?? "";
      const radius = params.get("radius");
      if (lat || lng || radius) {
        const radiusNumber = Number(radius);
        const nextRadiusKm = Number.isFinite(radiusNumber) ? String(radiusNumber / 1000) : "";
        const result = makeGeoFilter(lat, lng, nextRadiusKm);
        setLatitude(lat);
        setLongitude(lng);
        setRadiusKm(nextRadiusKm || "5");
        setGeoFilter(result.filter);
        setGeoError(result.filter ? "" : result.error);
        setGeolocationStatus(result.filter ? "located" : "idle");
      } else {
        setLatitude("");
        setLongitude("");
        setRadiusKm("5");
        setGeoFilter(null);
        setGeoError("");
        setGeolocationStatus("idle");
      }
    }

    const initialization = window.setTimeout(() => {
      restoreFiltersFromUrl();
      setUrlReady(true);
    }, 0);
    window.addEventListener("popstate", restoreFiltersFromUrl);
    return () => {
      window.clearTimeout(initialization);
      window.removeEventListener("popstate", restoreFiltersFromUrl);
    };
  }, []);

  useEffect(() => {
    if (!urlReady) return;
    const params = new URLSearchParams();
    if (query.trim()) params.set("q", query.trim());
    for (const category of categories) params.append("category", category);
    for (const tag of selectedTags) params.append("tag", tag);
    for (const make of selectedMakes) params.append("make", make);
    if (geoFilter) {
      params.set("lat", geoFilter.latitude);
      params.set("lng", geoFilter.longitude);
      params.set("radius", String(geoFilter.radiusMeters));
    }
    if (hasPhone) params.set("has_phone", "true");
    if (hasWebsite) params.set("has_website", "true");
    if (hasAddress) params.set("has_address", "true");
    if (excludeDuplicates) params.set("exclude_duplicates", "true");
    if (priceCategory) params.set("price_category", priceCategory);
    if (openNow) params.set("open_now", "true");
    const search = params.toString();
    const nextUrl = `${window.location.pathname}${search ? `?${search}` : ""}${window.location.hash}`;
    window.history.replaceState(window.history.state, "", nextUrl);
  }, [categories, excludeDuplicates, geoFilter, hasAddress, hasPhone, hasWebsite, openNow, priceCategory, query, selectedMakes, selectedTags, urlReady]);

  useEffect(() => {
    const controller = new AbortController();
    fetch("/api/specialization-tags", { signal: controller.signal })
      .then(async (response) => {
        if (!response.ok) throw new Error("request failed");
        return (await response.json()) as SpecializationTagListResponse;
      })
      .then((data) => {
        setAvailableTags(data.items);
        setTagsError(false);
        setTagsLoading(false);
      })
      .catch((reason: unknown) => {
        if (reason instanceof DOMException && reason.name === "AbortError") return;
        setAvailableTags([]);
        setTagsError(true);
        setTagsLoading(false);
      });
    return () => controller.abort();
  }, [tagsReloadIndex]);

  useEffect(() => {
    const controller = new AbortController();
    fetch("/api/vehicle-makes", { signal: controller.signal })
      .then(async (response) => {
        if (!response.ok) throw new Error("request failed");
        return (await response.json()) as VehicleMakeListResponse;
      })
      .then((data) => {
        setAvailableMakes(data.items);
        setMakesError(false);
        setMakesLoading(false);
      })
      .catch((reason: unknown) => {
        if (reason instanceof DOMException && reason.name === "AbortError") return;
        setAvailableMakes([]);
        setMakesError(true);
        setMakesLoading(false);
      });
    return () => controller.abort();
  }, [makesReloadIndex]);

  useEffect(() => {
    if (!urlReady) return;
    const controller = new AbortController();
    const params = new URLSearchParams({ limit: "1000" });
    if (deferredQuery.trim()) params.set("q", deferredQuery.trim());
    for (const category of categories) params.append("category", category);
    for (const tag of selectedTags) params.append("tag", tag);
    for (const make of selectedMakes) params.append("make", make);
    if (geoFilter) {
      params.set("lat", geoFilter.latitude);
      params.set("lng", geoFilter.longitude);
      params.set("radius", String(geoFilter.radiusMeters));
    }
    if (hasPhone) params.set("has_phone", "true");
    if (hasWebsite) params.set("has_website", "true");
    if (hasAddress) params.set("has_address", "true");
    if (excludeDuplicates) params.set("exclude_duplicates", "true");
    if (priceCategory) params.set("price_category", priceCategory);
    if (openNow) params.set("open_now", "true");

    fetch(`/api/auto-service-points?${params.toString()}`, { signal: controller.signal })
      .then(async (response) => {
        if (!response.ok) throw new Error("request failed");
        return (await response.json()) as AutoServicePointListResponse;
      })
      .then((data) => {
        setItems(data.items);
        setTotal(data.total);
        setError("");
        setLoading(false);
        setSelectedId((current) => current && data.items.some((item) => item.id === current) ? current : null);
      })
      .catch((reason: unknown) => {
        if (reason instanceof DOMException && reason.name === "AbortError") return;
        setItems([]);
        setTotal(0);
        setError("Не удалось загрузить каталог. Проверьте соединение и попробуйте ещё раз.");
        setLoading(false);
      });

    return () => controller.abort();
  }, [categories, deferredQuery, excludeDuplicates, geoFilter, hasAddress, hasPhone, hasWebsite, openNow, priceCategory, reloadIndex, selectedMakes, selectedTags, urlReady]);

  const selectedService = useMemo(
    () => items.find((item) => item.id === selectedId) ?? null,
    [items, selectedId],
  );
  const selectedServiceDistance = selectedService ? formatDistance(selectedService.distance_meters) : null;
  const visibleItems = items.slice(0, visibleCount);

  const handleSelect = useCallback((id: string) => {
    setSelectedId(id);
    setSelectionVersion((current) => current + 1);
    setMapVisible(true);
  }, []);

  function toggleCategory(category: AutoServicePointCategory) {
    setCategories((current) =>
      current.includes(category)
        ? current.filter((value) => value !== category)
        : [...current, category],
    );
  }

  function toggleTag(tag: string) {
    setSelectedTags((current) =>
      current.includes(tag) ? current.filter((value) => value !== tag) : [...current, tag],
    );
  }

  function toggleMake(make: string) {
    setSelectedMakes((current) =>
      current.includes(make) ? current.filter((value) => value !== make) : [...current, make],
    );
  }

  function applyGeoValues(nextLatitude: string, nextLongitude: string, nextRadiusKm: string) {
    const result = makeGeoFilter(nextLatitude, nextLongitude, nextRadiusKm);
    setGeoError(result.error);
    if (result.filter) setGeoFilter(result.filter);
  }

  function applyGeo(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    applyGeoValues(latitude, longitude, radiusKm);
  }

  function changeRadius(nextRadiusKm: string) {
    setRadiusKm(nextRadiusKm);
    if (geoFilter) {
      applyGeoValues(geoFilter.latitude, geoFilter.longitude, nextRadiusKm);
    }
  }

  function clearGeo() {
    setLatitude("");
    setLongitude("");
    setRadiusKm("5");
    setGeoFilter(null);
    setGeoError("");
    setGeolocationStatus("idle");
  }

  function useBrowserGeolocation() {
    const updatingExistingPoint = Boolean(geoFilter);
    if (!navigator.geolocation) {
      setGeolocationStatus("unavailable");
      setGeoError(updatingExistingPoint ? "Не удалось обновить точку. Сохранены прежние координаты и радиус." : "");
      return;
    }
    setGeolocationStatus("locating");
    setGeoError("");
    navigator.geolocation.getCurrentPosition(
      (position) => {
        const nextLatitude = position.coords.latitude.toFixed(6);
        const nextLongitude = position.coords.longitude.toFixed(6);
        setLatitude(nextLatitude);
        setLongitude(nextLongitude);
        setGeolocationStatus("located");
        applyGeoValues(nextLatitude, nextLongitude, radiusKm);
      },
      (positionError) => {
        setGeolocationStatus(positionError.code === positionError.PERMISSION_DENIED ? "denied" : "unavailable");
        if (updatingExistingPoint) {
          setGeoError("Не удалось обновить точку. Сохранены прежние координаты и радиус.");
        }
      },
      { enableHighAccuracy: false, timeout: 10000, maximumAge: updatingExistingPoint ? 0 : 300000 },
    );
  }

  function resetFilters() {
    setQuery("");
    setCategories([]);
    setSelectedTags([]);
    setSelectedMakes([]);
    setHasPhone(false);
    setHasWebsite(false);
    setHasAddress(false);
    setExcludeDuplicates(false);
    setPriceCategory("");
    setOpenNow(false);
    clearGeo();
  }

  function showResults(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    document.getElementById("catalog-results")?.scrollIntoView({ behavior: "smooth", block: "start" });
  }

  return (
    <div className="pb-16">
      <section className="relative mt-4 overflow-hidden rounded-[24px] bg-brand-deep text-white shadow-card sm:mt-5" aria-labelledby="home-title">
        <div className="pointer-events-none absolute -right-24 -top-32 h-80 w-80 rounded-full bg-brand/30 blur-3xl" aria-hidden="true" />
        <div className="relative grid items-center gap-5 px-5 py-6 sm:px-7 lg:grid-cols-[minmax(0,1fr)_220px] lg:px-8 lg:py-6">
          <div className="relative z-10">
            <p className="text-[11px] font-extrabold uppercase tracking-[0.14em] text-brand-soft">Автосервисы города в одном месте</p>
            <h1 id="home-title" className="mt-2 max-w-[680px] text-3xl font-extrabold leading-[1.08] tracking-[-0.04em] sm:text-4xl lg:text-[40px]">
              Забота о машине начинается здесь
            </h1>
            <p className="mt-2 max-w-[650px] text-sm leading-relaxed text-white/75 sm:text-base">
              Найдите сервис рядом, проверьте контакты и часы работы, выберите удобный способ записи.
            </p>

            <form className="mt-5 grid gap-2 rounded-2xl bg-white p-2 text-ink shadow-search sm:grid-cols-3 xl:grid-cols-[minmax(280px,1fr)_auto_auto_auto]" role="search" onSubmit={showResults}>
              <label className="flex min-h-14 min-w-0 items-center gap-3 rounded-xl border border-transparent px-3 transition hover:bg-slate-50 focus-within:border-slate-300 focus-within:bg-white focus-within:ring-2 focus-within:ring-slate-300/60 sm:col-span-3 xl:col-span-1">
                <span className="sr-only">Поиск по названию, услуге или адресу</span>
                <SearchIcon className="h-5 w-5 shrink-0 text-brand" />
                <span className="min-w-0 flex-1">
                  <span className="block text-[10px] font-extrabold uppercase tracking-[0.08em] text-muted">Что нужно сделать?</span>
                  <input
                    className="mt-0.5 w-full min-w-0 border-0 bg-transparent p-0 text-base text-ink outline-none placeholder:text-muted"
                    type="search"
                    value={query}
                    onChange={(event) => setQuery(event.target.value)}
                    placeholder="Услуга, название или адрес"
                    maxLength={200}
                  />
                </span>
              </label>
              <label
                className={geoFilter
                  ? "flex min-h-14 items-center gap-2 rounded-xl border border-line px-3 transition hover:border-slate-300 hover:bg-slate-50 focus-within:border-slate-400 focus-within:ring-2 focus-within:ring-slate-300/60"
                  : "flex min-h-14 cursor-not-allowed items-center gap-2 rounded-xl border border-line bg-canvas px-3 opacity-70"}
                title={geoFilter ? "Изменить радиус поиска" : "Сначала нажмите «Рядом со мной» или укажите координаты в фильтрах"}
              >
                <span className="shrink-0 text-xs font-semibold text-muted">Радиус</span>
                <select
                  className="min-h-10 min-w-0 flex-1 cursor-pointer bg-transparent py-1 text-base font-semibold text-ink outline-none disabled:cursor-not-allowed sm:text-sm"
                  value={radiusKm}
                  onChange={(event) => changeRadius(event.target.value)}
                  aria-label={geoFilter ? "Радиус поиска рядом" : "Радиус поиска: сначала определите местоположение"}
                  disabled={!geoFilter}
                >
                  {radiusOptions.map((value) => <option value={value} key={value}>{value} км</option>)}
                </select>
              </label>
              <button
                type="button"
                className="flex min-h-14 items-center justify-center gap-2 rounded-xl border border-line px-3 text-sm font-semibold transition hover:border-slate-300 hover:bg-slate-50 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-slate-600 disabled:cursor-not-allowed disabled:opacity-60"
                onClick={useBrowserGeolocation}
                disabled={geolocationStatus === "locating"}
                aria-label="Определить моё местоположение для поиска рядом"
              >
                <MapPinIcon className="h-5 w-5 shrink-0 text-brand" />
                <span>{geolocationStatus === "locating" ? "Определяем…" : geoFilter ? "Обновить точку" : "Рядом со мной"}</span>
              </button>
              <button className="inline-flex min-h-14 items-center justify-center gap-2 rounded-xl border border-brand bg-brand px-5 py-2.5 text-sm font-bold text-white transition hover:border-brand-dark hover:bg-brand-dark focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-slate-600" type="submit">
                <SearchIcon className="h-4 w-4" />Найти
              </button>
            </form>
            <div className="mt-2 min-h-4 text-xs text-white/70" aria-live="polite">
              {geolocationStatus === "located" && geoFilter && !geoError && <p>Точка поиска обновлена. Расстояния показаны по прямой.</p>}
              {(geolocationStatus === "denied" || geolocationStatus === "unavailable" || geoError) && (
                <p role="alert">{geoError || (geolocationStatus === "denied" ? "Доступ к геолокации запрещён. Введите координаты в фильтрах." : "Местоположение недоступно. Попробуйте ещё раз.")}</p>
              )}
            </div>
          </div>

          <div className="relative hidden min-h-[180px] items-end justify-center lg:flex">
            <div className="absolute inset-x-0 bottom-2 h-16 rounded-[50%] bg-black/20 blur-2xl" aria-hidden="true" />
            <Image
              className="relative h-auto w-full max-w-[205px] object-contain"
              src="/passat-mascot.webp"
              width={205}
              height={179}
              priority
              alt={`Маскот ${appConfig.domain} — красный Volkswagen Passat B3 машет рукой`}
            />
            <div className="absolute bottom-0 right-0 rounded-xl border border-white/15 bg-white/10 px-3 py-2 text-xs font-semibold text-white shadow-lg backdrop-blur-md">
              {loading && items.length === 0 ? "Загружаем каталог…" : `Сервисов: ${total}`}
            </div>
          </div>
        </div>
      </section>

      <fieldset className="mt-4 flex flex-wrap gap-2" aria-label="Категории сервисов">
        <legend className="sr-only">Категория сервиса</legend>
        {CATALOG_CATEGORIES.map((category) => {
          const active = categories.includes(category);
          return (
            <label key={category} className="min-w-0 cursor-pointer">
              <input
                className="peer sr-only"
                type="checkbox"
                checked={active}
                onChange={() => toggleCategory(category)}
              />
              <span className={active
                ? "flex min-h-10 items-center justify-center gap-2 rounded-xl border border-brand bg-brand-soft px-3 py-2 text-center text-xs font-extrabold text-brand-dark shadow-sm transition peer-focus-visible:outline-2 peer-focus-visible:outline-offset-2 peer-focus-visible:outline-brand"
                : "flex min-h-10 items-center justify-center gap-2 rounded-xl border border-line bg-white px-3 py-2 text-center text-xs font-bold text-ink shadow-sm transition hover:border-slate-300 hover:bg-slate-50 peer-focus-visible:outline-2 peer-focus-visible:outline-offset-2 peer-focus-visible:outline-brand"}
              >
                <UiIcon name={CATEGORY_ICONS[category]} size={18} className="shrink-0 text-brand" />
                <span>{CATEGORY_LABELS[category]}</span>
              </span>
            </label>
          );
        })}
      </fieldset>

      <section id="catalog-results" className="mt-6 scroll-mt-6" aria-labelledby="catalog-title">
        <div className="flex flex-wrap items-end justify-between gap-3">
          <div>
            <h2 id="catalog-title" className="text-2xl font-extrabold tracking-[-0.04em] text-ink sm:text-3xl">Автосервисы в городе</h2>
            <p className="mt-2 text-sm text-muted" aria-live="polite">
              {loading ? "Обновляем результаты…" : `Найдено: ${total}`} <span className="text-line" aria-hidden="true">•</span> Данные постепенно подтверждаются владельцами
            </p>
          </div>
          <p className="inline-flex min-h-8 items-center rounded-lg bg-white px-3 py-1.5 text-xs font-semibold text-muted">
            {geoFilter ? "Рекомендуемые с учётом расстояния" : "Сначала рекомендуемые"}
          </p>
        </div>

        <div className="mt-4 flex flex-wrap gap-2" aria-label="Быстрые фильтры">
          <button type="button" className={filtersVisible ? `${QUIET_BUTTON} border-brand bg-brand-soft text-brand-dark` : QUIET_BUTTON} onClick={() => setFiltersVisible((value) => !value)} aria-expanded={filtersVisible} aria-controls="advanced-filters">
            <SlidersIcon />{filtersVisible ? "Скрыть фильтры" : "Все фильтры"}
          </button>
          <button type="button" className={openNow ? `${QUIET_BUTTON} border-brand bg-brand-soft text-brand-dark` : QUIET_BUTTON} onClick={() => setOpenNow((value) => !value)} aria-pressed={openNow}>
            <span className="h-2 w-2 rounded-full bg-success" aria-hidden="true" />Открыто сейчас
          </button>
          <button type="button" className={geoFilter ? `${QUIET_BUTTON} border-brand bg-brand-soft text-brand-dark` : QUIET_BUTTON} onClick={useBrowserGeolocation} disabled={geolocationStatus === "locating"} aria-pressed={Boolean(geoFilter)} title={geoFilter ? "Запросить текущее местоположение ещё раз" : "Определить местоположение для поиска рядом"}>
            <MapPinIcon className="h-4 w-4" />{geolocationStatus === "locating" ? "Определяем…" : geoFilter ? "Обновить точку" : "Рядом со мной"}
          </button>
          <label className="relative" title={geoFilter ? "Изменить радиус поиска" : "Сначала определите местоположение"}>
            <span className="sr-only">Радиус поиска рядом</span>
            <select
              className="inline-flex min-h-10 cursor-pointer appearance-none rounded-xl border border-line bg-white px-3.5 py-2 pr-8 text-sm font-semibold text-ink transition hover:border-slate-300 hover:bg-slate-50 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-slate-600 disabled:cursor-not-allowed disabled:bg-canvas disabled:text-muted disabled:opacity-70"
              value={radiusKm}
              onChange={(event) => changeRadius(event.target.value)}
              aria-label={geoFilter ? "Радиус поиска рядом" : "Радиус поиска: сначала определите местоположение"}
              disabled={!geoFilter}
            >
              {radiusOptions.map((value) => <option value={value} key={value}>Радиус: {value} км</option>)}
            </select>
            <span className="pointer-events-none absolute right-3 top-1/2 -translate-y-1/2 text-xs" aria-hidden="true">⌄</span>
          </label>
          <label className="relative">
            <span className="sr-only">Ценовая категория</span>
            <select className={`${QUIET_BUTTON} appearance-none pr-9`} value={priceCategory} onChange={(event) => setPriceCategory(event.target.value as AutoServicePoint["price_category"])} aria-label="Ценовая категория">
              <option value="">Любая цена</option>
              {Object.entries(PRICE_CATEGORY_LABELS).map(([value, label]) => <option value={value} key={value}>{label}</option>)}
            </select>
            <span className="pointer-events-none absolute right-3 top-1/2 -translate-y-1/2 text-xs" aria-hidden="true">⌄</span>
          </label>
          <button type="button" className={`${QUIET_BUTTON} lg:hidden`} onClick={() => setMapVisible((value) => !value)} aria-expanded={mapVisible} aria-controls="catalog-map">
            <MapPinIcon className="h-4 w-4" />{mapVisible ? "Скрыть карту" : "Показать карту"}
          </button>
        </div>

        {filtersVisible && (
          <section id="advanced-filters" className="mt-4 grid gap-5 rounded-2xl border border-line bg-white p-4 shadow-sm sm:p-5" aria-label="Дополнительные фильтры">
            <fieldset className="flex flex-wrap gap-x-5 gap-y-3 border-0 p-0 text-sm text-muted">
              <legend className="sr-only">Параметры сервиса</legend>
              {[
                { checked: hasPhone, set: setHasPhone, label: "Есть телефон" },
                { checked: hasWebsite, set: setHasWebsite, label: "Есть сайт" },
                { checked: hasAddress, set: setHasAddress, label: "Есть адрес" },
                { checked: excludeDuplicates, set: setExcludeDuplicates, label: "Без возможных дублей" },
              ].map((option) => (
                <label key={option.label} className="inline-flex min-h-11 cursor-pointer items-center gap-2">
                  <input className="h-4 w-4 accent-brand" type="checkbox" checked={option.checked} onChange={(event) => option.set(event.target.checked)} />{option.label}
                </label>
              ))}
            </fieldset>

            <details className="overflow-hidden rounded-xl border border-line">
              <summary className="flex min-h-12 cursor-pointer items-center justify-between gap-4 px-4 py-3 text-sm font-bold text-ink focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand">
                <span>Марки автомобилей</span>
                <span className="text-xs font-normal text-muted">{selectedMakes.length > 0 ? `Выбрано: ${selectedMakes.length}` : "Выбрать"}</span>
              </summary>
              <div className="grid gap-3 border-t border-line p-4 text-sm text-muted">
                <p>Можно выбрать несколько марок. При одновременном выборе работы сервис должен соответствовать обоим условиям.</p>
                {makesLoading && <p role="status">Загружаем марки…</p>}
                {makesError && (
                  <div className="flex flex-wrap items-center gap-3 text-brand-dark" role="alert">
                    <span>Не удалось загрузить марки.</span>
                    <button type="button" className="rounded-lg border border-current px-2 py-1 text-xs font-bold" onClick={() => { setMakesLoading(true); setMakesReloadIndex((value) => value + 1); }}>Повторить</button>
                  </div>
                )}
                {!makesLoading && !makesError && availableMakes.length === 0 && <p>Марок пока нет.</p>}
                <div className="flex max-h-60 flex-wrap gap-2 overflow-y-auto p-0.5">
                  {availableMakes.map((make) => {
                    const active = selectedMakes.includes(make.slug);
                    return (
                      <label key={make.slug} className="cursor-pointer">
                        <input className="peer sr-only" type="checkbox" name="vehicle_make" value={make.slug} checked={active} onChange={() => toggleMake(make.slug)} />
                        <span className={active
                          ? "inline-flex min-h-9 items-center rounded-full border border-brand bg-brand-soft px-3 py-1.5 text-xs font-bold text-brand-dark peer-focus-visible:outline-2 peer-focus-visible:outline-offset-2 peer-focus-visible:outline-brand"
                          : "inline-flex min-h-9 items-center rounded-full border border-line bg-white px-3 py-1.5 text-xs text-ink transition hover:border-brand/40 peer-focus-visible:outline-2 peer-focus-visible:outline-offset-2 peer-focus-visible:outline-brand"}
                        >{make.name_ru}</span>
                      </label>
                    );
                  })}
                </div>
              </div>
            </details>

            <details className="overflow-hidden rounded-xl border border-line">
              <summary className="flex min-h-12 cursor-pointer items-center justify-between gap-4 px-4 py-3 text-sm font-bold text-ink focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand">
                <span>Виды работ</span>
                <span className="text-xs font-normal text-muted">{selectedTags.length > 0 ? `Выбрано: ${selectedTags.length}` : "Выбрать"}</span>
              </summary>
              <div className="grid gap-3 border-t border-line p-4 text-sm text-muted">
                <p>Можно выбрать несколько: подойдёт сервис хотя бы с одной из выбранных работ.</p>
                {tagsLoading && <p role="status">Загружаем специализации…</p>}
                {tagsError && (
                  <div className="flex flex-wrap items-center gap-3 text-brand-dark" role="alert">
                    <span>Не удалось загрузить специализации.</span>
                    <button type="button" className="rounded-lg border border-current px-2 py-1 text-xs font-bold" onClick={() => { setTagsLoading(true); setTagsReloadIndex((value) => value + 1); }}>Повторить</button>
                  </div>
                )}
                {!tagsLoading && !tagsError && availableTags.length === 0 && <p>Подтверждённых специализаций пока нет.</p>}
                <div className="grid gap-4">
                  {WORK_FILTER_GROUPS.map((group) => {
                    const tags = availableTags.filter((tag) => tag.level === group.level);
                    if (tags.length === 0) return null;
                    return (
                      <fieldset className="m-0 border-0 p-0" key={group.level}>
                        <legend className="mb-2 text-xs font-bold uppercase tracking-[0.06em] text-ink">{group.label}</legend>
                        <div className="flex max-h-52 flex-wrap gap-2 overflow-y-auto p-0.5">
                          {tags.map((tag) => {
                            const active = selectedTags.includes(tag.slug);
                            return (
                              <label key={tag.slug} className="cursor-pointer">
                                <input className="peer sr-only" type="checkbox" name="specialization" value={tag.slug} checked={active} onChange={() => toggleTag(tag.slug)} />
                                <span className={active
                                  ? "inline-flex min-h-9 items-center rounded-full border border-brand bg-brand-soft px-3 py-1.5 text-xs font-bold text-brand-dark peer-focus-visible:outline-2 peer-focus-visible:outline-offset-2 peer-focus-visible:outline-brand"
                                  : "inline-flex min-h-9 items-center rounded-full border border-line bg-white px-3 py-1.5 text-xs text-ink transition hover:border-brand/40 peer-focus-visible:outline-2 peer-focus-visible:outline-offset-2 peer-focus-visible:outline-brand"}
                                >{tag.name_ru}</span>
                              </label>
                            );
                          })}
                        </div>
                      </fieldset>
                    );
                  })}
                </div>
              </div>
            </details>

            <form className="grid gap-4 border-t border-line pt-5" onSubmit={applyGeo} noValidate>
              <div className="flex flex-wrap items-center justify-between gap-3">
                <div>
                  <strong className="text-sm text-ink">Поиск рядом</strong>
                  <p className="mt-1 text-xs text-muted">Радиус измеряется по прямой от указанной точки.</p>
                </div>
                <button type="button" className={QUIET_BUTTON} onClick={useBrowserGeolocation} disabled={geolocationStatus === "locating"}>
                  <MapPinIcon className="h-4 w-4 text-brand" />{geolocationStatus === "locating" ? "Определяем…" : geoFilter ? "Обновить местоположение" : "Моё местоположение"}
                </button>
              </div>
              <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-[1fr_1fr_1fr_auto] xl:items-end">
                <label className="grid gap-1.5 text-xs font-semibold text-muted">
                  <span>Широта</span>
                  <input className={FILTER_INPUT} name="lat" type="number" inputMode="decimal" step="any" min="-90" max="90" value={latitude} onChange={(event) => setLatitude(event.target.value)} placeholder={appConfig.regional.defaultMapCenter.latitude.toString()} />
                </label>
                <label className="grid gap-1.5 text-xs font-semibold text-muted">
                  <span>Долгота</span>
                  <input className={FILTER_INPUT} name="lng" type="number" inputMode="decimal" step="any" min="-180" max="180" value={longitude} onChange={(event) => setLongitude(event.target.value)} placeholder={appConfig.regional.defaultMapCenter.longitude.toString()} />
                </label>
                <label className="grid gap-1.5 text-xs font-semibold text-muted">
                  <span>Радиус, км</span>
                  <input className={FILTER_INPUT} name="radius_km" type="number" inputMode="decimal" step="any" min="0.001" max="100" value={radiusKm} onChange={(event) => setRadiusKm(event.target.value)} />
                </label>
                <div className="flex flex-wrap gap-2 sm:col-span-2 lg:col-span-3 xl:col-span-1">
                  <button type="submit" className={PRIMARY_BUTTON}>Показать рядом</button>
                  {(geoFilter || latitude || longitude) && <button type="button" className={QUIET_BUTTON} onClick={clearGeo}>Очистить</button>}
                </div>
              </div>
              <div className="text-xs text-muted" aria-live="polite">
                {geolocationStatus === "locating" && <span>Запрашиваем разрешение на геолокацию…</span>}
                {geolocationStatus === "located" && !geoError && <span className="text-success">Точка поиска обновлена. Радиус и расстояния применены.</span>}
                {geolocationStatus === "denied" && !geoError && <span>Доступ к геолокации запрещён. Разрешите его в настройках браузера или введите координаты вручную.</span>}
                {geolocationStatus === "unavailable" && !geoError && <span>Местоположение недоступно. Попробуйте ещё раз или введите координаты вручную.</span>}
                {geoError && <p className="mt-1 text-brand-dark" role="alert">{geoError}</p>}
              </div>
            </form>

            <button type="button" className="w-fit text-sm font-bold text-brand underline decoration-brand/30 underline-offset-4 hover:decoration-brand focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-brand" onClick={resetFilters}>Сбросить всё</button>
          </section>
        )}

        {hasActiveFilters && (
          <section className="mt-4 flex flex-wrap items-start gap-3 rounded-2xl border border-brand/15 bg-brand-soft p-3.5" aria-label="Активные фильтры">
            <span className="pt-1.5 text-xs font-extrabold text-brand-dark">Вы выбрали:</span>
            <ul className="flex min-w-0 flex-1 flex-wrap gap-2">
              {query.trim() && <ActiveFilter label={`Поиск: ${query.trim()}`} onRemove={() => setQuery("")} />}
              {categories.map((category) => <ActiveFilter key={category} label={CATEGORY_LABELS[category]} onRemove={() => toggleCategory(category)} />)}
              {selectedMakes.map((slug) => {
                const name = availableMakes.find((make) => make.slug === slug)?.name_ru ?? slug;
                return <ActiveFilter key={slug} label={`Марка: ${name}`} onRemove={() => toggleMake(slug)} />;
              })}
              {selectedTags.map((slug) => {
                const name = availableTags.find((tag) => tag.slug === slug)?.name_ru ?? slug;
                return <ActiveFilter key={slug} label={name} onRemove={() => toggleTag(slug)} />;
              })}
              {priceCategory && <ActiveFilter label={PRICE_CATEGORY_LABELS[priceCategory]} onRemove={() => setPriceCategory("")} />}
              {openNow && <ActiveFilter label="Сейчас открыто" onRemove={() => setOpenNow(false)} />}
              {hasPhone && <ActiveFilter label="Есть телефон" onRemove={() => setHasPhone(false)} />}
              {hasWebsite && <ActiveFilter label="Есть сайт" onRemove={() => setHasWebsite(false)} />}
              {hasAddress && <ActiveFilter label="Есть адрес" onRemove={() => setHasAddress(false)} />}
              {excludeDuplicates && <ActiveFilter label="Без возможных дублей" onRemove={() => setExcludeDuplicates(false)} />}
              {geoFilter && <ActiveFilter label={`До ${geoFilter.radiusMeters / 1000} км от точки`} title={`${geoFilter.latitude}, ${geoFilter.longitude}`} onRemove={clearGeo} />}
            </ul>
            <button type="button" className="min-h-8 text-xs font-bold text-brand-dark underline underline-offset-4" onClick={resetFilters}>Сбросить всё</button>
          </section>
        )}

        {favorites.status === "error" && (
          <div className="mt-4 flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-line bg-white p-4 text-sm text-muted" role="alert">
            <p>Не удалось загрузить избранное. Каталог доступен, а состояние сердечек можно запросить ещё раз.</p>
            <button type="button" className={QUIET_BUTTON} onClick={favorites.reload}>Повторить</button>
          </div>
        )}

        {error && (
          <div className="mt-4 flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-brand/20 bg-brand-soft p-4 text-sm text-brand-dark" role="alert">
            <p>{error}</p>
            <button type="button" className="rounded-lg border border-current px-3 py-2 text-xs font-bold" onClick={() => setReloadIndex((value) => value + 1)}>Повторить</button>
          </div>
        )}

        <div className="mt-4 grid items-start gap-5 lg:grid-cols-[minmax(0,1.08fr)_minmax(360px,0.92fr)]">
          <section className="min-w-0" aria-label="Результаты поиска" aria-busy={loading}>
            {loading && items.length === 0 && (
              <div className="grid min-h-56 place-content-center rounded-2xl border border-line bg-white p-8 text-center text-sm text-muted" role="status">Загружаем карточки…</div>
            )}
            {!loading && items.length === 0 && !error && (
              <div className="grid min-h-56 place-items-center rounded-2xl border border-line bg-white p-8 text-center text-muted">
                <div>
                  <strong className="text-xl text-ink">Ничего не найдено</strong>
                  <p className="mt-2 text-sm">Измените запрос или сбросьте часть фильтров.</p>
                  <button type="button" className={`${SECONDARY_BUTTON} mt-5`} onClick={resetFilters}>Сбросить фильтры</button>
                </div>
              </div>
            )}
            <ul className={loading && items.length > 0 ? "grid gap-4 opacity-60 transition-opacity" : "grid gap-4 transition-opacity"}>
              {visibleItems.map((point) => (
                <li key={point.id} className="min-w-0">
                  <CatalogServiceCard
                    point={point}
                    selected={point.id === selectedId}
                    favorite={favorites.favoriteIds.has(point.id)}
                    favoritePending={favorites.pendingIds.has(point.id)}
                    favoritesDisabled={favorites.status === "loading"}
                    favoriteError={favorites.errors.get(point.id)}
                    onToggleFavorite={favorites.toggleFavorite}
                    onShowOnMap={handleSelect}
                  />
                </li>
              ))}
            </ul>
            {visibleCount < items.length && (
              <button className={`${SECONDARY_BUTTON} mt-4 w-full`} type="button" onClick={() => setPagination({ key: filtersKey, count: visibleCount + 24 })}>
                Показать ещё 24
              </button>
            )}
          </section>

          <aside
            id="catalog-map"
            className={mapVisible
              ? "relative order-first flex h-[440px] min-w-0 flex-col overflow-hidden rounded-2xl border border-line bg-[#e9ebe3] shadow-card lg:sticky lg:top-5 lg:order-none lg:h-[calc(100vh-2.5rem)] lg:max-h-[760px] lg:min-h-[560px]"
              : "relative hidden h-[440px] min-w-0 flex-col overflow-hidden rounded-2xl border border-line bg-[#e9ebe3] shadow-card lg:sticky lg:top-5 lg:flex lg:h-[calc(100vh-2.5rem)] lg:max-h-[760px] lg:min-h-[560px]"}
            aria-label="Карта результатов"
          >
            <div className="flex min-h-13 items-center justify-between gap-3 border-b border-line bg-white px-4 py-3">
              <strong className="text-sm text-ink">Карта города</strong>
              <div className="flex rounded-lg bg-canvas p-1" aria-label="Поставщик карты">
                <button type="button" className={mapProvider === "osm" ? "rounded-md bg-white px-3 py-1.5 text-xs font-bold text-brand shadow-sm focus-visible:outline-2 focus-visible:outline-brand" : "rounded-md px-3 py-1.5 text-xs text-muted hover:text-brand focus-visible:outline-2 focus-visible:outline-brand"} onClick={() => setMapProvider("osm")} aria-pressed={mapProvider === "osm"}>OSM</button>
                <button type="button" className={mapProvider === "yandex" ? "rounded-md bg-white px-3 py-1.5 text-xs font-bold text-brand shadow-sm focus-visible:outline-2 focus-visible:outline-brand" : "rounded-md px-3 py-1.5 text-xs text-muted hover:text-brand focus-visible:outline-2 focus-visible:outline-brand"} onClick={() => setMapProvider("yandex")} aria-pressed={mapProvider === "yandex"}>Яндекс</button>
              </div>
            </div>
            <div className="relative min-h-0 flex-1">
              {mapProvider === "osm" ? (
                <ServicesMap services={items} selectedId={selectedId} selectionVersion={selectionVersion} onSelect={handleSelect} />
              ) : (
                <YandexServicesMap services={items} selectedId={selectedId} selectionVersion={selectionVersion} onSelect={handleSelect} />
              )}
            </div>
            {selectedService && (
              <section className="absolute inset-x-4 bottom-4 z-[500] rounded-2xl border border-line bg-white p-4 shadow-card" aria-label="Выбранный сервис">
                <button type="button" className="absolute right-2 top-2 flex h-9 w-9 items-center justify-center rounded-full text-xl text-muted transition hover:bg-canvas hover:text-brand focus-visible:outline-2 focus-visible:outline-brand" onClick={() => setSelectedId(null)} aria-label="Закрыть краткую карточку">×</button>
                <div className="flex flex-wrap items-center gap-2 pr-8">
                  <span className="inline-flex rounded-full bg-canvas px-2.5 py-1 text-[11px] font-bold text-muted">{CATEGORY_LABELS[selectedService.category]}</span>
                  {selectedService.verification_status === "verified" && <VerificationBadge />}
                </div>
                <h3 className="mt-2 pr-6 text-base font-extrabold text-ink">{displayName(selectedService)}</h3>
                {selectedService.address && <p className="mt-1 text-xs leading-relaxed text-muted">{formatAddress(selectedService.address, selectedService.city)}</p>}
                {selectedServiceDistance && <p className="mt-1 text-xs font-semibold text-ink">≈ {selectedServiceDistance} от выбранной точки</p>}
                <Link className="mt-2 inline-block text-sm font-bold text-brand hover:underline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand" href={`/services/${selectedService.id}`}>Открыть карточку</Link>
              </section>
            )}
          </aside>
        </div>
      </section>

      <section className="mt-12 flex flex-col gap-5 rounded-[24px] bg-brand-deep p-6 text-white shadow-card sm:p-8 md:flex-row md:items-center md:justify-between">
        <div>
          <p className="text-xs font-extrabold uppercase tracking-[0.12em] text-brand-soft">Владельцам автосервисов</p>
          <h2 className="mt-2 text-2xl font-extrabold tracking-[-0.03em]">Это ваш сервис?</h2>
          <p className="mt-2 max-w-2xl text-sm leading-relaxed text-white/70">Подтвердите управление карточкой, чтобы обновлять контакты и принимать онлайн-записи.</p>
        </div>
        <Link className="inline-flex min-h-12 shrink-0 items-center justify-center rounded-xl border border-white/30 bg-white px-5 py-3 text-sm font-bold text-brand-deep no-underline transition hover:bg-brand-soft focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-white" href="/for-business">Управлять карточкой</Link>
      </section>
    </div>
  );
}
