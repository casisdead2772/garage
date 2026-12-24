"use client";

import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Send } from "lucide-react";
import { useState, type FormEvent } from "react";
import { toast } from "sonner";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Field, Input, Textarea } from "@/components/ui/field";
import { Select } from "@/components/ui/select";
import { appConfig } from "@/config/app";
import { ApiError, errorText } from "@/lib/api-client";
import { safeExternalUrl } from "@/lib/auto-service-points";
import { TAG_STATUS_LABELS, type ServicePointTag } from "@/lib/service-cabinet";
import { pointPath, pointTagsKey, useCabinetRequest, useRequestableTags } from "./api";
import { withProtocol } from "./profile-draft";
import { useReportDirty, type ReportDirty } from "./unsaved-changes";

const TAG_GROUPS = [
  { kind: "specialization", label: "Виды работ" },
  { kind: "vehicle_make", label: "Марки автомобилей" },
] as const;

/** `initial` is a rejected request that is being sent again. */
export function TagRequestForm({ pointId, items, initial, onDirtyChange, onSent }: {
  pointId: string;
  items: ServicePointTag[];
  initial: ServicePointTag | null;
  onDirtyChange: ReportDirty;
  onSent: () => void;
}) {
  const client = useQueryClient();
  const request = useCabinetRequest();
  const available = useRequestableTags();
  const startUrl = initial?.evidence.url ?? "";
  const startComment = initial?.evidence.comment ?? "";
  const [tagId, setTagId] = useState(initial?.tag.id ?? "");
  const [url, setUrl] = useState(startUrl);
  const [comment, setComment] = useState(startComment);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  const tags = available.data?.filter((tag) => tag.is_active) ?? [];
  const dirty = (url !== "" && url !== startUrl) || (comment !== "" && comment !== startComment);
  useReportDirty("tags", dirty, onDirtyChange);

  const send = useMutation({
    mutationFn: (evidence: { url: string; comment: string }) => request<ServicePointTag>(`${pointPath(pointId)}/tags`, {
      method: "POST",
      body: { tag_id: tagId, evidence },
      messages: { 400: "Проверьте ссылку и комментарий: комментарий должен быть от 3 до 2000 символов." },
    }),
    onSuccess: async (saved, evidence) => {
      await client.cancelQueries({ queryKey: pointTagsKey(pointId) });
      client.setQueryData<ServicePointTag[]>(pointTagsKey(pointId), (current) => [...(current ?? []).filter((item) => item.tag.id !== saved.tag.id), saved]);
      setTagId("");
      setUrl("");
      setComment("");
      // A repeated request keeps the evidence that is already under review.
      const kept = saved.evidence.comment !== evidence.comment || safeExternalUrl(saved.evidence.url ?? "") !== safeExternalUrl(evidence.url);
      if (kept) {
        setNotice(`Заявка «${saved.tag.name_ru}» уже была на проверке. Действует она, новая ссылка и комментарий не сохранены.`);
      } else {
        toast.success("Заявка отправлена на проверку");
        onSent();
      }
    },
    onError: async (reason) => {
      if (!(reason instanceof ApiError) || reason.status !== 409) {
        setError(errorText(reason));
        return;
      }
      setTagId("");
      await client.invalidateQueries({ queryKey: pointTagsKey(pointId) });
      setError("Эта позиция уже подтверждена, новая заявка не нужна. Выберите другую.");
    },
  });

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError("");
    setNotice("");
    if (!safeExternalUrl(url.trim())) {
      setError("Ссылка должна начинаться с https:// или http://.");
      return;
    }
    if (comment.trim().length < 3) {
      setError("Напишите комментарий не короче 3 символов.");
      return;
    }
    send.mutate({ url: url.trim(), comment: comment.trim() });
  }

  return (
    <form className="grid gap-4 rounded-2xl bg-canvas p-4 sm:p-5" onSubmit={submit}>
      <h4 className="text-base font-bold text-ink">{initial ? `Повторная заявка: ${initial.tag.name_ru}` : "Добавить специализацию или марку"}</h4>
      <Field label="Специализация или марка">
        <Select
          value={tagId}
          placeholder={available.isPending ? "Загружаем список…" : "Выберите из списка"}
          options={TAG_GROUPS.map(({ kind, label }) => ({
            label,
            options: tags.filter((tag) => tag.kind === kind).map((tag) => {
              const status = items.find((item) => item.tag.id === tag.id)?.status;
              return {
                value: tag.id,
                label: status ? `${tag.name_ru} (${TAG_STATUS_LABELS[status].toLowerCase()})` : tag.name_ru,
                disabled: status === "verified" || status === "pending",
              };
            }),
          }))}
          onValueChange={setTagId}
          required
          disabled={send.isPending || !available.data}
        />
      </Field>
      {available.isError && !available.data && (
        <Alert action={<Button variant="secondary" size="sm" className="min-h-11" loading={available.isFetching} onClick={() => void available.refetch()}>Повторить</Button>}>
          Не удалось загрузить список. {errorText(available.error)}
        </Alert>
      )}
      {available.data && tags.length === 0 && <p className="text-sm text-muted">Сейчас нет специализаций и марок для заявки.</p>}
      <Field label="Ссылка на подтверждение" hint="Например, сертификат или фото документа">
        <Input type="url" autoFocus={initial !== null} value={url} onChange={(event) => setUrl(event.target.value)} onBlur={() => setUrl(withProtocol(url))} placeholder={`https://${appConfig.domain}/certificate`} maxLength={2048} required disabled={send.isPending} />
      </Field>
      <Field label="Комментарий">
        <Textarea value={comment} onChange={(event) => setComment(event.target.value)} placeholder="Кратко опишите, что подтверждает документ" minLength={3} maxLength={2000} rows={3} required disabled={send.isPending} />
      </Field>
      {error && <Alert>{error}</Alert>}
      {notice && <Alert tone="info">{notice}</Alert>}
      <Button type="submit" className="w-full sm:w-fit" loading={send.isPending} disabled={tags.length === 0}>
        {!send.isPending && <Send className="size-4" aria-hidden="true" />} Отправить на проверку
      </Button>
    </form>
  );
}
