"use client";

import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useState, type FormEvent } from "react";
import { toast } from "sonner";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Field, Input, Textarea } from "@/components/ui/field";
import { Select } from "@/components/ui/select";
import { appConfig } from "@/config/app";
import { offerWriteKey, pointOffersKey, pointOffersOptions, pointPath, useCabinetRequest, useRequestableTags } from "@/features/cabinet/api";
import { useReportDirty, type ReportDirty } from "@/features/cabinet/unsaved-changes";
import { ApiError, errorText } from "@/lib/api-client";
import { formatOfferDuration, formatOfferPrice, type ServiceOffer, type ServicePriceIncludes, type ServicePriceKind } from "@/lib/service-offers";
import { offerDraft, offerErrors, offerPayload, sameOffer, type OfferDraft, type OfferErrors } from "./offer-draft";

const WORK_LEVELS = [
  { level: "basic", label: "Базовые работы" },
  { level: "specialized", label: "Профильные работы" },
] as const;

const PRICE_KINDS: { value: ServicePriceKind; label: string }[] = [
  { value: "unknown", label: "Стоимость уточняется" },
  { value: "exact", label: "Точная цена" },
  { value: "from", label: "Цена «от»" },
  { value: "range", label: "Диапазон" },
];
const PRICE_INCLUDES: { value: ServicePriceIncludes; label: string }[] = [
  { value: "labor", label: "Только работа" },
  { value: "labor_and_parts", label: "Работа и запчасти" },
];

