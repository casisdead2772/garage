"use client";

import { List, Map as MapIcon, SlidersHorizontal } from "lucide-react";
import Link from "next/link";
import { useCallback, useRef, useState } from "react";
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
import { DEFAULT_RADIUS_KM, panelFilterCount } from "./filters";
import { RadiusSelect } from "./geo-fields";
import { MapPane } from "./map/map-pane";
import { useNearestSlot, useNearestSlots } from "./nearest-slots";
import { PopularWorks } from "./popular-works";
import { SearchHero } from "./search-hero";
import { SearchNotes } from "./search-notes";
import type { PopularWork } from "./search-types";
import { ServiceCard } from "./service-card";
import { useCatalogFilters } from "./use-catalog-filters";
import { useCatalogDictionary, useCatalogList, useMapPoints, type InitialCatalogPage } from "./use-catalog-results";
import { useGeolocation } from "./use-geolocation";
import { useMediaQuery } from "./use-media-query";

const VIEWS = [{ id: "list", label: "Список", icon: List }, { id: "map", label: "Карта", icon: MapIcon }] as const;
type View = (typeof VIEWS)[number]["id"];

function CardSkeletons() {
  return (
    <div className="grid gap-3" role="status" aria-label="Загружаем сервисы">
      {[0, 1, 2, 3].map((index) => (
        <div className="flex gap-3 rounded-2xl border border-line bg-white p-4 sm:gap-5 sm:p-5" key={index}>
          <Skeleton className="size-16 shrink-0 sm:size-28 sm:rounded-2xl" />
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

export function Catalog({ initial, renderedAt, loggedIn, popularWorks }: {
  initial: InitialCatalogPage | null;
  renderedAt: number;
  loggedIn: boolean;
  popularWorks: PopularWork[];
}) {
  const { filters, key, update, reset } = useCatalogFilters();
  const [filtersOpen, setFiltersOpen] = useState(false);
  const [view, setView] = useState<View>("list");
  const [selection, setSelection] = useState<{ id: string; key: string; version: number } | null>(null);
  const resultsRef = useRef<HTMLElement>(null);
  const mapButtonRef = useRef<HTMLButtonElement>(null);
  const desktop = useMediaQuery("(min-width: 1024px)");
  const favorites = useFavorites();

  const mapActive = desktop || view === "map";
  const list = useCatalogList(key, initial, renderedAt);
  const map = useMapPoints({ filtersKey: key, active: mapActive, list });
  const { query, items, total } = list;
  const refreshing = query.isPlaceholderData;
  // Notes and conditions belong to the answer for the current filters, not to the previous one.
  const answer = refreshing ? undefined : list.first;
  const cars = useGarageCars(loggedIn);
  const vehicleId = filters.car ? cars.find((car) => carName(car) === filters.car)?.id : undefined;

  const works = useCatalogDictionary("specialization-tags", filtersOpen || filters.tags.length > 0);
  const makes = useCatalogDictionary("vehicle-makes", filtersOpen || filters.makes.length > 0);

  const radiusMeters = filters.geo?.radiusMeters ?? DEFAULT_RADIUS_KM * 1000;
  const onLocated = useCallback(
    (latitude: number, longitude: number) => update({ geo: { latitude, longitude, radiusMeters } }),
    [radiusMeters, update],
  );
  const geolocation = useGeolocation(onLocated);

  const selectedId = selection?.key === key ? selection.id : null;
  const selected = (selectedId && (map.points.find((point) => point.id === selectedId) ?? items.find((point) => point.id === selectedId))) || null;
  const nearestSlots = useNearestSlots(query.data?.pages ?? []);
  const selectedNearest = useNearestSlot(selected);
  const select = useCallback(
    (id: string) => setSelection((current) => ({ id, key, version: (current?.version ?? 0) + 1 })),
    [key],
  );

  function scrollToResults() {
    resultsRef.current?.scrollIntoView({ block: "start" });
  }

  function openMap() {
    setView("map");
    if (desktop) return;
    scrollToResults();
    // The control that was pressed disappears with the list.
    mapButtonRef.current?.focus({ preventScroll: true });
  }

  const filterCount = panelFilterCount(filters);
  const countText = query.isPending || refreshing ? "Ищем сервисы…" : query.isError && items.length === 0 ? "Список не загрузился" : total === 0 ? "Ничего не нашлось" : servicesCount(total);

  return (
    <>
      <SearchHero filters={filters} update={update} geolocation={geolocation} onSubmit={scrollToResults} />

      <section ref={resultsRef} className="mx-auto w-full max-w-[1376px] scroll-mt-16 px-4 pb-14 pt-6 sm:px-6 lg:scroll-mt-[72px] lg:px-8 lg:pt-8" aria-labelledby="catalog-title">
        {!key && <PopularWorks works={popularWorks} update={update} />}

        <div className="flex flex-wrap items-center gap-2">
          <h2 className="-order-2 mr-auto w-[calc(100%-7rem)] sm:order-none text-2xl font-bold tracking-[-0.03em] sm:w-auto" id="catalog-title" aria-live="polite">{countText}</h2>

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
            <FilterPanel filters={filters} update={update} geolocation={geolocation} works={works} makes={makes} />
          </Sheet>

          <ToggleChip className="min-h-11 rounded-xl" pressed={filters.openNow} onClick={() => update({ openNow: !filters.openNow })}>Открыто сейчас</ToggleChip>
          <CarSelect cars={cars} value={filters.car} onChange={(car) => update({ car })} />
          {filters.geo && <RadiusSelect geo={filters.geo} onChange={(geo) => update({ geo })} className="min-h-11 w-auto py-2" />}

          <div className="-order-1 flex rounded-xl bg-line/60 p-1 sm:order-none lg:hidden" role="group" aria-label="Вид результатов">
            {VIEWS.map(({ id, label, icon: Icon }) => (
              <button
                key={id}
                ref={id === "map" ? mapButtonRef : undefined}
                type="button"
                aria-pressed={view === id}
                aria-label={label}
                className={cn("inline-flex min-h-11 items-center gap-2 rounded-lg px-3 text-sm font-semibold text-muted transition", view === id && "bg-white text-brand-dark shadow-sm")}
                onClick={() => setView(id)}
              >
                <Icon className="size-4" aria-hidden="true" />
                <span className="hidden sm:inline">{label}</span>
              </button>
            ))}
          </div>
        </div>

        <ActiveFilters filters={filters} works={works.data?.items ?? []} makes={makes.data?.items ?? []} understood={answer?.interpretation ?? null} update={update} reset={reset} />
        <SearchNotes page={answer} update={update} geolocation={geolocation} />
        {filters.car && answer && !answer.car_make && <p className="mt-3 text-sm leading-6 text-muted">Марку «{filters.car}» мы не знаем, поэтому порядок списка обычный.</p>}

        {favorites.status === "error" && (
          <Alert tone="warning" className="mt-4" action={<Button size="sm" variant="secondary" onClick={favorites.reload}>Повторить</Button>}>
            Избранное не загрузилось. Каталогом можно пользоваться как обычно.
          </Alert>
        )}

        <div className="mt-5 grid items-start gap-5 lg:grid-cols-[minmax(0,1fr)_minmax(380px,0.8fr)] xl:gap-6">
          <div className={cn("min-w-0", view === "map" && "hidden lg:block")} aria-busy={query.isPending || refreshing}>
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
                  <li className="min-w-0" key={point.id}>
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
                      onShowOnMap={(id) => {
                        select(id);
                        openMap();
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
                <Button className="pointer-events-auto rounded-full shadow-card" onClick={openMap}>
                  <MapIcon className="size-4" aria-hidden="true" />На карте
                </Button>
              </div>
            )}
          </div>

          {/* Offsets leave room for the sticky site header: 64px on mobile, 72px on desktop. */}
          <aside
            className={cn("h-[calc(100dvh-13rem)] min-h-[420px] min-w-0 lg:sticky lg:top-[89px] lg:block lg:h-[calc(100dvh-106px)]", view === "list" && "hidden")}
            aria-label="Карта результатов"
          >
            <MapPane
              active={mapActive}
              points={map.points}
              updating={map.updating}
              failed={map.failed}
              total={total}
              fitKey={key}
              selected={selected}
              nearest={selectedNearest}
              selectionVersion={selection?.version ?? 0}
              origin={filters.geo}
              renderedAt={renderedAt}
              onSelect={select}
              onRetry={map.retry}
              onClearSelection={() => setSelection(null)}
            />
          </aside>
        </div>

        <div className="mt-14 flex flex-col gap-4 border-t border-line pt-8 sm:flex-row sm:items-center sm:justify-between">
          <div>
            <h2 className="text-xl font-bold tracking-[-0.025em]">Это ваш сервис?</h2>
            <p className="mt-1.5 max-w-xl text-sm leading-6 text-muted">Подтвердите управление карточкой: сможете обновлять контакты и цены и принимать онлайн-записи.</p>
          </div>
          <Button asChild variant="secondary"><Link href="/for-business">Управлять карточкой</Link></Button>
        </div>
      </section>
    </>
  );
}
