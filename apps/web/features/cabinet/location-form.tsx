"use client";

import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useState, type FormEvent } from "react";
import { toast } from "sonner";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { SectionHeader } from "@/components/ui/card";
import { Field, Input } from "@/components/ui/field";
import { ApiError, errorText } from "@/lib/api-client";
import { hasApproximateLocation, type ServiceProfilePoint } from "@/lib/service-cabinet";
import { pointPath, pointWriteKey, replaceCachedPoint, useCabinetRequest, usePointWriting, useReloadPoint } from "./api";
import { COORDINATES_PROBLEM, LocationPicker, parseCoordinates } from "./location-picker";
import { useLeaveWarning } from "./unsaved-changes";

export function LocationForm({ point }: { point: ServiceProfilePoint }) {
  const client = useQueryClient();
  const request = useCabinetRequest();
  const reloadPoint = useReloadPoint(point.id);
  const writing = usePointWriting(point.id);
  const approximate = hasApproximateLocation(point);
  const [address, setAddress] = useState(point.address ?? "");
  const [city, setCity] = useState(point.city);
  const [place, setPlace] = useState("");
  const [placeError, setPlaceError] = useState("");
  const [error, setError] = useState("");
  const dirty = address !== (point.address ?? "") || city !== point.city || place !== "";
  useLeaveWarning(dirty);

  const save = useMutation({
    mutationKey: pointWriteKey(point.id),
    mutationFn: () => request<ServiceProfilePoint>(`${pointPath(point.id)}/location`, {
      method: "PUT",
      body: { updated_at: point.updated_at, address: address.trim(), city: city.trim(), ...parseCoordinates(place) },
    }),
    onSuccess: async (saved) => {
      setAddress(saved.address ?? "");
      setCity(saved.city);
      setPlace("");
      toast.success("Адрес сохранён");
      await replaceCachedPoint(client, saved);
    },
    onError: async (reason) => {
      if (reason instanceof ApiError && reason.status === 409 && await reloadPoint()) {
        setError("Карточку изменили в другом окне. Мы загрузили новые данные, сохраните ещё раз.");
        return;
      }
      setError(errorText(reason));
    },
  });

  function submit(event: FormEvent) {
    event.preventDefault();
    if (writing) return;
    setError("");
    if (place.trim() && !parseCoordinates(place)) {
      setPlaceError(COORDINATES_PROBLEM);
      return;
    }
    save.mutate();
  }

  return (
    <form className="grid gap-5" onSubmit={submit}>
      <SectionHeader title="Адрес и место на карте" />
      {approximate && (
        <Alert tone="warning" title="Место указано приблизительно">
          Сейчас это центр города, поэтому клиенты рядом с вами могут не найти сервис. Укажите точное место.
        </Alert>
      )}
      <div className="grid gap-4 sm:grid-cols-2">
        <Field label="Улица и дом"><Input value={address} onChange={(event) => setAddress(event.target.value)} maxLength={500} required /></Field>
        <Field label="Город"><Input value={city} onChange={(event) => setCity(event.target.value)} maxLength={100} required /></Field>
      </div>
      {!approximate && <p className="text-sm leading-6 text-muted">Если сервис переехал, вместе с адресом обновите и место.</p>}
      <LocationPicker value={place} onChange={(value) => { setPlace(value); setPlaceError(""); }} error={placeError} />
      {error && <Alert>{error}</Alert>}
      <Button type="submit" className="w-full sm:w-fit" loading={save.isPending} disabled={writing || !dirty}>Сохранить адрес</Button>
    </form>
  );
}
