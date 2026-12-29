"use client";

import { Map as MapIcon, SlidersHorizontal } from "lucide-react";
import Link from "next/link";
import { useCallback, useEffect, useRef, useState } from "react";
import { useFavorites } from "@/app/components/use-favorites";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Sheet } from "@/components/ui/dialog";
import { Skeleton } from "@/components/ui/states";
import { ToggleChip } from "@/components/ui/toggle-chip";
import { errorText } from "@/lib/api-client";
import { cn } from "@/lib/cn";
import { servicesCount } from "@/lib/plural";
import { ActiveFilters } from "./active-filters";
import { CarSelect, carName, useGarageCars } from "./car-select";
import { EmptyResults } from "./empty-results";
import { FilterPanel } from "./filter-panel";
import { countInArea, DEFAULT_RADIUS_KM, panelFilterCount, serializeFilters } from "./filters";
import { RadiusSelect } from "./geo-fields";
import { MapPane } from "./map/map-pane";
import type { MapMove } from "./map/map-types";
import { useNearestSlot, useNearestSlots } from "./nearest-slots";
import { SearchHero } from "./search-hero";
import { SearchNotes } from "./search-notes";
import type { PopularWork } from "./search-types";
import { ServiceCard } from "./service-card";
import { DaySelect, SortSelect } from "./day-select";
import { useCatalogFilters, useMapUrl } from "./use-catalog-filters";
import { useCatalogDictionary, useCatalogList, useMapPoints, type InitialCatalogPage } from "./use-catalog-results";
import { useGeolocation } from "./use-geolocation";
import { useMediaQuery } from "./use-media-query";

function CardSkeletons() {
  return (
    <div className="grid gap-3" role="status" aria-label="Загружаем сервисы">
      {[0, 1, 2, 3].map((index) => (
        <div className="flex gap-3 rounded-2xl border border-line bg-white p-4 sm:gap-4" key={index}>
          <Skeleton className="size-16 shrink-0 sm:size-20" />
          <div className="grid flex-1 content-start gap-3">
            <Skeleton className="h-6 w-2/3" />
            <Skeleton className="h-4 w-1/3" />
            <Skeleton className="h-4 w-4/5" />
            <Skeleton className="mt-2 h-11 w-40" />
          </div>
        </div>
      ))}
    </div>
  );
}

/** Several quick zoom steps make one request. */
const AREA_DELAY_MS = 350;

