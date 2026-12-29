"use client";

import { Building2, CarFront, MapPin, Search, Wrench, type LucideIcon } from "lucide-react";
import { useRouter } from "next/navigation";
import { useEffect, useId, useRef, useState, type KeyboardEvent } from "react";
import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { Popover, PopoverAnchor, PopoverContent } from "@/components/ui/popover";
import { apiRequest } from "@/lib/api-client";
import { CATEGORY_LABELS } from "@/lib/auto-service-points";
import { cn } from "@/lib/cn";
import { MAX_QUERY_LENGTH } from "./filters";
import type { PopularWork, Suggestions } from "./search-types";

const SUGGEST_DELAY_MS = 150;
const MIN_LENGTH = 2;
const STALE_MS = 60_000;

type Row = { key: string; label: string; detail?: string } & ({ query: string } | { href: string });
type Group = { label: string; icon: LucideIcon; rows: Row[] };

function toGroups(data: Suggestions): Group[] {
  return [
    { label: "Работы", icon: Wrench, rows: data.works.map((item) => ({ key: `work-${item.slug}`, label: item.label, query: item.query })) },
    { label: "Марки", icon: CarFront, rows: data.makes.map((item) => ({ key: `make-${item.slug}`, label: item.label, query: item.query })) },
    {
      label: "Сервисы",
      icon: Building2,
      rows: data.services.map((item) => ({
        key: `service-${item.id}`,
        label: item.name,
        detail: item.address || CATEGORY_LABELS[item.category],
        href: `/services/${item.id}`,
      })),
    },
    { label: "Адреса", icon: MapPin, rows: data.addresses.map((item) => ({ key: `${item.kind}-${item.label}`, label: item.label, query: item.query })) },
  ].filter((group) => group.rows.length > 0);
}

function useDelayed(value: string): string {
  const [delayed, setDelayed] = useState(value);
  useEffect(() => {
    const timer = window.setTimeout(() => setDelayed(value), SUGGEST_DELAY_MS);
    return () => window.clearTimeout(timer);
  }, [value]);
  return delayed;
}

/**
 * Search text with suggestions. The search itself runs on submit or on a choice, not on every
 * keystroke: unfinished words would only flicker through the results.
 */
