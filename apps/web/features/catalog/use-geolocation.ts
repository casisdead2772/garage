"use client";

import { useCallback, useState } from "react";

export type Geolocation = {
  locating: boolean;
  error: string;
  locate: () => void;
};

export function useGeolocation(onLocated: (latitude: number, longitude: number) => void): Geolocation {
  const [locating, setLocating] = useState(false);
  const [error, setError] = useState("");

  const locate = useCallback(() => {
    if (!navigator.geolocation) {
      setError("Браузер не умеет определять местоположение. Введите координаты в фильтрах.");
      return;
    }
    setLocating(true);
    setError("");
    navigator.geolocation.getCurrentPosition(
      ({ coords }) => {
        setLocating(false);
        onLocated(Number(coords.latitude.toFixed(6)), Number(coords.longitude.toFixed(6)));
      },
      (reason) => {
        setLocating(false);
        setError(reason.code === reason.PERMISSION_DENIED
          ? "Доступ к местоположению закрыт. Разрешите его в настройках браузера или введите координаты в фильтрах."
          : "Не удалось определить местоположение. Попробуйте ещё раз.");
      },
      { enableHighAccuracy: false, timeout: 10_000, maximumAge: 60_000 },
    );
  }, [onLocated]);

  return { locating, error, locate };
}
