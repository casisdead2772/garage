"use client";

import { useState, type ReactNode } from "react";
import type { UseQueryResult } from "@tanstack/react-query";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/field";
import { Skeleton } from "@/components/ui/states";
import { ToggleChip } from "@/components/ui/toggle-chip";
import type { ServiceTag, TagListResponse } from "@/lib/auto-service-points";

const COLLAPSED_COUNT = 14;

function OptionChips({ options, selected, onToggle }: {
  options: ServiceTag[];
  selected: string[];
  onToggle: (slug: string) => void;
}) {
  const [expanded, setExpanded] = useState(false);
  const visible = expanded ? options : options.filter((option, index) => index < COLLAPSED_COUNT || selected.includes(option.slug));
  const hidden = options.length - visible.length;
  return (
    <div className="flex flex-wrap gap-2">
      {visible.map((option) => (
        <ToggleChip key={option.slug} className="min-h-11" pressed={selected.includes(option.slug)} onClick={() => onToggle(option.slug)}>
          {option.name_ru}
        </ToggleChip>
      ))}
      {hidden > 0 && <Button variant="ghost" size="sm" className="min-h-11" onClick={() => setExpanded(true)}>Ещё {hidden}</Button>}
    </div>
  );
}

/** Searchable multiple choice from a server dictionary. */
export function FilterOptions({ title, hint, searchLabel, dictionary, groups, selected, onToggle }: {
  title: string;
  hint: string;
  searchLabel: string;
  dictionary: UseQueryResult<TagListResponse>;
  groups: { title: ReactNode; matches: (tag: ServiceTag) => boolean }[];
  selected: string[];
  onToggle: (slug: string) => void;
}) {
  const [search, setSearch] = useState("");
  const options = dictionary.data?.items ?? [];
  const needle = search.trim().toLocaleLowerCase();
  const found = needle ? options.filter((option) => option.name_ru.toLocaleLowerCase().includes(needle)) : options;

  return (
    <fieldset className="min-w-0">
      <legend className="text-base font-bold text-ink">{title}</legend>
      <p className="mt-1 text-sm leading-6 text-muted">{hint}</p>
      <div className="mt-3 grid gap-4">
        {dictionary.isPending && (
          <div className="flex flex-wrap gap-2" role="status" aria-label="Загружаем список">
            {["w-24", "w-32", "w-20", "w-28", "w-36"].map((width) => <Skeleton key={width} className={`h-11 rounded-full ${width}`} />)}
          </div>
        )}
        {dictionary.isError && (
          <Alert action={<Button size="sm" variant="secondary" loading={dictionary.isFetching} onClick={() => dictionary.refetch()}>Повторить</Button>}>
            Список не загрузился.
          </Alert>
        )}
        {dictionary.isSuccess && options.length === 0 && <p className="text-sm text-muted">Список пока пуст.</p>}
        {options.length > COLLAPSED_COUNT && (
          <Input type="search" aria-label={searchLabel} placeholder={searchLabel} value={search} onChange={(event) => setSearch(event.target.value)} />
        )}
        {needle && found.length === 0 && <p className="text-sm text-muted" role="status">Нет совпадений.</p>}
        {groups.map((group, index) => {
          const items = found.filter(group.matches);
          if (items.length === 0) return null;
          return (
            <div className="grid gap-2" key={index}>
              {group.title && <p className="text-sm font-semibold text-ink">{group.title}</p>}
              <OptionChips options={items} selected={selected} onToggle={onToggle} />
            </div>
          );
        })}
      </div>
    </fieldset>
  );
}
