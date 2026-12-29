import { useQuery } from "@tanstack/react-query";
import type { ComboboxOption } from "@/components/ui/combobox";
import { apiRequest } from "@/lib/api-client";

type DictionaryItem = { id: string; slug: string; name_ru: string; sort_order: number; aliases: string[] };

export type DictionaryWork = DictionaryItem & {
  work_group: string | null;
  default_interval_km: number | null;
  default_interval_months: number | null;
};

const WORK_GROUPS: Record<string, string> = {
  maintenance: "Регулярное обслуживание",
  brakes: "Тормоза и подвеска",
  wheels: "Колёса",
  engine: "Двигатель и трансмиссия",
  electrics: "Электрика",
  body: "Кузов",
  care: "Уход",
};

export function workGroupName(group: string | null): string {
  return group !== null && WORK_GROUPS[group] || "Другие работы";
}

/** Without the dictionary the forms still work with free text, so a failure is not shown. */
function useDictionary<Item>(kind: "makes" | "works") {
  return useQuery({
    queryKey: ["dictionary", kind],
    queryFn: ({ signal }) => apiRequest<{ items: Item[] }>(`/api/dictionary/${kind}`, { signal }),
    staleTime: Infinity,
  }).data?.items ?? [];
}

const toOption = (item: DictionaryItem): ComboboxOption => ({ value: item.id, label: item.name_ru, keywords: item.aliases });

/** The API already puts popular makes first. */
export function useMakeOptions(): ComboboxOption[] {
  return useDictionary<DictionaryItem>("makes").map(toOption);
}

export function useWorks(): DictionaryWork[] {
  return useDictionary<DictionaryWork>("works");
}

export function workOptions(works: DictionaryWork[]): ComboboxOption[] {
  return works.map((work) => ({ ...toOption(work), group: workGroupName(work.work_group) }));
}