export function SearchBox({ value, popularWorks, onValueChange, onSearch }: {
  value: string;
  /** Suggested while the field is empty. */
  popularWorks: PopularWork[];
  onValueChange: (value: string) => void;
  onSearch: (value: string) => void;
}) {
  const id = useId();
  const router = useRouter();
  const boxRef = useRef<HTMLLabelElement>(null);
  const [open, setOpen] = useState(false);
  const [activeKey, setActiveKey] = useState<string | null>(null);

  const text = useDelayed(value.trim());
  const { data } = useQuery({
    queryKey: ["catalog", "suggest", text],
    queryFn: ({ signal }) => apiRequest<Suggestions>(`/api/search/suggest?${new URLSearchParams({ q: text })}`, { signal }),
    enabled: open && text.length >= MIN_LENGTH,
    staleTime: STALE_MS,
    placeholderData: keepPreviousData,
  });

  const popular: Group[] = popularWorks.length > 0
    ? [{ label: "Популярные работы", icon: Wrench, rows: popularWorks.map((work) => ({ key: `popular-${work.slug}`, label: work.name_ru, query: work.name_ru })) }]
    : [];
  const groups = !value.trim() ? popular : data && value.trim().length >= MIN_LENGTH ? toGroups(data) : [];
  const rows = groups.flatMap((group) => group.rows);
  const expanded = open && rows.length > 0;
  const activeIndex = rows.findIndex((row) => row.key === activeKey);
  const rowId = (key: string) => `${id}-${key}`;

  function close() {
    setOpen(false);
    setActiveKey(null);
  }

  function choose(row: Row) {
    close();
    if ("href" in row) router.push(row.href);
    else onSearch(row.query);
  }

  function onKeyDown(event: KeyboardEvent<HTMLInputElement>) {
    if (event.nativeEvent.isComposing) return;
    if (event.key === "ArrowDown" || event.key === "ArrowUp") {
      event.preventDefault();
      if (!expanded) {
        setOpen(true);
        return;
      }
      // One step past either end returns to the typed text.
      const step = event.key === "ArrowDown" ? 1 : -1;
      const next = activeIndex === -1 && step === -1 ? rows.length - 1 : activeIndex + step;
      const key = rows[next]?.key ?? null;
      setActiveKey(key);
      if (key) document.getElementById(rowId(key))?.scrollIntoView({ block: "nearest" });
    } else if (event.key === "Enter" && expanded && rows[activeIndex]) {
      event.preventDefault();
      choose(rows[activeIndex]);
    } else if (event.key === "Enter") {
      close();
    } else if (event.key === "Escape" && expanded) {
      // The browser would also clear a search field.
      event.preventDefault();
      close();
    }
  }

  return (
    <Popover open={expanded} onOpenChange={(next) => { if (!next) close(); }}>
      <PopoverAnchor asChild>
        <label ref={boxRef} className="flex min-h-12 min-w-0 flex-1 items-center gap-2 rounded-xl px-2 sm:gap-3 sm:px-3 focus-within:ring-2 focus-within:ring-plate">
          <Search className="size-5 shrink-0 text-brand" aria-hidden="true" />
          <span className="sr-only">Работа, марка, название или адрес</span>
          <input
            className="w-full min-w-0 bg-transparent py-3 text-base text-ink outline-none placeholder:text-muted"
            type="search"
            role="combobox"
            aria-expanded={expanded}
            aria-controls={expanded ? `${id}-list` : undefined}
            aria-activedescendant={expanded && activeIndex >= 0 ? rowId(rows[activeIndex].key) : undefined}
            aria-autocomplete="list"
            autoComplete="off"
            enterKeyHint="search"
            value={value}
            onChange={(event) => {
              onValueChange(event.target.value);
              setActiveKey(null);
              setOpen(true);
            }}
            onKeyDown={onKeyDown}
            onBlur={close}
            onClick={() => setOpen(true)}
            placeholder="Замена масла BMW"
            maxLength={MAX_QUERY_LENGTH}
          />
        </label>
      </PopoverAnchor>
      <span className="sr-only" role="status">{expanded ? `Подсказок: ${rows.length}. Выбирайте стрелками` : ""}</span>
      <PopoverContent
        className="max-h-[min(26rem,var(--radix-popover-content-available-height))] w-[var(--radix-popover-trigger-width)] overflow-y-auto p-1.5"
        role="presentation"
        onOpenAutoFocus={(event) => event.preventDefault()}
        onCloseAutoFocus={(event) => event.preventDefault()}
        onInteractOutside={(event) => { if (boxRef.current?.contains(event.target as Node)) event.preventDefault(); }}
      >
        {/* The field keeps the focus, otherwise its blur would close the list before the click. */}
        <div id={`${id}-list`} role="listbox" aria-label="Подсказки" onMouseDown={(event) => event.preventDefault()}>
          {groups.map(({ label, icon: Icon, rows: items }) => (
            <div role="group" aria-label={label} key={label}>
              <p className="px-3 pb-1 pt-2.5 text-xs font-semibold text-muted" aria-hidden="true">{label}</p>
              {items.map((row) => (
                <div
                  key={row.key}
                  id={rowId(row.key)}
                  role="option"
                  aria-selected={row.key === activeKey}
                  className={cn("flex min-h-11 cursor-pointer items-center gap-3 rounded-lg px-3 py-2 text-sm leading-5 hover:bg-canvas", row.key === activeKey && "bg-canvas")}
                  onClick={() => choose(row)}
                >
                  <Icon className="size-4 shrink-0 text-muted" aria-hidden="true" />
                  <span className="min-w-0">
                    <span className="block font-medium text-ink wrap-anywhere">{row.label}</span>
                    {row.detail && <span className="block truncate text-muted">{row.detail}</span>}
                  </span>
                </div>
              ))}
            </div>
          ))}
        </div>
      </PopoverContent>
    </Popover>
  );
}
