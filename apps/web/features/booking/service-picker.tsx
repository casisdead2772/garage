"use client";

import { useState } from "react";
import { Button } from "@/components/ui/button";
import type { BookingService } from "@/lib/bookings";
import { cn } from "@/lib/cn";
import { formatOfferDuration, formatOfferPrice, priceIncludesLabel } from "@/lib/service-offers";
import { choiceClass } from "./choice";

const COLLAPSED_COUNT = 5;

/** The value of the choice without an offer. */
export const OTHER_WORK = "other";

export function ServicePicker({ services, value, error, disabled, onChange }: {
  services: BookingService[];
  value: string;
  error?: string;
  disabled: boolean;
  onChange: (id: string) => void;
}) {
  const [expanded, setExpanded] = useState(false);
  const visible = expanded
    ? services
    : services.filter((service, index) => index < COLLAPSED_COUNT || service.id === value);

  return (
    <fieldset className="min-w-0" data-field="service" disabled={disabled} aria-describedby={error ? "booking-service-error" : undefined}>
      <legend className="sr-only">Услуга</legend>
      <div className="grid gap-2 md:grid-cols-2">
        {visible.map((service) => (
          <label className="relative block cursor-pointer" key={service.id}>
            <input
              className="peer sr-only"
              type="radio"
              name="booking-service"
              value={service.id}
              checked={value === service.id}
              onChange={() => onChange(service.id)}
            />
            <span className={cn(choiceClass, "block h-full p-4")}>
              <span className="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-1">
                <span className="min-w-0 break-words text-sm font-bold text-ink">{service.name}</span>
                <span className="text-sm font-bold text-ink">{formatOfferPrice(service)}</span>
              </span>
              <span className="mt-1 block text-xs leading-5 text-muted">
                {formatOfferDuration(service.duration_minutes)} · {priceIncludesLabel(service.price_includes)}
                {service.work && service.work.name_ru !== service.name && ` · ${service.work.name_ru}`}
              </span>
              {value === service.id && (service.description || service.price_conditions) && (
                <span className="mt-2 block whitespace-pre-line break-words text-sm leading-6 text-ink">
                  {service.description}
                  {service.price_conditions && <span className="block text-muted">Условия цены: {service.price_conditions}</span>}
                </span>
              )}
            </span>
          </label>
        ))}
        <label className="relative block cursor-pointer">
          <input
            className="peer sr-only"
            type="radio"
            name="booking-service"
            value={OTHER_WORK}
            checked={value === OTHER_WORK}
            onChange={() => onChange(OTHER_WORK)}
          />
          <span className={cn(choiceClass, "flex h-full items-center p-4 text-sm font-bold text-ink")}>Другая работа, опишу в комментарии</span>
        </label>
      </div>
      {visible.length < services.length && (
        <Button className="mt-2" variant="ghost" onClick={() => setExpanded(true)}>Показать все услуги ({services.length})</Button>
      )}
      {error && <p className="mt-2 text-sm font-medium text-danger" id="booking-service-error" role="alert">{error}</p>}
      {services.length > 0 && <p className="mt-3 text-xs leading-5 text-muted">Цена ориентировочная: точную сервис назовёт после осмотра или диагностики.</p>}
    </fieldset>
  );
}