export function Catalog({ initial, renderedAt, loggedIn, popularWorks }: {
  initial: InitialCatalogPage | null;
  renderedAt: number;
  loggedIn: boolean;
  popularWorks: PopularWork[];
}) {
  const { filters, key, update, reset } = useCatalogFilters();
  const [filtersOpen, setFiltersOpen] = useState(false);
  const { view, pointId: selectedId, position, change: changeMap } = useMapUrl();
  const [selectionVersion, setSelectionVersion] = useState(0);
  const [hoveredId, setHoveredId] = useState<string | null>(null);
  const resultsRef = useRef<HTMLElement>(null);
  const mapRef = useRef<HTMLElement>(null);
  const sortByDistanceRef = useRef(false);
  const desktop = useMediaQuery("(min-width: 1024px)");
  const favorites = useFavorites();

  const mapActive = desktop || view === "map";
  const list = useCatalogList(key, initial, renderedAt);
  const map = useMapPoints({ filters, active: mapActive, list });
  const { query, items, total } = list;
  const refreshing = query.isPlaceholderData;
  // Notes and conditions belong to the answer for the current filters, not to the previous one.
  const answer = refreshing ? undefined : list.first;
  // The meaning of the text does not depend on the other filters: while they load, the known one stays.
  const [known, setKnown] = useState({ q: filters.q, page: answer });
  if (answer && known.page !== answer) setKnown({ q: filters.q, page: answer });
  const explained = answer ?? (known.q === filters.q ? known.page : undefined);
  const understood = explained?.interpretation ?? null;
  // The points are already here, so moving the map gives the new number at once.
  const inView = filters.area && !map.updating && refreshing ? countInArea(map.points, filters.area) : null;
  const cars = useGarageCars(loggedIn);
  const vehicleId = filters.car ? cars.find((car) => carName(car) === filters.car)?.id : undefined;

  const works = useCatalogDictionary("specialization-tags", filtersOpen || filters.tags.length > 0);
  const makes = useCatalogDictionary("vehicle-makes", filtersOpen || filters.makes.length > 0);

  const radiusMeters = filters.geo?.radiusMeters ?? DEFAULT_RADIUS_KM * 1000;
  const onLocated = useCallback(
    (latitude: number, longitude: number) => {
      update({ geo: { latitude, longitude, radiusMeters }, ...(sortByDistanceRef.current && { sort: "distance" }) });
      sortByDistanceRef.current = false;
    },
    [radiusMeters, update],
  );
  const geolocation = useGeolocation(onLocated);

  const selected = (selectedId && (map.points.find((point) => point.id === selectedId) ?? items.find((point) => point.id === selectedId))) || null;
  const nearestSlots = useNearestSlots(query.data?.pages ?? []);
  const selectedNearest = useNearestSlot(selected);
  const select = useCallback((id: string) => {
    changeMap({ point: id });
    setSelectionVersion((version) => version + 1);
  }, [changeMap]);
  const areaTimerRef = useRef<number | undefined>(undefined);
  useEffect(() => () => window.clearTimeout(areaTimerRef.current), []);
  const onMove = useCallback(({ position: at, area, byUser }: MapMove) => {
    window.clearTimeout(areaTimerRef.current);
    // The plain home page keeps its plain address until the visitor uses the map.
    if (byUser || new URLSearchParams(window.location.search).has("point")) changeMap({ at });
    if (!byUser) return;
    // The list follows the map once it has stopped.
    areaTimerRef.current = window.setTimeout(() => {
      update({ area }, "replace");
      // The list is a new one: show its beginning. The map is sticky and stays where it is.
      const results = resultsRef.current;
      if (window.matchMedia("(min-width: 1024px)").matches && results && results.getBoundingClientRect().top < 0) results.scrollIntoView({ block: "start" });
    }, AREA_DELAY_MS);
  }, [changeMap, update]);
  // The order does not change what is on the map, and an area is the view itself.
  const fitKey = filters.area ? null : serializeFilters({ ...filters, sort: "" });

  function scrollToResults() {
    resultsRef.current?.scrollIntoView({ block: "start" });
  }

  function openMap() {
    changeMap({ view: "map" }, "push");
    // After the map has taken the place of the list. The pressed button disappears, so the map takes the focus.
    requestAnimationFrame(() => {
      mapRef.current?.scrollIntoView({ block: "start" });
      mapRef.current?.focus({ preventScroll: true });
    });
  }

  const filterCount = panelFilterCount(filters);
  const countText = inView ? servicesCount(inView) : query.isPending || refreshing ? "Ищем сервисы…" : query.isError && items.length === 0 ? "Список не загрузился" : total === 0 ? "Ничего не нашлось" : servicesCount(total);

  return (
    <>
      <SearchHero filters={filters} understood={understood} popularWorks={popularWorks} update={update} geolocation={geolocation} onSubmit={scrollToResults} />

      <section ref={resultsRef} className="grid scroll-mt-16 items-start gap-x-6 lg:scroll-mt-[72px] lg:grid-cols-2 lg:pl-[max(2rem,calc((100%-1376px)/2+2rem))]" aria-labelledby="catalog-title">
        {/* The list keeps the left edge of the header; the map goes to the right edge of the window. */}
        <div className="min-w-0 px-4 pt-4 sm:px-6 lg:px-0 lg:pb-10 lg:pt-6">
        <h2 className="text-xl font-bold tracking-[-0.03em] sm:text-2xl" id="catalog-title" aria-live="polite">{countText}</h2>
        <div className="-mx-4 mt-2 flex items-center gap-2 overflow-x-auto px-4 py-1 [scrollbar-width:none] *:shrink-0 sm:mx-0 sm:flex-wrap sm:px-0">

          <Sheet
            open={filtersOpen}
            onOpenChange={setFiltersOpen}
            title="Фильтры"
            className="sm:w-[30rem]"
            trigger={(
              <Button variant="secondary" size="sm" className="min-h-11 text-sm">
                <SlidersHorizontal className="size-4" aria-hidden="true" />
                Фильтры
                {filterCount > 0 && <span className="grid min-w-5 place-items-center rounded-full bg-brand px-1.5 text-xs leading-5 text-white">{filterCount}</span>}
              </Button>
            )}
            footer={(
              <>
                <Button variant="ghost" onClick={reset}>Сбросить</Button>
                <Button className="flex-1" aria-live="polite" onClick={() => setFiltersOpen(false)}>
                  {query.isPending || refreshing ? "Ищем…" : query.isError || total === 0 ? countText : `Показать ${servicesCount(total)}`}
                </Button>
              </>
            )}
          >
            <FilterPanel filters={filters} understood={understood} update={update} geolocation={geolocation} works={works} makes={makes} />
          </Sheet>

          <ToggleChip className="min-h-11 rounded-xl" pressed={filters.openNow} onClick={() => update({ openNow: !filters.openNow })}>Открыто сейчас</ToggleChip>
          <DaySelect filters={filters} update={update} renderedAt={renderedAt} />
          <SortSelect filters={filters} update={update} onNeedPlace={() => { sortByDistanceRef.current = true; geolocation.locate(); }} />
          <CarSelect cars={cars} value={filters.car} onChange={(car) => update({ car })} />
          {filters.geo && <RadiusSelect geo={filters.geo} onChange={(geo) => update({ geo })} className="min-h-11 w-auto py-2" />}
        </div>

        <ActiveFilters filters={filters} works={works.data?.items ?? []} makes={makes.data?.items ?? []} understood={understood} update={update} reset={reset} />
        <SearchNotes page={explained} update={update} geolocation={geolocation} />
        {filters.car && answer && !answer.car_make && <p className="mt-3 text-sm leading-6 text-muted">Марку «{filters.car}» мы не знаем, поэтому порядок списка обычный.</p>}

        {favorites.status === "error" && (
          <Alert tone="warning" className="mt-4" action={<Button size="sm" variant="secondary" onClick={favorites.reload}>Повторить</Button>}>
            Избранное не загрузилось. Каталогом можно пользоваться как обычно.
          </Alert>
        )}

          <div className={cn("mt-4 min-w-0 pb-8 lg:pb-0", view === "map" && "hidden lg:block")} aria-busy={query.isPending || refreshing}>
            {query.isPending && <CardSkeletons />}

            {query.isError && items.length === 0 && (
              <Alert
                title="Каталог не загрузился"
                action={(
                  <div className="flex flex-wrap gap-2">
                    <Button size="sm" variant="secondary" loading={query.isFetching} onClick={() => query.refetch()}>Повторить</Button>
                    {key && <Button size="sm" variant="ghost" onClick={reset}>Сбросить фильтры</Button>}
                  </div>
                )}
              >
                {errorText(query.error)}
              </Alert>
            )}

            {query.isSuccess && items.length === 0 && (
              <EmptyResults page={answer} filtered={Boolean(key)} className={cn("bg-white", refreshing && "opacity-50")} update={update} reset={reset} />
            )}

            {items.length > 0 && (
              <ul className={cn("grid gap-3 transition-opacity", refreshing && "opacity-50")}>
                {items.map((point) => (
                  <li className="min-w-0" key={point.id} onMouseEnter={() => setHoveredId(point.id)} onMouseLeave={() => setHoveredId(null)}>
                    <ServiceCard
                      point={point}
                      vehicleId={vehicleId}
                      selected={point.id === selectedId}
                      nearest={nearestSlots.get(point.id)}
                      renderedAt={renderedAt}
                      favorite={{
                        active: favorites.favoriteIds.has(point.id),
                        pending: favorites.pendingIds.has(point.id),
                        disabled: favorites.status === "loading",
                        error: favorites.errors.get(point.id),
                        onToggle: favorites.toggleFavorite,
                      }}
                    />
                  </li>
                ))}
              </ul>
            )}

            {query.isFetchNextPageError && <Alert className="mt-4">{errorText(query.error)}</Alert>}
            {query.hasNextPage && !refreshing && (
              <div className="mt-4 grid justify-items-center gap-2">
                <Button variant="secondary" block loading={query.isFetchingNextPage} onClick={() => query.fetchNextPage()}>
                  {query.isFetchNextPageError ? "Повторить" : "Показать ещё"}
                </Button>
                <p className="text-sm text-muted">Показано {items.length} из {total}</p>
              </div>
            )}

            {items.length > 0 && (
              <div className="pointer-events-none sticky bottom-[calc(5rem+env(safe-area-inset-bottom))] z-30 mt-4 flex justify-center lg:hidden">
                <Button className="pointer-events-auto rounded-full border-ink bg-ink shadow-card hover:border-ink hover:bg-ink/90" onClick={openMap}>
                  <MapIcon className="size-4" aria-hidden="true" />Карта
                </Button>
              </div>
            )}
          </div>

        </div>

        {/* On a phone the map fills the room between the header (64px) and the bottom menu (about 60px). */}
        <aside
          ref={mapRef}
          tabIndex={-1}
          className={cn("mx-2 mb-4 mt-3 h-[calc(100dvh-64px-60px-1rem-env(safe-area-inset-bottom))] min-h-[360px] min-w-0 scroll-mt-[72px] outline-none lg:sticky lg:top-[72px] lg:m-0 lg:block lg:h-[calc(100dvh-72px)]", view === "list" && "hidden")}
          aria-label="Карта результатов"
        >
            <MapPane
              active={mapActive}
              points={map.points}
              updating={map.updating}
              failed={map.failed}
              total={map.total}
              visible={filters.area && !map.updating ? inView ?? total : null}
              fitKey={fitKey}
              initialPosition={position}
              vehicleId={vehicleId}
              hoveredId={hoveredId}
              selected={selected}
              nearest={selectedNearest}
              selectionVersion={selectionVersion}
              origin={filters.geo}
              renderedAt={renderedAt}
              onSelect={select}
              onRetry={map.retry}
              onClearSelection={() => changeMap({ point: null })}
              onMove={onMove}
              onShowList={() => { changeMap({ view: null }); scrollToResults(); }}
            />
        </aside>
      </section>

      <section className="mx-auto w-full max-w-[1376px] px-4 pb-12 sm:px-6 lg:px-8" aria-labelledby="own-service">
        <div className="flex flex-col gap-4 border-t border-line pt-8 sm:flex-row sm:items-center sm:justify-between">
          <div>
            <h2 className="text-xl font-bold tracking-[-0.025em]" id="own-service">Это ваш сервис?</h2>
            <p className="mt-1.5 max-w-xl text-sm leading-6 text-muted">Подтвердите управление карточкой: сможете обновлять контакты и цены и принимать онлайн-записи.</p>
          </div>
          <Button asChild variant="secondary"><Link href="/for-business">Управлять карточкой</Link></Button>
        </div>
      </section>
    </>
  );
}
