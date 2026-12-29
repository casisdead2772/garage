"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { ArrowLeft, Camera, Paperclip, Plus, ScanText, X } from "lucide-react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useRef, useState, type ChangeEvent, type FormEvent } from "react";
import { toast } from "sonner";
import { Alert } from "@/components/ui/alert";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, SectionHeader } from "@/components/ui/card";
import { ConfirmDialog } from "@/components/ui/confirm-dialog";
import { DatePicker } from "@/components/ui/date-picker";
import { Field, Input, Textarea } from "@/components/ui/field";
import { Skeleton } from "@/components/ui/states";
import { cabinetUrl } from "@/features/cabinet/cabinet-page";
import { errorText } from "@/lib/api-client";
import { formatMoney, todayInRegion } from "@/lib/garage";
import { reportTitle, type Recognition, type ReportPhoto, type ServiceReport } from "@/lib/reports";
import { deletePhoto, deleteReport, fetchReport, recognizePhoto, reportKeys, saveReport, sendReport, servicePhotoUrl, uploadPhoto } from "./api";
import { applyRecognition, draftLineTotal, newLine, toDraft, toInput, type Draft, type Line } from "./draft";
import { LineEditor } from "./line-editor";
import { PhotoList } from "./photo-list";
import { ShareReport } from "./share-report";

const MAX_PHOTOS = 10;
const MAX_LINES = 40;

export function ReportEditor({ pointId, reportId }: { pointId: string; reportId: string }) {
  const query = useQuery({ queryKey: reportKeys.detail(pointId, reportId), queryFn: () => fetchReport(pointId, reportId), gcTime: 0 });
  return (
    <div className="grid min-w-0 gap-5">
      <p><Link className="inline-flex min-h-11 items-center gap-2 text-sm font-semibold text-brand underline-offset-4 hover:underline" href={cabinetUrl("/cabinet/reports", pointId)}><ArrowLeft className="size-4" aria-hidden="true" />Все отчёты</Link></p>
      {query.isPending && <div className="grid gap-4" role="status" aria-label="Загружаем отчёт"><Skeleton className="h-10 w-1/2" /><Skeleton className="h-72" /></div>}
      {query.isError && (
        <Alert title="Не удалось загрузить отчёт" action={<Button size="sm" variant="secondary" loading={query.isFetching} onClick={() => void query.refetch()}>Повторить</Button>}>{errorText(query.error)}</Alert>
      )}
      {/* A saved version starts the form anew; new photos keep what is typed. */}
      {query.data && <Editor report={query.data} pointId={pointId} key={query.data.version} />}
    </div>
  );
}

