"use client";

import FavoriteButton from "./favorite-button";
import { useFavorites } from "./use-favorites";

export default function ServiceFavoriteButton({
  pointId,
  serviceName,
}: {
  pointId: string;
  serviceName: string;
}) {
  const {
    favoriteIds,
    pendingIds,
    errors,
    status,
    toggleFavorite,
    reload,
  } = useFavorites();
  const isLoading = status === "loading";
  const loadFailed = status === "error";

  return (
    <div className="flex min-w-0 flex-col items-start gap-2" aria-busy={isLoading}>
      <FavoriteButton
        pointId={pointId}
        serviceName={serviceName}
        isFavorite={favoriteIds.has(pointId)}
        isPending={pendingIds.has(pointId)}
        disabled={isLoading || loadFailed}
        error={errors.get(pointId)}
        errorAlign="left"
        className="relative"
        onToggle={toggleFavorite}
      />
      {isLoading && (
        <span className="text-xs leading-4 text-muted" role="status">
          Загружаем избранное…
        </span>
      )}
      {loadFailed && (
        <div className="max-w-56 text-xs leading-5 text-brand-dark" role="alert">
          <p>Не удалось загрузить избранное.</p>
          <button
            type="button"
            className="inline-flex min-h-11 items-center font-semibold text-brand underline decoration-brand/30 underline-offset-4 hover:text-brand-dark"
            onClick={reload}
          >
            Повторить
          </button>
        </div>
      )}
    </div>
  );
}