export function OfferForm({ pointId, offer, onDirtyChange, onCancel, onSaved }: {
  pointId: string;
  offer: ServiceOffer | null;
  onDirtyChange: ReportDirty;
  onCancel: () => void;
  onSaved: () => void;
}) {
  const client = useQueryClient();
  const request = useCabinetRequest();
  const tags = useRequestableTags();
  const works = tags.data?.filter((tag) => tag.is_active && tag.kind === "specialization") ?? [];
  // Version being edited; replaced with the current one after a conflict.
  const [base, setBase] = useState(offer);
  const [draft, setDraft] = useState(() => offerDraft(offer));
  const [errors, setErrors] = useState<OfferErrors>({});
  const [error, setError] = useState("");
  const [conflict, setConflict] = useState(false);
  const workMissing = tags.data !== undefined && draft.workId !== "" && !works.some((work) => work.id === draft.workId);
  useReportDirty("offers", !sameOffer(draft, offerDraft(base)), onDirtyChange);

  function update(patch: Partial<OfferDraft>) {
    setDraft((current) => ({ ...current, ...patch }));
    setErrors((current) => {
      const next = { ...current };
      for (const field of Object.keys(patch) as (keyof OfferDraft)[]) delete next[field];
      return next;
    });
    setError("");
  }

  function changeWork(workId: string) {
    const work = works.find((item) => item.id === workId);
    update({ workId, ...(draft.name.trim() || !work ? {} : { name: work.name_ru }) });
  }

  function changePriceKind(priceKind: ServicePriceKind) {
    update({
      priceKind,
      priceFrom: priceKind === "unknown" ? "" : draft.priceFrom,
      priceTo: priceKind === "range" ? draft.priceTo : "",
    });
  }

  function takeSavedVersion() {
    setDraft(offerDraft(base));
    setErrors({});
    setConflict(false);
  }

  const save = useMutation({
    mutationKey: offerWriteKey(pointId),
    mutationFn: () => request<ServiceOffer>(
      `${pointPath(pointId)}/services${base ? `/${encodeURIComponent(base.id)}` : ""}`,
      {
        method: base ? "PUT" : "POST",
        body: offerPayload(draft, base?.updated_at),
        messages: {
          400: "Сервер не принял данные. Проверьте работу, название и цену.",
          404: "Услуга или сервис больше не доступны. Обновите страницу.",
        },
      },
    ),
    onSuccess: async (saved) => {
      await client.cancelQueries({ queryKey: pointOffersKey(pointId) });
      client.setQueryData<ServiceOffer[]>(pointOffersKey(pointId), (current) => [...(current ?? []).filter((item) => item.id !== saved.id), saved]
        .sort((left, right) => left.name.localeCompare(right.name, appConfig.regional.locale)));
      toast.success(base ? "Услуга обновлена" : "Услуга добавлена");
      onSaved();
    },
    onError: async (reason) => {
      if (!(reason instanceof ApiError) || reason.status !== 409) {
        setError(errorText(reason));
        return;
      }
      // The API answers 409 both for a duplicate name and for an outdated version.
      if (reason.serverMessage.includes("already exists")) {
        setErrors({ name: "Услуга с таким названием уже есть у этого сервиса" });
        setError("Измените название: услуга с таким названием уже есть.");
        return;
      }
      try {
        const items = await client.fetchQuery({ ...pointOffersOptions(request, pointId), staleTime: 0 });
        const current = items.find((item) => item.id === base?.id);
        if (current) {
          setBase(current);
          setConflict(true);
        } else {
          setError("Этой услуги больше нет в списке. Закройте форму и проверьте список.");
        }
      } catch {
        setError("Услугу изменили в другом окне, но загрузить новую версию не удалось. Ваши данные остались в форме, попробуйте ещё раз.");
      }
    },
  });

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const nextErrors = offerErrors(workMissing ? { ...draft, workId: "" } : draft);
    setErrors(nextErrors);
    setError("");
    if (Object.keys(nextErrors).length > 0) {
      setError("Исправьте отмеченные поля.");
      return;
    }
    setConflict(false);
    save.mutate();
  }

  return (
    <form className="grid gap-5" onSubmit={submit} noValidate>
      <fieldset className="grid min-w-0 gap-5" disabled={save.isPending}>
        <legend className="sr-only">Данные услуги</legend>
        {base && !base.work && <Alert tone="info">Эта услуга создана до появления справочника. Выберите работу, без неё сохранить не получится.</Alert>}
        <Field label="Работа из справочника" error={workMissing ? "Прежняя работа больше не доступна, выберите другую" : errors.workId}>
          <Select
            value={workMissing ? "" : draft.workId}
            placeholder={tags.isPending ? "Загружаем справочник…" : "Выберите работу"}
            options={WORK_LEVELS.map(({ level, label }) => ({
              label,
              options: works.filter((work) => work.level === level).map((work) => ({ value: work.id, label: work.name_ru })),
            }))}
            onValueChange={changeWork}
            disabled={!tags.data}
            aria-invalid={Boolean(errors.workId) || workMissing}
          />
        </Field>
        {tags.isError && !tags.data && (
          <Alert action={<Button variant="secondary" size="sm" className="min-h-11" loading={tags.isFetching} onClick={() => void tags.refetch()}>Повторить</Button>}>
            Не удалось загрузить справочник работ. {errorText(tags.error)}
          </Alert>
        )}
        {tags.data && works.length === 0 && <Alert tone="info">В справочнике пока нет активных работ, сохранить услугу нельзя.</Alert>}
        <div className="grid gap-4 sm:grid-cols-[minmax(0,1fr)_11rem]">
          <Field label="Название" error={errors.name}>
            <Input value={draft.name} onChange={(event) => update({ name: event.target.value })} maxLength={120} placeholder="Например, замена тормозных колодок" aria-invalid={Boolean(errors.name)} />
          </Field>
          <Field label="Длительность, минут" error={errors.duration}>
            <Input type="number" inputMode="numeric" min={1} max={10080} step={1} value={draft.duration} onChange={(event) => update({ duration: event.target.value })} aria-invalid={Boolean(errors.duration)} />
          </Field>
        </div>
        <Field label="Описание">
          <Textarea value={draft.description} onChange={(event) => update({ description: event.target.value })} maxLength={2000} rows={3} placeholder="Что входит в услугу и для каких автомобилей она подходит" />
        </Field>
        <div className="grid gap-4 sm:grid-cols-2">
          <Field label="Формат цены">
            <Select value={draft.priceKind} options={PRICE_KINDS} onValueChange={(value) => changePriceKind(value as ServicePriceKind)} />
          </Field>
          <Field label="Что входит">
            <Select value={draft.priceIncludes} options={PRICE_INCLUDES} onValueChange={(value) => update({ priceIncludes: value as ServicePriceIncludes })} />
          </Field>
          {draft.priceKind !== "unknown" && (
            <Field label={`${draft.priceKind === "exact" ? "Цена" : "Цена от"}, ${appConfig.regional.currency}`} error={errors.priceFrom}>
              <Input inputMode="decimal" value={draft.priceFrom} onChange={(event) => update({ priceFrom: event.target.value })} placeholder="120,50" aria-invalid={Boolean(errors.priceFrom)} />
            </Field>
          )}
          {draft.priceKind === "range" && (
            <Field label={`Цена до, ${appConfig.regional.currency}`} error={errors.priceTo}>
              <Input inputMode="decimal" value={draft.priceTo} onChange={(event) => update({ priceTo: event.target.value })} placeholder="180" aria-invalid={Boolean(errors.priceTo)} />
            </Field>
          )}
        </div>
        <Field label="Условия цены">
          <Textarea className="min-h-20" value={draft.priceConditions} onChange={(event) => update({ priceConditions: event.target.value })} maxLength={500} rows={2} placeholder="Например, зависит от состояния крепежа" />
        </Field>
        <label className="flex min-h-11 cursor-pointer items-center gap-3 text-sm font-semibold text-ink">
          <input type="checkbox" role="switch" checked={draft.isActive} onChange={(event) => update({ isActive: event.target.checked })} />
          Показывать клиентам и при записи
        </label>
      </fieldset>

      {conflict && base && (
        <Alert
          tone="warning"
          title="Услугу изменили в другом окне"
          action={<Button variant="secondary" size="sm" className="min-h-11" onClick={takeSavedVersion}>Взять сохранённую версию</Button>}
        >
          Сейчас сохранено: «{base.name}», {formatOfferPrice(base)}, {formatOfferDuration(base.duration_minutes)}. Ваш вариант остался в форме, повторное сохранение заменит чужие изменения.
        </Alert>
      )}
      {error && <Alert>{error}</Alert>}
      <div className="flex flex-col-reverse gap-3 sm:flex-row sm:justify-end">
        <Button variant="secondary" disabled={save.isPending} onClick={onCancel}>Отмена</Button>
        <Button type="submit" loading={save.isPending} disabled={works.length === 0}>{conflict ? "Сохранить мой вариант" : "Сохранить услугу"}</Button>
      </div>
    </form>
  );
}
