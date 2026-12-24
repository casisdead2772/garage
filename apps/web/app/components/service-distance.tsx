"use client";

import { useState } from "react";
import { formatDistance } from "../../lib/auto-service-points";

type DistanceStatus = "idle" | "loading" | "ready" | "error";

function haversineDistanceMeters(
  fromLatitude: number,
  fromLongitude: number,
  toLatitude: number,
  toLongitude: number,
): number {
  const toRadians = (degrees: number) => degrees * Math.PI / 180;
  const latitudeDelta = toRadians(toLatitude - fromLatitude);
  const longitudeDelta = toRadians(toLongitude - fromLongitude);
  const fromLatitudeRadians = toRadians(fromLatitude);
  const toLatitudeRadians = toRadians(toLatitude);
  const haversine = Math.sin(latitudeDelta / 2) ** 2
    + Math.cos(fromLatitudeRadians) * Math.cos(toLatitudeRadians) * Math.sin(longitudeDelta / 2) ** 2;

  return 2 * 6_371_000 * Math.atan2(Math.sqrt(haversine), Math.sqrt(1 - haversine));
}

function geolocationErrorMessage(code: number): string {
  if (code === 1) return "Доступ к геопозиции запрещён. Разрешите его в настройках браузера и попробуйте снова.";
  if (code === 2) return "Браузер не смог определить ваше местоположение. Попробуйте ещё раз.";
  return "Определение местоположения заняло слишком много времени. Попробуйте ещё раз.";
}

export default function ServiceDistance({
  latitude,
  longitude,
}: {
  latitude: number;
  longitude: number;
}) {
  const [status, setStatus] = useState<DistanceStatus>("idle");
  const [distance, setDistance] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  const determineDistance = () => {
    setError(null);

    if (!navigator.geolocation) {
      setStatus("error");
      setError("Этот браузер не поддерживает определение геопозиции.");
      return;
    }

    setStatus("loading");
    navigator.geolocation.getCurrentPosition(
      (position) => {
        const formattedDistance = formatDistance(haversineDistanceMeters(
          position.coords.latitude,
          position.coords.longitude,
          latitude,
          longitude,
        ));
        if (!formattedDistance) {
          setStatus("error");
          setError("Не удалось рассчитать расстояние. Попробуйте ещё раз.");
          return;
        }
        setDistance(formattedDistance);
        setStatus("ready");
      },
      (positionError) => {
        setStatus("error");
        setError(geolocationErrorMessage(positionError.code));
      },
      { enableHighAccuracy: false, timeout: 10_000, maximumAge: 300_000 },
    );
  };

  return (
    <div className="min-w-0">
      <button
        type="button"
        className="inline-flex min-h-11 items-center gap-2 rounded-lg text-left text-sm font-semibold text-brand underline decoration-brand/30 underline-offset-4 transition-colors hover:text-brand-dark disabled:cursor-wait disabled:opacity-70"
        disabled={status === "loading"}
        aria-busy={status === "loading"}
        onClick={determineDistance}
      >
        {status === "loading"
          ? "Определяем расстояние…"
          : distance
            ? "Обновить расстояние"
            : "Определить расстояние"}
      </button>
      {distance && status !== "error" && (
        <p className="text-sm leading-5 text-ink" role="status">
          Примерно {distance} по прямой от вашего местоположения.
        </p>
      )}
      {error && (
        <p className="max-w-md text-sm leading-5 text-brand-dark" role="alert">
          {error}
        </p>
      )}
    </div>
  );
}
