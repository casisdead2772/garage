"use client";

import { CarFront, SearchX } from "lucide-react";
import { Button } from "@/components/ui/button";
import { EmptyState } from "@/components/ui/states";
import { servicesCount } from "@/lib/plural";
import type { CatalogFilters } from "./filters";
import { partLabel } from "./search-notes";
import type { CatalogPage, LimitingParameter } from "./search-types";
import type { UpdateFilters } from "./use-catalog-filters";

const LIMITING: Record<LimitingParameter, { action: string; patch: Partial<CatalogFilters> }> = {
  open_now: { action: "Показать и закрытые", patch: { openNow: false } },
  radius: { action: "Искать без радиуса", patch: { geo: null } },
  price_category: { action: "Показать с любыми ценами", patch: { priceCategory: "" } },
  category: { action: "Искать во всех категориях", patch: { categories: [] } },
  make: { action: "Искать без фильтра по маркам", patch: { makes: [] } },
  tag: { action: "Искать без фильтра по работам", patch: { tags: [] } },
  has_website: { action: "Показать и без сайта", patch: { hasWebsite: false } },
  has_phone: { action: "Показать и без телефона", patch: { hasPhone: false } },
  has_address: { action: "Показать и без адреса", patch: { hasAddress: false } },
  exclude_duplicates: { action: "Показать и возможные дубли", patch: { excludeDuplicates: false } },
};

export function EmptyResults({ page, filtered, className, update, reset }: {
  page: CatalogPage | undefined;
  filtered: boolean;
  className?: string;
  update: UpdateFilters;
  reset: () => void;
}) {
  if (!filtered) {
    return <EmptyState className={className} icon={<CarFront className="size-6" />} title="В каталоге пока нет сервисов" />;
  }
  const limiting = page?.limiting;
  const parts = page?.interpretation?.parts ?? [];
  return (
    <EmptyState
      className={className}
      icon={<SearchX className="size-6" />}
      title="Под эти условия ничего не нашлось"
      description={limiting
        ? `Мешает один фильтр: без него ${servicesCount(limiting.total)}.`
        : parts.length > 1 ? "Попробуйте убрать одно из условий." : "Проверьте запрос или уберите часть фильтров."}
      action={(
        <div className="flex flex-wrap justify-center gap-2">
          {limiting && <Button onClick={() => update(LIMITING[limiting.parameter].patch)}>{LIMITING[limiting.parameter].action}</Button>}
          {!limiting && parts.length > 1 && parts.map((part) => (
            <Button key={`${part.type}-${part.text}`} variant="secondary" onClick={() => update({ q: part.query_without })}>Без условия {partLabel(part)}</Button>
          ))}
          <Button variant="ghost" onClick={reset}>Сбросить всё</Button>
        </div>
      )}
    />
  );
}
