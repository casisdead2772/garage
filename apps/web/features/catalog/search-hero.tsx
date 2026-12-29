"use client";

import { LocateFixed, LoaderCircle } from "lucide-react";
import Image from "next/image";
import { useState } from "react";
import { Button } from "@/components/ui/button";
import { ToggleChip } from "@/components/ui/toggle-chip";
import { appConfig } from "@/config/app";
import { CATALOG_CATEGORIES, CATEGORY_LABELS } from "@/lib/auto-service-points";
import { CATEGORY_ICONS } from "./categories";
import { toggleValue, type CatalogFilters } from "./filters";
import { SearchBox } from "./search-box";
import type { UpdateFilters } from "./use-catalog-filters";
import type { Geolocation } from "./use-geolocation";

export function SearchHero({ filters, update, geolocation, onSubmit }: {
  filters: CatalogFilters;
  update: UpdateFilters;
  geolocation: Geolocation;
  onSubmit: () => void;
}) {
  const [draft, setDraft] = useState(filters.q);
  const [shownQuery, setShownQuery] = useState(filters.q);
  if (shownQuery !== filters.q) {
    // Changed from outside: a removed condition, a popular work, Back.
    setShownQuery(filters.q);
    setDraft(filters.q);
  }

  function search(value: string) {
    setDraft(value);
    update({ q: value.trim() });
    onSubmit();
  }

  return (
    <section className="bg-sky text-ink" aria-labelledby="home-title">
      <div className="mx-auto grid w-full max-w-[1376px] grid-cols-[minmax(0,1fr)_auto] items-center gap-x-4 px-4 pt-6 sm:px-6 sm:pt-9 lg:grid-cols-[minmax(0,1fr)_300px] lg:gap-x-12 lg:px-8">
        <div className="min-w-0">
          <h1 id="home-title" className="text-[2rem] font-extrabold leading-[1.05] tracking-[-0.045em] sm:text-5xl lg:text-[3.5rem]">
            Куда отвезти машину?
          </h1>
          <p className="mt-3 max-w-xl text-sm leading-6 text-ink/80 sm:text-base">
            Мастерские, мойки, шиномонтаж и техосмотр в городе: часы работы, контакты и онлайн-запись.
          </p>
        </div>

        {/* The mascot stands on the lower edge of the band and steps over it. */}
        <Image
          className="pointer-events-none h-auto w-24 self-end sm:w-40 lg:relative lg:z-10 lg:row-span-3 lg:-mb-7 lg:w-[300px]"
          src="/passat-mascot.webp"
          width={300}
          height={261}
          sizes="(min-width: 1024px) 300px, (min-width: 640px) 160px, 96px"
          loading="eager"
          alt={`Маскот ${appConfig.domain}: красный универсал машет рукой`}
        />

        <div className="col-span-2 mt-5 min-w-0 lg:col-span-1 lg:mt-7">
          {/* A registration plate: dark frame, blue country strip, white field. */}
          <form
            className="relative grid grid-cols-[minmax(0,1fr)_auto] gap-2 rounded-2xl border-[3px] border-ink bg-white bg-[linear-gradient(var(--color-plate),var(--color-plate))] bg-[length:1.75rem_100%] bg-no-repeat p-2 pl-9 text-ink shadow-search sm:grid-cols-[minmax(0,1fr)_auto_auto] sm:bg-[length:2.75rem_100%] sm:pl-[3.25rem]"
            role="search"
            onSubmit={(event) => {
              event.preventDefault();
              search(draft);
            }}
          >
            <span className="pointer-events-none absolute bottom-2 left-0 w-7 text-center text-xs font-bold leading-none text-white sm:w-11 sm:text-base" aria-hidden="true">{appConfig.regional.countryCode}</span>
            <SearchBox
              value={draft}
              onValueChange={(value) => {
                setDraft(value);
                // The clear button of the field.
                if (!value) update({ q: "" });
              }}
              onSearch={search}
            />
            <Button variant="secondary" onClick={geolocation.locate} disabled={geolocation.locating} aria-busy={geolocation.locating}>
              {geolocation.locating
                ? <LoaderCircle className="size-4 animate-spin" aria-hidden="true" />
                : <LocateFixed className="size-4 text-brand" aria-hidden="true" />}
              {filters.geo ? "Обновить место" : "Рядом со мной"}
            </Button>
            <Button type="submit">Найти</Button>
          </form>
          {geolocation.error && <p className="mt-3 text-sm font-medium leading-6 text-danger" role="alert">{geolocation.error}</p>}
        </div>

        <div className="col-span-2 -mx-4 mt-4 flex gap-2 overflow-x-auto px-4 pb-6 pt-1 [scrollbar-width:none] sm:mx-0 sm:flex-wrap sm:px-0 sm:pb-8 lg:col-span-1" role="group" aria-label="Категория сервиса">
          {CATALOG_CATEGORIES.map((category) => {
            const Icon = CATEGORY_ICONS[category];
            const pressed = filters.categories.includes(category);
            return (
              <ToggleChip
                key={category}
                pressed={pressed}
                onClick={() => update({ categories: toggleValue(filters.categories, category) })}
                className="shrink-0"
              >
                <Icon className="size-4" aria-hidden="true" />
                {CATEGORY_LABELS[category]}
              </ToggleChip>
            );
          })}
        </div>
      </div>
    </section>
  );
}
