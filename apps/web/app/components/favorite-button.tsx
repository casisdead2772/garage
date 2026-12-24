"use client";

import UiIcon from "./ui-icon";

type FavoriteButtonProps = {
  pointId: string;
  serviceName: string;
  isFavorite: boolean;
  isPending?: boolean;
  disabled?: boolean;
  error?: string;
  errorAlign?: "left" | "right";
  className?: string;
  onToggle: (pointId: string) => void;
};

export default function FavoriteButton({
  pointId,
  serviceName,
  isFavorite,
  isPending = false,
  disabled = false,
  error,
  errorAlign = "right",
  className = "",
  onToggle,
}: FavoriteButtonProps) {
  const label = isFavorite
    ? `Удалить «${serviceName}» из избранного`
    : `Добавить «${serviceName}» в избранное`;

  return (
    <span className={`inline-flex ${className}`.trim()}>
      <button
        type="button"
        className="relative inline-flex h-11 min-h-11 w-11 min-w-11 items-center justify-center rounded-full border border-line bg-white/95 text-muted shadow-sm transition hover:border-brand/30 hover:bg-brand-soft hover:text-brand focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand disabled:cursor-not-allowed disabled:opacity-70"
        aria-label={isPending ? `Сохраняем изменение избранного для «${serviceName}»` : label}
        aria-pressed={isFavorite}
        aria-busy={isPending}
        title={error || label}
        disabled={disabled || isPending}
        onClick={() => onToggle(pointId)}
      >
        <UiIcon
          name="heart"
          size={22}
          className={isFavorite ? "fill-current text-brand" : isPending ? "animate-pulse" : ""}
        />
      </button>
      {error && (
        <span className={`pointer-events-none absolute ${errorAlign === "left" ? "left-0" : "right-0"} top-[calc(100%+0.25rem)] z-30 w-52 max-w-[calc(100vw-2rem)] rounded-xl border border-brand/20 bg-white p-3 text-xs font-medium leading-5 text-brand-dark shadow-card`} role="alert">
          {error}
        </span>
      )}
    </span>
  );
}