function Editor({ report, pointId }: { report: ServiceReport; pointId: string }) {
  const router = useRouter();
  const queryClient = useQueryClient();
  const key = reportKeys.detail(pointId, report.id);
  const [initial] = useState(() => toDraft(report));
  const [draft, setDraft] = useState(initial);
  const [problem, setProblem] = useState("");
  const change = (patch: Partial<Draft>) => setDraft((current) => ({ ...current, ...patch }));
  const isDirty = draft !== initial;
  const isSent = report.status === "completed";
  const isWalkIn = !report.booking_id && !report.booking_request_id;

  const save = useMutation({
    mutationFn: () => saveReport(pointId, report.id, toInput(draft, report.version)),
    onSuccess: (saved) => {
      toast.success("Черновик сохранён");
      queryClient.setQueryData(key, saved);
    },
  });
  const send = useMutation({
    mutationFn: () => sendReport(pointId, report.id, toInput(draft, report.version)),
    onSuccess: (sent) => {
      toast.success(isSent ? "Исправленный отчёт сохранён" : "Отчёт готов");
      // The page stays open: the link for the customer is offered on it.
      queryClient.setQueryData(key, sent);
      window.scrollTo({ top: 0 });
    },
  });
  const remove = useMutation({
    mutationFn: () => deleteReport(pointId, report.id),
    onSuccess: () => {
      toast.success("Черновик удалён");
      router.push(cabinetUrl("/cabinet/reports", pointId));
    },
    onError: (error) => toast.error(errorText(error)),
  });
  const isBusy = save.isPending || send.isPending || remove.isPending;
  const error = problem || (send.error ?? save.error);

  useEffect(() => {
    if (!isDirty || send.isSuccess || remove.isSuccess) return;
    const warn = (event: BeforeUnloadEvent) => event.preventDefault();
    window.addEventListener("beforeunload", warn);
    return () => window.removeEventListener("beforeunload", warn);
  }, [isDirty, send.isSuccess, remove.isSuccess]);

  const changeLine = (lineKey: string, patch: Partial<Line>) => setDraft((current) => ({
    ...current, lines: current.lines.map((line) => line.key === lineKey ? { ...line, ...patch } : line),
  }));
  const addLine = (kind: Line["kind"]) => setDraft((current) => ({ ...current, lines: [...current.lines, newLine(kind)] }));
  const total = draft.lines.reduce((sum, line) => sum + draftLineTotal(line), 0);
  const uncertainCount = draft.lines.filter((line) => line.uncertain).length;

  function submit(event: FormEvent) {
    event.preventDefault();
    save.reset();
    if (draft.lines.length === 0) {
      setProblem("Добавьте хотя бы одну работу или запчасть");
      return;
    }
    setProblem("");
    send.mutate();
  }

  return (
    <form className="grid min-w-0 gap-5" onSubmit={submit}>
      <SectionHeader
        as="h1"
        title={reportTitle(report)}
        description={isSent ? report.customer_phone ? "Отчёт отправлен на номер клиента. Если отправить исправленный, он придёт ещё раз." : "Телефона клиента нет, поэтому отправьте ему ссылку. Исправления появятся по той же ссылке." : "Проверьте работы, укажите цену и пробег и отправьте отчёт клиенту."}
        action={<Badge tone={isSent ? "success" : "neutral"}>{isSent ? "Отправлен" : "Черновик"}</Badge>}
      />
      {isSent && <ShareReport pointId={pointId} report={report} />}
      <Card>
        {isWalkIn ? (
          <div className="grid gap-4 sm:grid-cols-2">
            <Field label="Имя клиента"><Input value={draft.customerName} onChange={(event) => change({ customerName: event.target.value })} required maxLength={200} disabled={isBusy} /></Field>
            <Field label="Телефон клиента" hint="Без телефона отправьте отчёт ссылкой"><Input type="tel" value={draft.customerPhone} onChange={(event) => change({ customerPhone: event.target.value })} maxLength={32} disabled={isBusy} /></Field>
            <Field label="Автомобиль"><Input value={draft.vehicle} onChange={(event) => change({ vehicle: event.target.value })} maxLength={500} disabled={isBusy} /></Field>
            <Field label="Номер автомобиля"><Input value={draft.plate} onChange={(event) => change({ plate: event.target.value })} maxLength={32} disabled={isBusy} /></Field>
          </div>
        ) : (
          <p className="break-words leading-7"><strong>{report.customer_name}</strong>{report.customer_phone && `, ${report.customer_phone}`}<span className="block text-sm text-muted">{[report.vehicle_description, report.vehicle_plate].filter(Boolean).join(", ") || "Автомобиль не указан"}</span></p>
        )}
        <div className="mt-4 grid gap-4 sm:grid-cols-2">
          <Field
            label="Пробег, км"
            hint={draft.odometer ? undefined : "Без пробега у клиента сдвинется только дата напоминания."}
            error={draft.uncertain.includes("odometer") ? "Проверьте: на фото видно плохо" : undefined}
          >
            <Input type="number" inputMode="numeric" value={draft.odometer} onChange={(event) => change({ odometer: event.target.value, uncertain: draft.uncertain.filter((field) => field !== "odometer") })} min={0} max={2000000} disabled={isBusy} placeholder="120000" />
          </Field>
          <Field label="Дата работы"><DatePicker value={draft.performedOn} max={todayInRegion()} disabled={isBusy} onValueChange={(performedOn) => change({ performedOn })} /></Field>
        </div>
      </Card>

      <PhotoCard report={report} pointId={pointId} disabled={isBusy} onRecognized={(result) => setDraft((current) => applyRecognition(current, result))} />

      <Card>
        <SectionHeader title="Работы и запчасти" />
        {uncertainCount > 0 && <Alert className="mt-4" tone="warning">Проверьте отмеченные строки: на фото их видно плохо.</Alert>}
        {draft.lines.length > 0 && (
          <ul className="mt-4 grid gap-3">
            {draft.lines.map((line) => (
              <LineEditor
                line={line}
                currency={report.currency}
                disabled={isBusy}
                onChange={(patch) => changeLine(line.key, patch)}
                onRemove={() => change({ lines: draft.lines.filter((item) => item.key !== line.key) })}
                key={line.key}
              />
            ))}
          </ul>
        )}
        {draft.lines.length < MAX_LINES && (
          <div className="mt-4 flex flex-wrap gap-2">
            <Button size="sm" variant="secondary" disabled={isBusy} onClick={() => addLine("labor")}><Plus className="size-4" aria-hidden="true" />Работа</Button>
            <Button size="sm" variant="secondary" disabled={isBusy} onClick={() => addLine("part")}><Plus className="size-4" aria-hidden="true" />Запчасть</Button>
          </div>
        )}
        <p className="mt-5 flex justify-between gap-4 border-t border-line pt-4 text-lg font-bold"><span>Итого</span><span>{formatMoney(total, report.currency)}</span></p>
        {draft.uncertain.includes("total") && <p className="mt-1 text-sm text-warning">Сумма строк не сошлась с итогом на фото или итог видно плохо. Проверьте цены.</p>}
      </Card>

      <Card>
        <Field label="Рекомендации клиенту" hint="Необязательно" error={draft.uncertain.includes("recommendations") ? "Проверьте: на фото видно плохо" : undefined}>
          <Textarea value={draft.recommendations} onChange={(event) => change({ recommendations: event.target.value, uncertain: draft.uncertain.filter((field) => field !== "recommendations") })} maxLength={3000} disabled={isBusy} placeholder="Через 5000 км проверить тормозные колодки" />
        </Field>
      </Card>

      {error && <Alert>{typeof error === "string" ? error : errorText(error)}</Alert>}
      <div className="flex flex-col gap-3 sm:flex-row sm:flex-wrap">
        <Button size="lg" type="submit" loading={send.isPending} disabled={isBusy}>{isSent ? "Отправить исправленный" : draft.customerPhone.trim() ? "Отправить клиенту" : "Завершить отчёт"}</Button>
        {!isSent && (
          <>
            <Button size="lg" variant="secondary" loading={save.isPending} disabled={isBusy || !isDirty} onClick={() => { setProblem(""); send.reset(); save.mutate(); }}>Сохранить черновик</Button>
            <ConfirmDialog
              trigger={<Button size="lg" variant="ghost" loading={remove.isPending} disabled={isBusy}>Удалить черновик</Button>}
              title="Удалить черновик?"
              description="Вместе с ним удалятся его фото. Запись клиента останется."
              confirmLabel="Удалить"
              destructive
              onConfirm={() => remove.mutate()}
            />
          </>
        )}
      </div>
    </form>
  );
}

