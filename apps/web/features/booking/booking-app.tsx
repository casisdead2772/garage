"use client";

import { useMutation, useQuery } from "@tanstack/react-query";
import { CalendarX, Phone } from "lucide-react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useRef, useState, type FormEvent, type ReactNode } from "react";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Card, SectionHeader } from "@/components/ui/card";
import { Field, Input, Textarea } from "@/components/ui/field";
import { EmptyState, Skeleton } from "@/components/ui/states";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { appConfig } from "@/config/app";
import { errorText } from "@/lib/api-client";
import { isBookable, phoneHref, type AutoServicePoint } from "@/lib/auto-service-points";
import { addMinutesToInput, formatDropOff, parseZonedInterval, resolveTimeZone } from "@/lib/booking-time";
import { OTHER_WORK_LABEL, type BookingDay, type BookingSlot } from "@/lib/bookings";
import { fullPhone, isValidPhone } from "@/lib/phone";
import { formatOfferDuration, formatOfferPrice } from "@/lib/service-offers";
import { createBooking, createBookingRequest, fetchBookingServices, fetchGarageVehicles, fetchSlots, type BookingInput, type BookingRequestInput } from "./api";
import { BookingSuccess, type CreatedBooking } from "./booking-success";
import { BookingTimeText } from "./booking-time-text";
import { DayPicker } from "./day-picker";
import { readDraft, saveDraft } from "./draft-storage";
import { isSlotGone, needsLogin, submitErrorText, type BookingErrors, type BookingField, type BookingMode } from "./form";
import { LoginDialog } from "./login-dialog";
import { OTHER_WORK, ServicePicker } from "./service-picker";
import { SlotPanel, useSlots } from "./slot-panel";
import { StartField } from "./start-field";
import { draftFromVehicle, EMPTY_VEHICLE, vehicleFields, VehiclePicker, type VehicleDraft } from "./vehicle-picker";

type Submission =
  | { mode: "day" | "slots"; input: BookingInput }
  | { mode: "request"; input: BookingRequestInput };

async function submitBooking({ mode, input }: Submission): Promise<CreatedBooking> {
  return mode === "request"
    ? { kind: "request", value: await createBookingRequest(input) }
    : { kind: "booking", value: await createBooking(input) };
}

export type BookingContact = { name: string; phone: string };

