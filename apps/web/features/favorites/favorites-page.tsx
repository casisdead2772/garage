"use client";

import { useQuery } from "@tanstack/react-query";
import { Heart } from "lucide-react";
import Link from "next/link";
import { useState } from "react";
import { useFavorites } from "@/app/components/use-favorites";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { SectionHeader } from "@/components/ui/card";
import { EmptyState, Skeleton } from "@/components/ui/states";
import { useNearestSlots } from "@/features/catalog/nearest-slots";
import type { CatalogPage } from "@/features/catalog/search-types";
import { ServiceCard } from "@/features/catalog/service-card";
import { apiRequest, errorText } from "@/lib/api-client";

/** As many cards as one page of the search gives. */
const LIMIT = 100;

export function FavoritesPage() {
  const favorites = useFavorites();
  const ready = favorites.status === "ready";
  // A card that is switched off stays until the page is left, so a wrong tap can be undone.
  const [shownIds, setShownIds] = useState<string[] | null>(null);
  if (ready && shownIds === null) setShownIds([...favorites.favoriteIds].slice(0, LIMIT));
  const ids = shownIds ?? [];
  const query = useQuery({
    queryKey: ["favorites", ids.join()],
    queryFn: ({ signal }) => apiRequest<CatalogPage>(`/api/auto-service-points?limit=${LIMIT}&ids=${ids.join()}`, { signal }),
    enabled: ids.length > 0,
  });
  const points = query.data?.items ?? [];
  const nearest = useNearestSlots(query.data ? [query.data] : []);
  const loading = favorites.status === "loading" || ids.length > 0 && query.isPending;

  return (
    <div className="grid gap-6">
      <SectionHeader as="h1" title="Избранное" description="Сервисы, которые вы сохранили." />
      {favorites.status === "error" && <Alert action={<Button size="sm" variant="secondary" onClick={favorites.reload}>Повторить</Button>}>Не удалось загрузить избранное.</Alert>}
      {query.isError && <Alert action={<Button size="sm" variant="secondary" onClick={() => void query.refetch()}>Повторить</Button>}>{errorText(query.error)}</Alert>}
      {loading && <div className="grid gap-3 lg:grid-cols-2" role="status" aria-label="Загружаем избранное"><Skeleton className="h-48" /><Skeleton className="h-48" /></div>}
      {ready && shownIds?.length === 0 && (
        <EmptyState className="bg-white" icon={<Heart className="size-6" />} title="Пока ничего не сохранено" description="Нажмите на сердечко в карточке сервиса, и он появится здесь." action={<Button asChild><Link href="/">Найти автосервис</Link></Button>} />
      )}
      {points.length > 0 && (
        <div className="grid items-start gap-3 lg:grid-cols-2">
          {points.map((point) => (
            <ServiceCard
              key={point.id}
              point={point}
              selected={false}
              nearest={nearest.get(point.id)}
              renderedAt={query.dataUpdatedAt}
              favorite={{
                active: favorites.favoriteIds.has(point.id), pending: favorites.pendingIds.has(point.id), disabled: false,
                error: favorites.errors.get(point.id), onToggle: favorites.toggleFavorite,
              }}
            />
          ))}
        </div>
      )}
    </div>
  );
}