function PhotoCard({ report, pointId, disabled, onRecognized }: {
  report: ServiceReport;
  pointId: string;
  disabled: boolean;
  onRecognized: (result: Recognition) => void;
}) {
  const queryClient = useQueryClient();
  const camera = useRef<HTMLInputElement>(null);
  const picker = useRef<HTMLInputElement>(null);
  const [note, setNote] = useState<Recognition["status"] | null>(null);
  const isDemo = report.recognition === "demo";
  const setPhotos = (update: (photos: ReportPhoto[]) => ReportPhoto[]) => queryClient.setQueryData<ServiceReport>(
    reportKeys.detail(pointId, report.id), (current) => current && { ...current, photos: update(current.photos) });

  const upload = useMutation({
    mutationFn: (file: File) => uploadPhoto(pointId, report.id, file),
    onSuccess: (photo) => setPhotos((photos) => [...photos, photo]),
  });
  const remove = useMutation({
    mutationFn: (photoId: string) => deletePhoto(pointId, report.id, photoId),
    onSuccess: (_, photoId) => setPhotos((photos) => photos.filter((photo) => photo.id !== photoId)),
  });
  const recognize = useMutation({
    mutationFn: (photoId: string) => recognizePhoto(pointId, report.id, photoId),
    onMutate: () => setNote(null),
    onSuccess: (result) => {
      setNote(result.status);
      if (result.status !== "unreadable") onRecognized(result);
    },
  });
  const isBusy = disabled || upload.isPending || remove.isPending || recognize.isPending;
  const error = upload.error ?? remove.error ?? recognize.error;
  function choose(event: ChangeEvent<HTMLInputElement>) {
    const file = event.target.files?.[0];
    event.target.value = "";
    start();
    if (file) upload.mutate(file);
  }
  const start = () => { upload.reset(); remove.reset(); recognize.reset(); };

  return (
    <Card>
      <SectionHeader
        title="Фото заказ-наряда"
        description={report.recognition ? "Сфотографируйте бумажный лист, и мы заполним строки. Клиент тоже увидит фото." : "Необязательно. Клиент увидит фото вместе с отчётом."}
        action={isDemo && <Badge tone="warning">Распознавание: демо</Badge>}
      />
      <div className="mt-4 grid gap-4">
        <PhotoList photos={report.photos} url={servicePhotoUrl(pointId, report.id)}>
          {(photo) => (
            <div className="flex items-center gap-1">
              {report.recognition && <Button className="min-w-0 flex-1 px-2" size="sm" variant="secondary" disabled={isBusy} loading={recognize.isPending && recognize.variables === photo.id} onClick={() => { start(); recognize.mutate(photo.id); }}><ScanText className="size-4" aria-hidden="true" />Распознать</Button>}
              <Button size="icon" variant="ghost" disabled={isBusy} onClick={() => { start(); remove.mutate(photo.id); }} aria-label={`Удалить фото: ${photo.name}`}><X className="size-4" aria-hidden="true" /></Button>
            </div>
          )}
        </PhotoList>
        {report.photos.length < MAX_PHOTOS && (
          <div className="flex flex-wrap gap-2">
            <Button variant="secondary" disabled={isBusy} loading={upload.isPending} onClick={() => camera.current?.click()}><Camera className="size-4" aria-hidden="true" />Сфотографировать</Button>
            <Button variant="ghost" disabled={isBusy} onClick={() => picker.current?.click()}><Paperclip className="size-4" aria-hidden="true" />Выбрать файл</Button>
          </div>
        )}
        <input ref={camera} className="hidden" type="file" accept="image/jpeg,image/png" capture="environment" aria-label="Сфотографировать" onChange={choose} />
        <input ref={picker} className="hidden" type="file" accept="image/jpeg,image/png,application/pdf" aria-label="Выбрать файл" onChange={choose} />
        {note === "complete" && <Alert tone="success">Строки заполнены по фото.{isDemo && " Это демонстрация: данные вымышленные и не связаны с вашим фото."} Проверьте их перед отправкой.</Alert>}
        {note === "partial" && <Alert tone="warning">Удалось прочитать только часть.{isDemo && " Это демонстрация: данные вымышленные."} Проверьте строки и допишите остальное.</Alert>}
        {note === "unreadable" && <Alert tone="warning">Не удалось прочитать фото. Снимите лист ближе и при хорошем свете или заполните отчёт вручную.</Alert>}
        {error && <Alert>{errorText(error)}</Alert>}
      </div>
    </Card>
  );
}
