"use client";

import { useCallback, useEffect, useRef, useState } from "react";

export type FavoritesStatus = "loading" | "ready" | "anonymous" | "error";

type FavoriteListResponse = {
  items: string[];
};

function isFavoriteListResponse(value: unknown): value is FavoriteListResponse {
  if (!value || typeof value !== "object" || !("items" in value)) return false;
  return Array.isArray(value.items) && value.items.every((item) => typeof item === "string");
}

function loginUrlForCurrentPage(): string {
  const next = `${window.location.pathname}${window.location.search}${window.location.hash}`;
  return `/login?next=${encodeURIComponent(next)}`;
}

export function useFavorites() {
  const [favoriteIds, setFavoriteIds] = useState<ReadonlySet<string>>(() => new Set());
  const [pendingIds, setPendingIds] = useState<ReadonlySet<string>>(() => new Set());
  const [errors, setErrors] = useState<ReadonlyMap<string, string>>(() => new Map());
  const [status, setStatus] = useState<FavoritesStatus>("loading");
  const [reloadIndex, setReloadIndex] = useState(0);
  const favoritesRef = useRef<ReadonlySet<string>>(favoriteIds);
  const pendingRef = useRef<ReadonlySet<string>>(pendingIds);

  const replaceFavorites = useCallback((next: ReadonlySet<string>) => {
    favoritesRef.current = next;
    setFavoriteIds(next);
  }, []);

  const setFavorite = useCallback((pointId: string, favorite: boolean) => {
    const next = new Set(favoritesRef.current);
    if (favorite) next.add(pointId);
    else next.delete(pointId);
    replaceFavorites(next);
  }, [replaceFavorites]);

  useEffect(() => {
    const controller = new AbortController();

    fetch("/api/favorites", { signal: controller.signal, cache: "no-store" })
      .then(async (response) => {
        if (response.status === 401) {
          replaceFavorites(new Set());
          setStatus("anonymous");
          return;
        }
        if (!response.ok) throw new Error("Favorites request failed");
        const body: unknown = await response.json();
        if (!isFavoriteListResponse(body)) throw new Error("Invalid favorites response");
        const mergedFavorites = new Set(body.items);
        for (const pointId of pendingRef.current) {
          if (favoritesRef.current.has(pointId)) mergedFavorites.add(pointId);
          else mergedFavorites.delete(pointId);
        }
        replaceFavorites(mergedFavorites);
        setStatus("ready");
      })
      .catch((reason: unknown) => {
        if (reason instanceof DOMException && reason.name === "AbortError") return;
        setStatus("error");
      });

    return () => controller.abort();
  }, [reloadIndex, replaceFavorites]);

  const toggleFavorite = useCallback(async (pointId: string) => {
    if (pendingRef.current.has(pointId)) return;

    const wasFavorite = favoritesRef.current.has(pointId);
    const nextPending = new Set(pendingRef.current);
    nextPending.add(pointId);
    pendingRef.current = nextPending;
    setPendingIds(nextPending);
    setErrors((current) => {
      const next = new Map(current);
      next.delete(pointId);
      return next;
    });
    setFavorite(pointId, !wasFavorite);

    try {
      const response = await fetch(`/api/favorites/${encodeURIComponent(pointId)}`, {
        method: wasFavorite ? "DELETE" : "PUT",
        cache: "no-store",
      });

      if (response.status === 401) {
        setFavorite(pointId, wasFavorite);
        window.location.assign(loginUrlForCurrentPage());
        return;
      }
      if (!response.ok) {
        setFavorite(pointId, wasFavorite);
        setErrors((current) => new Map(current).set(
          pointId,
          response.status === 404
            ? "Эту карточку нельзя добавить в избранное: сервис не найден."
            : "Не удалось обновить избранное. Попробуйте ещё раз.",
        ));
        return;
      }
    } catch {
      setFavorite(pointId, wasFavorite);
      setErrors((current) => new Map(current).set(
        pointId,
        "Нет соединения. Изменение отменено, попробуйте ещё раз.",
      ));
    } finally {
      const next = new Set(pendingRef.current);
      next.delete(pointId);
      pendingRef.current = next;
      setPendingIds(next);
    }
  }, [setFavorite]);

  const reload = useCallback(() => {
    setStatus("loading");
    setReloadIndex((current) => current + 1);
  }, []);

  return {
    favoriteIds,
    pendingIds,
    errors,
    status,
    toggleFavorite,
    reload,
  };
}
