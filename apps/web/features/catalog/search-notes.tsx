"use client";

import { LocateFixed } from "lucide-react";
import { Button } from "@/components/ui/button";
import { ToggleChip } from "@/components/ui/toggle-chip";
import { CATEGORY_LABELS, type AutoServicePointCategory } from "@/lib/auto-service-points";
import type { CatalogPage, HoursCondition, SearchPart } from "./search-types";
import type { UpdateFilters } from "./use-catalog-filters";
import type { Geolocation } from "./use-geolocation";

const HOURS_LABELS: Record<HoursCondition, string> = {
  now: "Открыто сейчас",
  today: "Открыто сегодня",
  tomorrow: "Открыто завтра",
  saturday: "Работает в субботу",
  sunday: "Работает в воскресенье",
  weekend: "Работает в выходные",
  night: "Работает ночью",
  always: "Круглосуточно",
};

export function partLabel(part: SearchPart): string {
  switch (part.type) {
    case "hours": return HOURS_LABELS[part.value as HoursCondition] ?? part.label;
    case "category": return CATEGORY_LABELS[part.value as AutoServicePointCategory] ?? part.label;
    case "today": return "Свободно сегодня";
    case "cheap": return "Недорого";
    case "near": return "Рядом";
    case "work":
    case "make": return part.label;
    case "area": return `Район: ${part.label}`;
    case "address": return `Адрес: ${part.label}`;
    default: return `«${part.label}»`;
  }
}

/** What the search did with the text beyond a plain match: fixes, two meanings, a dropped condition. */
export function SearchNotes({ page, update, geolocation }: {
  page: CatalogPage | undefined;
  update: UpdateFilters;
  geolocation: Geolocation;
}) {
  const understood = page?.interpretation;
  if (!page || !understood) return null;
  const ambiguous = understood.parts.filter((part) => (part.options?.length ?? 0) > 1);
  const symptoms = understood.parts.filter((part) => part.likely_cause && part.text !== page.relaxed?.text);
  const ignored = understood.ignored ?? [];
  const needsLocation = Boolean(understood.needs_location);
  if (!page.relaxed && !understood.corrected && ambiguous.length === 0 && symptoms.length === 0 && ignored.length === 0 && !needsLocation) return null;

  return (
    <div className="mt-3 grid gap-2 text-sm leading-6 text-ink" role="status">
      {symptoms.map((part) => (
        <p key={part.text}>Похоже на {part.likely_cause}, показываем: <strong className="font-semibold">{part.label}</strong>. Точную причину назовёт мастер.</p>
      ))}
      {page.relaxed && understood.open_today && (
        <p>Свободного времени на сегодня в онлайн-записи не нашли. Показываем сервисы, которые сегодня ещё открыты: уточните время по телефону.</p>
      )}
      {page.relaxed && !understood.open_today && (
        <p>По всем условиям никого не нашли. Показываем без условия <strong className="font-semibold">{partLabel(page.relaxed)}</strong>.</p>
      )}
      {understood.corrected && <p>Ищем <strong className="font-semibold">{understood.corrected}</strong></p>}
      {ambiguous.map((part) => (
        <div className="flex flex-wrap items-center gap-2" key={part.text}>
          <span>«{part.text}» может значить:</span>
          {part.options?.map((option) => (
            <ToggleChip key={option.slug} className="min-h-11" pressed={false} onClick={() => update({ q: option.query })}>{option.label}</ToggleChip>
          ))}
        </div>
      ))}
      {ignored.length > 0 && <p className="text-muted">Не влияет на поиск: {ignored.join(", ")}</p>}
      {needsLocation && (
        <div className="flex flex-wrap items-center gap-2">
          <span>Чтобы найти сервисы рядом, нужно ваше место.</span>
          <Button size="sm" variant="secondary" className="min-h-11" loading={geolocation.locating} onClick={geolocation.locate}>
            {!geolocation.locating && <LocateFixed className="size-4 text-brand" aria-hidden="true" />}Определить место
          </Button>
        </div>
      )}
    </div>
  );
}
