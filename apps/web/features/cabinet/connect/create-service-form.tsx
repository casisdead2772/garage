"use client";

import { useMutation, useQueryClient } from "@tanstack/react-query";
import { ArrowLeft } from "lucide-react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState, type FormEvent } from "react";
import { toast } from "sonner";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Card, SectionHeader } from "@/components/ui/card";
import { Field, Input, PhoneInput } from "@/components/ui/field";
import { Select } from "@/components/ui/select";
import { appConfig } from "@/config/app";
import { pointsKey, useCabinetRequest } from "@/features/cabinet/api";
import { COORDINATES_PROBLEM, LocationPicker, parseCoordinates } from "@/features/cabinet/location-picker";
import { isValidPhone } from "@/features/cabinet/profile-draft";
import { useLeaveWarning } from "@/features/cabinet/unsaved-changes";
import { errorText } from "@/lib/api-client";
import { CATEGORY_LABELS } from "@/lib/auto-service-points";
import type { ServiceProfilePoint } from "@/lib/service-cabinet";
import { fullPhone } from "@/lib/phone";

type Duplicate = { id: string; name: string; address: string; city: string; reason: "phone" | "name" };

const { defaultCity, defaultMapCenter, phoneExample, phonePrefix, timeZone } = appConfig.regional;
const CATEGORIES = Object.entries(CATEGORY_LABELS).map(([value, label]) => ({ value, label }));

