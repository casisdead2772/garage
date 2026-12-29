"use client";

import { LocateFixed, LoaderCircle } from "lucide-react";
import Image from "next/image";
import { useState } from "react";
import { Button } from "@/components/ui/button";
import { ToggleChip } from "@/components/ui/toggle-chip";
import { appConfig } from "@/config/app";
import { CATALOG_CATEGORIES, CATEGORY_LABELS } from "@/lib/auto-service-points";
import { CATEGORY_ICONS } from "./categories";
import { chooseText, toggleCategory } from "./choices";
import type { CatalogFilters } from "./filters";
import { SearchBox } from "./search-box";
import type { Interpretation, PopularWork } from "./search-types";
import type { UpdateFilters } from "./use-catalog-filters";
import type { Geolocation } from "./use-geolocation";

export function SearchHero({ filters, understood, popularWorks, update, geolocation, onSubmit }: {
  filters: CatalogFilters;
  /** How the current text was understood. Null while it is not known. */
  understood: Interpretation | null;
  popularWorks: PopularWork[];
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
    update(chooseText(filters, value.trim()));
    onSubmit();
  }

  return (
    <section className="bg-sky text-ink" aria-labelledby="home-title">
      <div className="relative mx-auto w-full max-w-[1376px] px-4 pt-5 sm:px-6 sm:pt-7 lg:px-8 lg:pr-[17.5rem]">
        <div className="pr-32 sm:pr-44 lg:pr-0">
          <h1 id="home-title" className="text-[1.75rem] font-extrabold leading-[1.1] tracking-[-0.04em] sm:text-4xl lg:text-[2.75rem]">
            Куда отвезти машину?
          </h1>
          <p className="mt-2 hidden text-base leading-6 text-ink/80 sm:block">
            Мастерские, мойки, шиномонтаж и техосмотр в городе: часы работы, контакты и онлайн-запись.
          </p>
        </div>

        {/* On a phone the hands and feet would be too small to see, so only the face leans in from the edge. */}
        <Image
          className="pointer-events-none absolute right-0 top-2 h-[92px] w-auto sm:h-28 lg:hidden"
          src="/passat-mascot-face.webp"
          width={459}
          height={420}
          sizes="128px"
          loading="eager"
          alt=""
        />
        {/* The mascot stands on the lower edge of the band, in line with the right edge of the page. */}
        <Image
          className="pointer-events-none absolute bottom-0 right-8 hidden h-auto w-[220px] lg:block"
          src="/passat-mascot.webp"
          width={900}
          height={784}
          sizes="220px"
          loading="eager"
          alt={`Маскот ${appConfig.domain}: красный универсал машет рукой`}
        />

        <div className="relative mt-5 min-w-0 sm:mt-6">
          <form
            className="flex items-center gap-2 rounded-2xl border border-edge bg-white p-1.5 text-ink shadow-card"
            role="search"
            onSubmit={(event) => {
              event.preventDefault();
              search(draft);
            }}
          >
            <SearchBox
              value={draft}
              popularWorks={popularWorks}
              onValueChange={(value) => {
                setDraft(value);
                // The clear button of the field.
                if (!value) update({ q: "" });
              }}
              onSearch={search}
            />
            <Button variant="secondary" className="max-sm:size-12 max-sm:border-transparent max-sm:p-0" onClick={geolocation.locate} disabled={geolocation.locating} aria-busy={geolocation.locating}>
              {geolocation.locating
                ? <LoaderCircle className="size-5 animate-spin sm:size-4" aria-hidden="true" />
                : <LocateFixed className="size-5 text-brand sm:size-4" aria-hidden="true" />}
              <span className="sr-only sm:not-sr-only">{filters.geo ? "Обновить место" : "Рядом со мной"}</span>
            </Button>
            {/* A phone keyboard has its own search key. */}
            <Button type="submit" className="max-sm:hidden">Найти</Button>
          </form>
          {geolocation.error && <p className="mt-3 text-sm font-medium leading-6 text-danger" role="alert">{geolocation.error}</p>}
        </div>

        <div className="-mx-4 mt-3 flex gap-2 overflow-x-auto px-4 pb-4 pt-1 [scrollbar-width:none] sm:mx-0 sm:flex-wrap sm:px-0 sm:pb-6" role="group" aria-label="Категория сервиса">
          {CATALOG_CATEGORIES.map((category) => {
            const Icon = CATEGORY_ICONS[category];
            const pressed = filters.categories.includes(category);
            return (
              <ToggleChip
                key={category}
                pressed={pressed}
                onClick={() => update(toggleCategory(filters, category, understood))}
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
