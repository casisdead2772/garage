import { ToggleChip } from "@/components/ui/toggle-chip";
import type { PopularWork } from "./search-types";
import type { UpdateFilters } from "./use-catalog-filters";

export function PopularWorks({ works, update }: { works: PopularWork[]; update: UpdateFilters }) {
  if (works.length === 0) return null;
  return (
    <div className="mb-6">
      <h2 className="text-base font-bold" id="popular-works">Популярные работы</h2>
      <div className="-mx-4 mt-3 flex gap-2 overflow-x-auto px-4 py-1 [scrollbar-width:none] sm:mx-0 sm:flex-wrap sm:px-0" role="group" aria-labelledby="popular-works">
        {works.map((work) => (
          <ToggleChip key={work.slug} className="min-h-11 shrink-0" pressed={false} onClick={() => update({ q: work.name_ru })}>{work.name_ru}</ToggleChip>
        ))}
      </div>
    </div>
  );
}
