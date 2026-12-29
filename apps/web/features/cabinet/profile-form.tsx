"use client";

import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Save, Undo2 } from "lucide-react";
import { useState, type FormEvent } from "react";
import { toast } from "sonner";
import { OPENING_HOURS_DAY_SHORT_LABELS, OPENING_HOURS_WEEKDAYS } from "@/app/components/opening-hours";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Field, Input, PhoneInput, Textarea } from "@/components/ui/field";
import { appConfig } from "@/config/app";
import { ApiError, errorText } from "@/lib/api-client";
import type { ServiceProfilePoint } from "@/lib/service-cabinet";
import { pointPath, pointWriteKey, replaceCachedPoint, useCabinetRequest, usePointWriting, useReloadPoint } from "./api";
import { hoursErrors } from "./hours/hours-draft";
import { HoursEditor } from "./hours/hours-editor";
import {
  PROFILE_FIELD_LABELS,
  isValidPhone,
  profileDraft,
  profilePatch,
  rebaseProfile,
  sameProfile,
  withProtocol,
  type ProfileDraft,
  type ProfileField,
  type ProfilePart,
} from "./profile-draft";
import { useLeaveWarning } from "./unsaved-changes";

type FormState = {
  /** Last `point` prop that was processed. */
  seen: ServiceProfilePoint;
  /** Version the draft is based on; goes into the request. */
  updatedAt: string;
  base: ProfileDraft;
  draft: ProfileDraft;
  conflicts: ProfileField[];
};

function initialState(point: ServiceProfilePoint): FormState {
  const base = profileDraft(point);
  return { seen: point, updatedAt: point.updated_at, base, draft: base, conflicts: [] };
}

function receivePoint(state: FormState, point: ServiceProfilePoint): FormState {
  if (point.updated_at === state.updatedAt) return { ...state, seen: point };
  const base = profileDraft(point);
  return { seen: point, updatedAt: point.updated_at, base, ...rebaseProfile(state.draft, state.base, base) };
}

export function ProfileForm({ point, part }: { point: ServiceProfilePoint; part: ProfilePart }) {
  const client = useQueryClient();
  const request = useCabinetRequest();
  const reloadPoint = useReloadPoint(point.id);
  const writing = usePointWriting(point.id);
  const [form, setForm] = useState(() => initialState(point));
  const [phoneError, setPhoneError] = useState("");
  const [error, setError] = useState("");

  // The point also changes after a photo upload, a conflict or a background reload.
  if (form.seen !== point) setForm(receivePoint(form, point));

  const { draft, base, conflicts } = form;
  const dirty = !sameProfile(draft, base);
  const dayErrors = hoursErrors(draft.hours);
  useLeaveWarning(dirty);

  function update(patch: Partial<ProfileDraft>) {
    setForm((current) => ({ ...current, draft: { ...current.draft, ...patch } }));
    setError("");
  }

  function undo() {
    setForm((current) => ({ ...current, draft: current.base, conflicts: [] }));
    setError("");
    setPhoneError("");
  }

  const save = useMutation({
    mutationKey: pointWriteKey(point.id),
    mutationFn: () => request<ServiceProfilePoint>(pointPath(point.id), {
      method: "PATCH",
      body: profilePatch(draft, form.updatedAt, part),
      messages: { 400: part === "hours" ? "Сервер не принял часы работы. Проверьте время." : "Сервер не принял данные. Проверьте телефон и адрес сайта." },
    }),
    onSuccess: async (saved) => {
      setForm((current) => ({ ...initialState(saved), seen: current.seen }));
      toast.success("Изменения сохранены");
      await replaceCachedPoint(client, saved);
    },
    onError: async (reason) => {
      if (!(reason instanceof ApiError) || reason.status !== 409) {
        setError(errorText(reason));
        return;
      }
      setError(await reloadPoint()
        ? "Карточку изменили в другом окне. Мы загрузили новые данные и оставили ваши правки. Проверьте форму и сохраните ещё раз."
        : "Карточку изменили в другом окне, но загрузить новые данные не удалось. Ваши правки остались в форме, попробуйте сохранить позже.");
    },
  });

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (writing) return;
    setError("");
    if (part === "contacts" && !isValidPhone(draft.phone)) {
      setPhoneError(`Укажите номер в международном формате, например ${appConfig.regional.phoneExample}`);
      setError("Исправьте номер телефона.");
      return;
    }
    const wrongDays = OPENING_HOURS_WEEKDAYS.filter((weekday) => dayErrors[weekday]);
    if (wrongDays.length > 0) {
      setError(`Исправьте часы работы: ${wrongDays.map((weekday) => OPENING_HOURS_DAY_SHORT_LABELS[weekday]).join(", ")}.`);
      return;
    }
    save.mutate();
  }

  return (
    <form onSubmit={submit}>
      <fieldset className="grid min-w-0 gap-5" disabled={writing}>
        <legend className="sr-only">{part === "hours" ? "Часы работы" : "Контакты и описание"}</legend>
        {part === "hours" && <HoursEditor value={draft.hours} errors={dayErrors} onChange={(hours) => update({ hours })} />}
        {part === "contacts" && <><div className="grid gap-4 sm:grid-cols-2">
          <Field label="Телефон" error={phoneError}>
            <PhoneInput value={draft.phone} onChange={(event) => { update({ phone: event.target.value }); setPhoneError(""); }} placeholder={appConfig.regional.phoneExample} autoComplete="tel" aria-invalid={Boolean(phoneError)} />
          </Field>
          <Field label="Сайт">
            <Input
              type="url"
              value={draft.website}
              onChange={(event) => update({ website: event.target.value })}
              onBlur={() => { if (withProtocol(draft.website) !== draft.website) update({ website: withProtocol(draft.website) }); }}
              placeholder={`https://${appConfig.domain}`}
              maxLength={2048}
              autoComplete="url"
            />
          </Field>
        </div>
        <Field label="Описание" hint={`${draft.description.length} из 5000`}>
          <Textarea className="min-h-32" value={draft.description} onChange={(event) => update({ description: event.target.value })} placeholder="Расскажите, какие работы выполняет сервис" maxLength={5000} rows={5} />
        </Field>
        <p className="text-sm leading-6 text-muted">Если оставить поле пустым, его значение исчезнет из публичной карточки.</p></>}
      </fieldset>

      <div className="mt-5 grid gap-3">
        {conflicts.length > 0 && (
          <Alert tone="warning">
            В другом окне тоже изменили: {conflicts.map((field) => PROFILE_FIELD_LABELS[field]).join(", ")}. В форме остался ваш вариант, при сохранении он заменит чужой. Чтобы увидеть чужие данные, нажмите «Отменить правки».
          </Alert>
        )}
        {error && <Alert>{error}</Alert>}
        <div className="flex flex-wrap items-center gap-3">
          <Button type="submit" className="w-full sm:w-auto" loading={save.isPending} disabled={writing || !dirty}>
            {!save.isPending && <Save className="size-4" aria-hidden="true" />}
            Сохранить изменения
          </Button>
          {dirty && (
            <Button variant="ghost" className="w-full sm:w-auto" disabled={writing} onClick={undo}>
              <Undo2 className="size-4" aria-hidden="true" /> Отменить правки
            </Button>
          )}
          <p className="text-sm text-muted" role="status">{dirty ? "Есть несохранённые изменения" : ""}</p>
        </div>
      </div>
    </form>
  );
}