export function BookingApp({ point, contact, initialServiceId = "", initialVehicleId = "", initialStartsAt = "", initialDate = "" }: {
  point: AutoServicePoint;
  /** The signed-in user, or null for a guest. */
  contact: BookingContact | null;
  initialServiceId?: string;
  initialVehicleId?: string;
  /** The nearest time or day offered in the catalog. */
  initialStartsAt?: string;
  initialDate?: string;
}) {
  const router = useRouter();
  const slotsEnabled = point.online_booking === "slots" || point.online_booking === "both";
  const requestEnabled = point.online_booking === "request" || point.online_booking === "both";

  const modes: { value: BookingMode; label: string }[] = [
    ...(point.day_booking ? [{ value: "day" as const, label: "На день" }] : []),
    ...(slotsEnabled ? [{ value: "slots" as const, label: "На время" }] : []),
    ...(requestEnabled ? [{ value: "request" as const, label: "Своё время" }] : []),
  ];

  const [mode, setMode] = useState<BookingMode>(
    initialStartsAt && slotsEnabled ? "slots" : initialDate && point.day_booking ? "day" : modes[0]?.value ?? "request",
  );
  const [chosenServiceId, setChosenServiceId] = useState(initialServiceId);
  // undefined: not touched yet, so the time from the link is offered while it is free.
  const [chosenSlot, setSlot] = useState<BookingSlot | null | undefined>(undefined);
  const [chosenDay, setDay] = useState<BookingDay | null | undefined>(undefined);
  const timeRef = useRef<HTMLDivElement>(null);
  const [startsAt, setStartsAt] = useState("");
  const [name, setName] = useState(contact?.name ?? "");
  const [phone, setPhone] = useState(contact?.phone ?? "");
  const [comment, setComment] = useState("");
  // null: not touched yet, so a garage car is offered as soon as the list arrives.
  const [vehicleDraft, setVehicleDraft] = useState<VehicleDraft | null>(null);
  const [errors, setErrors] = useState<BookingErrors>({});
  // A complete booking that waits for sign-in.
  const [awaitingLogin, setAwaitingLogin] = useState<Submission | null>(null);
  const [signedIn, setSignedIn] = useState(contact !== null);

  const servicesQuery = useQuery({
    queryKey: ["booking", "services", point.id],
    queryFn: () => fetchBookingServices(point.id),
    enabled: isBookable(point),
    staleTime: Infinity,
    gcTime: 0,
    retry: false,
  });
  const services = servicesQuery.data?.services ?? [];
  // A single choice is made for the client; "other work" stays available.
  const onlyChoice = services.length === 0 ? OTHER_WORK : services.length === 1 ? services[0].id : "";
  const choice = chosenServiceId === OTHER_WORK || services.some((item) => item.id === chosenServiceId) ? chosenServiceId : onlyChoice;
  const service = services.find((item) => item.id === choice);
  const isOther = servicesQuery.data !== undefined && choice === OTHER_WORK;
  // Null until the work is chosen.
  const minutes = service?.duration_minutes ?? (isOther ? servicesQuery.data.slot_duration_minutes : null);
  const timeZone = resolveTimeZone(servicesQuery.data?.time_zone, point.time_zone);

  const slotsQuery = useSlots({
    queryKey: ["booking", "slots", point.id, choice],
    fetchPage: (from) => fetchSlots(point.id, service?.id ?? "", from),
    enabled: slotsEnabled && minutes !== null,
  });
  const slot = chosenSlot !== undefined ? chosenSlot
    : slotsQuery.data?.pages.flatMap((page) => page.items).find((item) => Date.parse(item.starts_at) === Date.parse(initialStartsAt)) ?? null;
  const day = chosenDay !== undefined ? chosenDay : servicesQuery.data?.days.find((item) => item.date === initialDate) ?? null;
  const vehiclesQuery = useQuery({
    queryKey: ["booking", "garage-vehicles"],
    queryFn: fetchGarageVehicles,
    enabled: signedIn && isBookable(point),
    gcTime: 0,
  });
  const submission = useMutation({
    mutationFn: submitBooking,
    onError: async (error, submitted) => {
      if (needsLogin(error)) {
        setSignedIn(false);
        setAwaitingLogin(submitted);
        return;
      }
      if (submitted.mode === "request" || !isSlotGone(error)) return;
      timeRef.current?.scrollIntoView({ block: "start" });
      if (submitted.mode === "day") {
        setDay(null);
        await servicesQuery.refetch();
        return;
      }
      setSlot(null);
      await slotsQuery.refetch();
    },
  });

  // Read after hydration: the server does not have it.
  useEffect(() => {
    const draft = readDraft(point.id);
    if (!draft) return;
    // eslint-disable-next-line react-hooks/set-state-in-effect -- restoring from an external store once
    if (!initialServiceId) setChosenServiceId(draft.serviceId);
    if (draft.name) setName(draft.name);
    if (draft.phone) setPhone(draft.phone);
    setComment(draft.comment);
    if (draft.vehicle && !initialVehicleId) setVehicleDraft(draft.vehicle);
  }, [point.id, initialServiceId, initialVehicleId]);

  const sent = submission.isSuccess;
  const touched = Boolean(comment || vehicleDraft || chosenServiceId !== initialServiceId || name !== (contact?.name ?? "") || phone !== (contact?.phone ?? ""));
  useEffect(() => {
    if (sent) saveDraft(point.id, null);
    else if (touched) saveDraft(point.id, { serviceId: chosenServiceId, name, phone, comment, vehicle: vehicleDraft });
  }, [point.id, sent, touched, chosenServiceId, name, phone, comment, vehicleDraft]);

  if (!isBookable(point)) {
    return (
      <EmptyState
        className="mt-7 bg-white"
        icon={<CalendarX className="size-6" />}
        title="Онлайн-запись пока недоступна"
        description={point.phone ? "Позвоните в сервис, чтобы договориться о времени." : "Свяжитесь с сервисом по контактам в его карточке."}
        action={(
          <div className="flex flex-wrap justify-center gap-3">
            {point.phone && <Button asChild><a href={phoneHref(point.phone)}><Phone className="size-4" aria-hidden="true" />{point.phone}</a></Button>}
            <Button asChild variant="secondary"><Link href={`/services/${point.id}`}>Вернуться в карточку</Link></Button>
          </div>
        )}
      />
    );
  }

  const vehicles = vehiclesQuery.data?.items ?? [];
  const offeredVehicle = vehicles.find((item) => item.id === initialVehicleId) ?? vehicles[0];
  const vehicle = vehicleDraft ?? (offeredVehicle ? draftFromVehicle(offeredVehicle) : EMPTY_VEHICLE);
  const busy = submission.isPending;

  function clearErrors(...fields: BookingField[]) {
    setErrors((current) => ({ ...current, ...Object.fromEntries(fields.map((field) => [field, undefined])) }));
    submission.reset();
  }

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    // The login dialog is a child in React terms, so its own submit event also arrives here.
    if (busy || event.target !== event.currentTarget) return;
    const nextErrors: BookingErrors = {};
    if (minutes === null) nextErrors.service = "Выберите услугу";
    const interval = mode === "request" && minutes !== null
      ? parseZonedInterval(startsAt, addMinutesToInput(startsAt, minutes), timeZone)
      : null;
    if (mode === "day" && !day) nextErrors.day = "Выберите день";
    if (mode === "slots" && minutes !== null && !slot) nextErrors.slot = "Выберите время";
    if (interval && !interval.ok) nextErrors.startsAt = startsAt ? interval.message : "Выберите дату и время";
    if (!name.trim()) nextErrors.name = "Укажите имя";
    if (!isValidPhone(phone)) nextErrors.phone = `Проверьте номер, например ${appConfig.regional.phoneExample}`;
    if (isOther && !comment.trim()) nextErrors.comment = "Опишите, что нужно сделать";
    setErrors(nextErrors);

    const order: BookingField[] = ["service", "day", "slot", "startsAt", "name", "phone", "comment"];
    const firstInvalid = order.find((field) => nextErrors[field]);
    if (firstInvalid) {
      event.currentTarget
        .querySelector<HTMLElement>(`input[data-field="${firstInvalid}"], textarea[data-field="${firstInvalid}"], button[data-field="${firstInvalid}"], [data-field="${firstInvalid}"] input`)
        ?.focus();
      return;
    }
    if (minutes === null) return;

    // From now on the garage list must not replace what is being sent.
    setVehicleDraft(vehicle);
    const visit = {
      auto_service_point_id: point.id,
      service_id: service?.id ?? "",
      customer_name: name.trim(),
      customer_phone: fullPhone(phone),
      ...vehicleFields(vehicle),
      comment: comment.trim(),
    };
    let next: Submission;
    if (interval?.ok) {
      next = {
        mode: "request",
        input: {
          ...visit,
          desired_starts_at: interval.startsAt,
          desired_ends_at: interval.endsAt,
        },
      };
    } else if (mode === "day" && day) {
      next = { mode, input: { ...visit, date: day.date } };
    } else if (mode === "slots" && slot) {
      next = { mode, input: { ...visit, starts_at: slot.starts_at } };
    } else return;

    if (signedIn) submission.mutate(next);
    else setAwaitingLogin(next);
  }

  function finishLogin() {
    if (!awaitingLogin) return;
    setSignedIn(true);
    setAwaitingLogin(null);
    submission.mutate(awaitingLogin);
    // Updates the header; the state of this form is kept.
    router.refresh();
  }

  function startOver() {
    const bookedSlot = submission.data?.kind === "booking";
    submission.reset();
    setErrors({});
    setSlot(null);
    setDay(null);
    setStartsAt("");
    setComment("");
    if (!bookedSlot) return;
    if (mode === "day") void servicesQuery.refetch();
    else void slotsQuery.refetch();
  }

  if (submission.data) {
    const { garage_vehicle_id: garageId, vehicle_plate: plate } = submission.data.value;
    const known = garageId !== null || (plate !== "" && vehicles.some((item) => item.license_plate.trim().toLowerCase() === plate.toLowerCase()));
    return <BookingSuccess created={submission.data} timeZone={timeZone} offerSaveVehicle={!known} onReset={startOver} />;
  }

  const requestedInterval = mode === "request" && minutes !== null
    ? parseZonedInterval(startsAt, addMinutesToInput(startsAt, minutes), timeZone, 0)
    : null;
  const summaryTime = requestedInterval?.ok
    ? requestedInterval
    : mode === "slots" && slot ? { startsAt: slot.starts_at, endsAt: slot.ends_at } : null;

  const askInstead = requestEnabled && <Button variant="secondary" onClick={() => setMode("request")}>Оставить заявку</Button>;
  const askDescription = requestEnabled ? "Предложите сервису своё время в заявке." : "Попробуйте позже или свяжитесь с сервисом.";
  const dayPanel = servicesQuery.data ? (
    <DayPicker
      days={servicesQuery.data.days}
      value={day?.date ?? ""}
      timeZone={timeZone}
      error={errors.day}
      disabled={busy || servicesQuery.isFetching}
      emptyDescription={slotsEnabled ? "Выберите время или попробуйте позже." : askDescription}
      emptyAction={askInstead}
      onChange={(next) => { setDay(next); clearErrors("day"); }}
    />
  ) : <Skeleton className="h-40" />;

  const slotPanel = minutes !== null ? (
    <SlotPanel
      key={choice}
      query={slotsQuery}
      timeZone={timeZone}
      slot={slot}
      error={errors.slot}
      disabled={busy}
      emptyDescription={askDescription}
      emptyAction={askInstead}
      onChange={(next) => { setSlot(next); clearErrors("slot"); }}
    />
  ) : <p className="text-sm leading-6 text-muted">Сначала выберите услугу: от неё зависит, сколько времени нужно.</p>;

  const requestPanel = (
    <>
      <StartField
        value={startsAt}
        minutes={minutes}
        error={errors.startsAt}
        disabled={busy}
        onChange={(value) => { setStartsAt(value); clearErrors("startsAt"); }}
      />
      <p className="mt-3 text-xs leading-5 text-muted">Сервис подтвердит это время или предложит другое.</p>
    </>
  );

  const gone = submission.isError && submission.variables.mode !== "request" && isSlotGone(submission.error);
  // Still pressable: it shows which fields are missing.
  const submitLabel = minutes === null ? "Выберите услугу"
    : mode === "request" ? "Отправить заявку"
      : mode === "day" ? day ? "Записаться" : "Выберите день"
        : slot ? "Записаться" : "Выберите время";

  const panels: Record<BookingMode, ReactNode> = { day: dayPanel, slots: slotPanel, request: requestPanel };

  return (
    <form className="mt-7 grid min-w-0 items-start gap-5 lg:grid-cols-[minmax(0,1fr)_22.5rem]" onSubmit={submit} noValidate>
      <div className="grid min-w-0 gap-5">
        <Card>
          <SectionHeader title="1. Услуга" />
          <div className="mt-4">
            {servicesQuery.isLoading && <div className="grid gap-2" role="status" aria-label="Загружаем услуги"><Skeleton className="h-20" /><Skeleton className="h-20" /></div>}
            {servicesQuery.isError && (
              <Alert title="Не удалось загрузить услуги" action={<Button size="sm" variant="secondary" className="min-h-11" loading={servicesQuery.isFetching} onClick={() => void servicesQuery.refetch()}>Повторить</Button>}>
                {errorText(servicesQuery.error)}
              </Alert>
            )}
            {servicesQuery.data && (
              <ServicePicker
                services={services}
                value={choice}
                error={errors.service}
                disabled={busy}
                onChange={(id) => { setChosenServiceId(id); setSlot(null); clearErrors("service", "slot", "comment"); }}
              />
            )}
          </div>
        </Card>

        <div ref={timeRef} className="min-w-0 scroll-mt-24">
        <Card>
          <SectionHeader title={point.day_booking ? "2. День и время" : "2. Время"} description={timeZone === appConfig.regional.timeZone ? undefined : `Время сервиса: ${timeZone}`} />
          {gone && <Alert className="mt-4">{submitErrorText(submission.error, submission.variables.mode)}</Alert>}
          <div className="mt-4 min-w-0">
            {modes.length > 1 ? (
              <Tabs value={mode} onValueChange={(value) => { setMode(value as BookingMode); submission.reset(); }}>
                <TabsList className="flex w-full" aria-label="Способ записи">
                  {modes.map((item) => <TabsTrigger className="px-2 sm:px-4" value={item.value} disabled={busy} key={item.value}>{item.label}</TabsTrigger>)}
                </TabsList>
                {modes.map((item) => <TabsContent className="mt-5" value={item.value} key={item.value}>{panels[item.value]}</TabsContent>)}
              </Tabs>
            ) : panels[mode]}
          </div>
        </Card>
        </div>

        <Card>
          <SectionHeader title="3. Автомобиль и контакты" />
          <div className="mt-4 grid gap-4 sm:grid-cols-2">
            <VehiclePicker
              vehicles={vehicles}
              loading={vehiclesQuery.isLoading}
              draft={vehicle}
              disabled={busy}
              onChange={setVehicleDraft}
            />
            <Field label="Ваше имя" error={errors.name}>
              <Input data-field="name" value={name} autoComplete="name" maxLength={200} aria-invalid={Boolean(errors.name)} disabled={busy} onChange={(event) => { setName(event.target.value); clearErrors("name"); }} />
            </Field>
            <Field label="Телефон для связи" error={errors.phone}>
              <Input data-field="phone" type="tel" value={phone} autoComplete="tel" maxLength={64} placeholder={appConfig.regional.phoneExample} aria-invalid={Boolean(errors.phone)} disabled={busy} onChange={(event) => { setPhone(event.target.value); clearErrors("phone"); }} />
            </Field>
            <Field className="sm:col-span-2" error={errors.comment} label={isOther ? "Что нужно сделать" : <>Комментарий <span className="font-normal text-muted">(необязательно)</span></>}>
              <Textarea data-field="comment" aria-invalid={Boolean(errors.comment)} value={comment} maxLength={2000} rows={4} placeholder="Опишите проблему или пожелания" disabled={busy} onChange={(event) => { setComment(event.target.value); clearErrors("comment"); }} />
            </Field>
          </div>
        </Card>
      </div>

      <Card className="lg:sticky lg:top-24">
        <SectionHeader title="Ваша запись" />
        <div className="mt-4 grid gap-3 text-sm">
          <div>
            <p className="break-words font-semibold text-ink">{service?.name ?? (isOther ? OTHER_WORK_LABEL : "Услуга не выбрана")}</p>
            {service && <p className="text-muted">{formatOfferDuration(service.duration_minutes)} · {formatOfferPrice(service)}</p>}
          </div>
          {summaryTime
            ? <BookingTimeText startsAt={summaryTime.startsAt} endsAt={summaryTime.endsAt} timeZone={timeZone} />
            : mode === "day" && day
              ? <p className="font-semibold leading-6">{formatDropOff(day.starts_at, day.drop_off_until, timeZone)}</p>
              : <p className="text-muted">{mode === "day" ? "День не выбран" : "Время не выбрано"}</p>}
          {submission.isError && !gone && !needsLogin(submission.error) && <Alert>{submitErrorText(submission.error, submission.variables.mode)}</Alert>}
          <Button type="submit" block loading={busy} disabled={!servicesQuery.data || (mode === "slots" && slotsQuery.isFetching) || (mode === "day" && servicesQuery.isFetching)}>
            {submitLabel}
          </Button>
          {!signedIn && <p className="text-xs leading-5 text-muted">После нажатия подтвердите номер кодом. Всё введённое сохранится.</p>}
        </div>
      </Card>
      <LoginDialog
        open={awaitingLogin !== null}
        phone={awaitingLogin?.input.customer_phone}
        title="Подтвердите номер"
        description="Остался один шаг: войдите, и запись отправится сразу."
        onOpenChange={(open) => { if (!open) setAwaitingLogin(null); }}
        onSuccess={finishLogin}
      />
    </form>
  );
}
