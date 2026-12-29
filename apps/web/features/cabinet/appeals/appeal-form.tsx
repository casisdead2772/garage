"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { X } from "lucide-react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState, type FormEvent } from "react";
import { toast } from "sonner";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Card, SectionHeader } from "@/components/ui/card";
import { Field, Input, Textarea } from "@/components/ui/field";
import { Skeleton } from "@/components/ui/states";
import { useCabinetRequest } from "@/features/cabinet/api";
import { errorText } from "@/lib/api-client";
import type { ClaimablePoint } from "@/lib/service-cabinet";
import { ownAppealsKey } from "./appeal-list";

const TYPES = new Set(["application/pdf", "image/jpeg", "image/png"]);
const MAX_SIZE = 10 * 1024 * 1024;
const MAX_FILES = 5;

export function AppealForm({ pointId }: { pointId: string }) {
  const request = useCabinetRequest();
  const client = useQueryClient();
  const router = useRouter();
  const point = useQuery({
    queryKey: ["cabinet", "claimable", pointId, "appeal"],
    queryFn: async () => (await request<{ item: ClaimablePoint }>(`/api/service/claimable-points/${encodeURIComponent(pointId)}`, {
      messages: { 400: "Сервис не найден", 404: "Сервис не найден" },
    })).item,
  });
  const [position, setPosition] = useState("");
  const [comment, setComment] = useState("");
  const [files, setFiles] = useState<File[]>([]);
  const [error, setError] = useState("");

  const send = useMutation({
    mutationFn: () => {
      const body = new FormData();
      body.append("point_id", pointId);
      body.append("position", position.trim());
      body.append("comment", comment.trim());
      for (const file of files) body.append("documents", file);
      return request("/api/service/appeals", {
        method: "POST",
        body,
        messages: {
          400: "Проверьте поля и файлы. Подойдут целые PDF, JPEG и PNG",
          409: "Вы уже владелец этого сервиса или ваше обращение уже рассматривается",
          413: "Файл больше 10 МБ. Выберите файл поменьше",
          429: "У вас уже несколько обращений. Дождитесь ответа",
        },
      });
    },
    onSuccess: async () => {
      toast.success("Обращение отправлено");
      await client.invalidateQueries({ queryKey: ownAppealsKey });
      router.push("/cabinet/appeals");
    },
    onError: (reason) => setError(errorText(reason)),
  });

  function add(chosen: File[]) {
    setError("");
    if (chosen.some((file) => !TYPES.has(file.type))) return setError("Подойдут только PDF, JPEG и PNG");
    if (chosen.some((file) => file.size > MAX_SIZE)) return setError("Файл больше 10 МБ. Выберите файл поменьше");
    if (files.length + chosen.length > MAX_FILES) return setError(`Можно приложить не больше ${MAX_FILES} файлов`);
    setFiles([...files, ...chosen]);
  }

  function submit(event: FormEvent) {
    event.preventDefault();
    setError("");
    if (files.length === 0) return setError("Приложите хотя бы один документ");
    send.mutate();
  }

  if (point.isPending) return <Skeleton className="h-96" />;
  if (point.isError) {
    return <Alert title="Не удалось открыть сервис" action={<Button asChild size="sm" variant="secondary" className="min-h-11"><Link href="/cabinet/connect">Найти сервис</Link></Button>}>{errorText(point.error)}</Alert>;
  }

  return (
    <div className="grid gap-6">
      <SectionHeader as="h1" title="Докажите, что сервис ваш" description="Если нет доступа к номеру сервиса, приложите документы. Решение примет администратор." />
      <Card>
        <p className="break-words font-bold">{point.data.name}</p>
        <p className="mt-1 text-sm text-muted">{[point.data.address, point.data.city].filter(Boolean).join(", ")}</p>
        <form className="mt-6 grid gap-5" onSubmit={submit}>
          <Field label="Кто вы в этом сервисе"><Input value={position} onChange={(event) => setPosition(event.target.value)} placeholder="Например, владелец или директор" minLength={2} maxLength={200} required /></Field>
          <Field label="Что произошло"><Textarea value={comment} onChange={(event) => setComment(event.target.value)} placeholder="Например: номер в карточке старый, у нас его больше нет" minLength={10} maxLength={2000} required /></Field>
          <div className="grid gap-3">
            <Field label="Документы" hint="Регистрация фирмы, договор аренды, счёт. PDF, JPEG или PNG, до 5 файлов по 10 МБ. Их увидят только администраторы.">
              <Input
                className="file:mr-3 file:rounded-lg file:border-0 file:bg-brand-soft file:px-3 file:py-1.5 file:text-sm file:font-semibold file:text-brand-dark"
                type="file"
                accept="application/pdf,image/jpeg,image/png"
                multiple
                onChange={(event) => {
                  add([...(event.target.files ?? [])]);
                  event.target.value = "";
                }}
              />
            </Field>
            {files.length > 0 && (
              <ul className="grid gap-2" aria-label="Приложенные документы">
                {files.map((file, index) => (
                  <li className="flex items-center gap-2 rounded-xl border border-line pl-4 text-sm" key={`${file.name}-${index}`}>
                    <span className="min-w-0 flex-1 truncate">{file.name}</span>
                    <Button variant="ghost" size="icon" aria-label={`Убрать ${file.name}`} onClick={() => setFiles(files.filter((_, other) => other !== index))}><X className="size-4" aria-hidden="true" /></Button>
                  </li>
                ))}
              </ul>
            )}
          </div>
          {point.data.ownership === "owned" && <p className="text-sm leading-6 text-muted">У сервиса уже есть владелец. Мы спросим его, на ответ даётся 3 дня. Ваш телефон и документы он не увидит.</p>}
          {error && <Alert>{error}</Alert>}
          <Button type="submit" block loading={send.isPending}>Отправить обращение</Button>
        </form>
      </Card>
    </div>
  );
}
