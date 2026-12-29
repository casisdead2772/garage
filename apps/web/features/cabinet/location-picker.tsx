"use client";

import { LocateFixed } from "lucide-react";
import { useState } from "react";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Field, Input } from "@/components/ui/field";
import { appConfig } from "@/config/app";

export type Coordinates = { latitude: number; longitude: number };

/** A worse fix would point at another street. */
const MAX_ACCURACY_METERS = 200;
const EXAMPLE = `${appConfig.regional.defaultMapCenter.latitude}, ${appConfig.regional.defaultMapCenter.longitude}`;

/** "52.2297, 21.0122" as copied from any map. */
export function parseCoordinates(text: string): Coordinates | null {
  const match = /^\s*(-?\d{1,2}(?:\.\d+)?)\s*[,;\s]\s*(-?\d{1,3}(?:\.\d+)?)\s*$/.exec(text);
  if (!match) return null;
  const latitude = Number(match[1]);
  const longitude = Number(match[2]);
  return Math.abs(latitude) <= 90 && Math.abs(longitude) <= 180 ? { latitude, longitude } : null;
}

export const COORDINATES_PROBLEM = "Нужны два числа через запятую: широта и долгота";

/** The place from the device, or pasted coordinates. The parent decides what an empty text means. */
export function LocationPicker({ value, onChange, error }: { value: string; onChange: (value: string) => void; error?: string }) {
  const [locating, setLocating] = useState(false);
  const [problem, setProblem] = useState("");

  function locate() {
    setProblem("");
    if (!navigator.geolocation) {
      setProblem("Браузер не умеет определять место. Вставьте координаты с любой карты.");
      return;
    }
    setLocating(true);
    navigator.geolocation.getCurrentPosition(
      ({ coords }) => {
        setLocating(false);
        if (coords.accuracy > MAX_ACCURACY_METERS) {
          setProblem(`Место определилось слишком приблизительно, с точностью ${Math.round(coords.accuracy)} м. Попробуйте с телефона или вставьте координаты с карты.`);
          return;
        }
        onChange(`${coords.latitude.toFixed(6)}, ${coords.longitude.toFixed(6)}`);
      },
      () => {
        setLocating(false);
        setProblem("Не удалось определить место. Разрешите доступ к геопозиции или вставьте координаты с карты.");
      },
      { enableHighAccuracy: true, timeout: 15_000 },
    );
  }

  return (
    <div className="grid gap-3">
      <Button variant="secondary" className="w-full whitespace-normal sm:w-fit" loading={locating} onClick={locate}>
        {!locating && <LocateFixed className="size-4" aria-hidden="true" />}Я сейчас в сервисе, определить место
      </Button>
      {problem && <Alert tone="warning">{problem}</Alert>}
      <Field label="Координаты" hint="Можно скопировать с любой карты" error={error}>
        <Input value={value} onChange={(event) => onChange(event.target.value)} placeholder={EXAMPLE} autoComplete="off" aria-invalid={Boolean(error)} />
      </Field>
    </div>
  );
}