export function CreateServiceForm({ query }: { query: string }) {
  const request = useCabinetRequest();
  const client = useQueryClient();
  const router = useRouter();
  // The search text is most often the name, but may be a number.
  const searchedPhone = /^[+\d][\d\s()-]{5,}$/.test(query);
  const [name, setName] = useState(searchedPhone ? "" : query);
  const [category, setCategory] = useState("");
  const [address, setAddress] = useState("");
  const [city, setCity] = useState<string>(defaultCity);
  const [phone, setPhone] = useState<string>(searchedPhone && query.startsWith("+") ? query : phonePrefix);
  const [place, setPlace] = useState("");
  const [problems, setProblems] = useState<{ category?: string; phone?: string; place?: string }>({});
  const [duplicates, setDuplicates] = useState<Duplicate[]>([]);

  const create = useMutation({
    mutationFn: async (ignoreDuplicates: boolean) => {
      const exact = parseCoordinates(place);
      const input = {
        name: name.trim(), category, address: address.trim(), city: city.trim(), phone: fullPhone(phone), time_zone: timeZone,
        // Without the exact place the city centre is used and the card is marked as approximate.
        latitude: exact?.latitude ?? defaultMapCenter.latitude,
        longitude: exact?.longitude ?? defaultMapCenter.longitude,
        location_approximate: !exact,
      };
      if (!ignoreDuplicates) {
        const found = await request<{ items: Duplicate[] }>("/api/service/points/duplicates", { method: "POST", body: input });
        if (found.items.length > 0) return { duplicates: found.items };
      }
      const point = await request<ServiceProfilePoint>("/api/service/points", {
        method: "POST",
        body: { ...input, ignore_duplicates: ignoreDuplicates },
        messages: { 409: "Похожий сервис только что появился. Нажмите «Создать сервис» ещё раз", 429: "Вы создали слишком много сервисов. Попробуйте завтра" },
      });
      return { point };
    },
    onSuccess: async (result) => {
      if (result.duplicates) {
        setDuplicates(result.duplicates);
        window.scrollTo({ top: 0 });
        return;
      }
      toast.success("Сервис создан");
      await client.invalidateQueries({ queryKey: pointsKey });
      router.replace(`/cabinet?point_id=${result.point.id}`);
    },
  });
  useLeaveWarning(duplicates.length === 0 && !create.isSuccess && (address !== "" || place !== ""));

  // Only the centre of the default city is known.
  const placeRequired = city.trim().toLowerCase() !== defaultCity.toLowerCase();

  function submit(event: FormEvent) {
    event.preventDefault();
    const next = {
      category: category ? undefined : "Выберите, чем занимается сервис",
      phone: phone.trim() && isValidPhone(phone) ? undefined : `Введите номер в международном формате, например ${phoneExample}`,
      place: place.trim() && !parseCoordinates(place) ? COORDINATES_PROBLEM
        : placeRequired && !place.trim() ? "Для этого города укажите место: определите его или вставьте координаты" : undefined,
    };
    setProblems(next);
    if (!next.category && !next.phone && !next.place) create.mutate(false);
  }

  if (duplicates.length > 0) {
    return (
      <div className="grid gap-5">
        <SectionHeader as="h1" title="Возможно, ваш сервис уже есть" description="Если узнали его, подключите готовую карточку вместо новой." />
        {duplicates.map((item) => (
          <Card className="grid gap-4 sm:grid-cols-[1fr_auto] sm:items-center" key={item.id}>
            <div className="min-w-0">
              <h2 className="break-words font-bold">{item.name}</h2>
              <p className="mt-1 text-sm text-muted">{[item.address, item.city].filter(Boolean).join(", ")}</p>
              <p className="mt-1 text-sm text-muted">{item.reason === "phone" ? "Тот же номер телефона" : "Похожее название рядом"}</p>
            </div>
            <Button asChild><Link href={`/cabinet/connect?point=${item.id}`}>Это мой сервис</Link></Button>
          </Card>
        ))}
        {create.isError && <Alert>{errorText(create.error)}</Alert>}
        <div className="flex flex-col gap-3 sm:flex-row">
          <Button variant="secondary" loading={create.isPending} onClick={() => create.mutate(true)}>Нет, создать новый</Button>
          <Button variant="ghost" onClick={() => setDuplicates([])}>Вернуться к форме</Button>
        </div>
      </div>
    );
  }

  return (
    <div className="grid gap-4">
      <Link className="inline-flex min-h-11 w-fit items-center gap-2 text-sm font-semibold text-muted hover:text-ink" href={`/cabinet/connect${query ? `?q=${encodeURIComponent(query)}` : ""}`}><ArrowLeft className="size-4" aria-hidden="true" />Назад к поиску</Link>
      <SectionHeader as="h1" title="Новый сервис" description="Нужны только основные данные. Фото, часы и цены добавите потом в кабинете." />
      <Card>
        <form className="grid gap-5" onSubmit={submit}>
          <Field label="Название"><Input value={name} onChange={(event) => setName(event.target.value)} maxLength={300} required /></Field>
          <Field label="Чем занимаетесь" error={problems.category}><Select value={category} onValueChange={setCategory} options={CATEGORIES} placeholder="Выберите" aria-invalid={Boolean(problems.category)} /></Field>
          <Field label="Телефон для клиентов" error={problems.phone}><PhoneInput value={phone} onChange={(event) => setPhone(event.target.value)} autoComplete="tel" required aria-invalid={Boolean(problems.phone)} /></Field>
          <div className="grid gap-4 sm:grid-cols-2">
            <Field label="Улица и дом"><Input value={address} onChange={(event) => setAddress(event.target.value)} maxLength={500} autoComplete="street-address" required /></Field>
            <Field label="Город"><Input value={city} onChange={(event) => setCity(event.target.value)} maxLength={100} autoComplete="address-level2" required /></Field>
          </div>
          <fieldset className="grid min-w-0 gap-3 rounded-2xl border border-line p-4">
            <legend className="px-1 text-sm font-semibold">Место на карте{!placeRequired && " (можно позже)"}</legend>
            <LocationPicker value={place} onChange={setPlace} error={problems.place} />
            {!place.trim() && !placeRequired && <p className="text-sm leading-6 text-muted">Если пропустить, временно поставим центр города и напомним уточнить. До этого вас сложнее найти в поиске «рядом».</p>}
          </fieldset>
          {create.isError && <Alert>{errorText(create.error)}</Alert>}
          <Button type="submit" size="lg" block loading={create.isPending}>Создать сервис</Button>
        </form>
      </Card>
    </div>
  );
}
