"use client";

import { useMutation, useQueryClient } from "@tanstack/react-query";
import { ImageUp, Store } from "lucide-react";
import Image from "next/image";
import { useEffect, useRef, useState } from "react";
import { toast } from "sonner";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Field, Input } from "@/components/ui/field";
import { ApiError, errorText } from "@/lib/api-client";
import { serviceDisplayName, type ServiceProfilePoint } from "@/lib/service-cabinet";
import { servicePointImageUrl } from "@/lib/service-point-image";
import { pointPath, pointWriteKey, replaceCachedPoint, useCabinetRequest, usePointWriting, useReloadPoint } from "./api";

const ALLOWED_PHOTO_TYPES = new Set(["image/jpeg", "image/png", "image/webp"]);
const MAX_PHOTO_SIZE = 5 * 1024 * 1024;

function photoProblem(file: File): string {
  if (!ALLOWED_PHOTO_TYPES.has(file.type)) return "Подойдут только изображения JPEG, PNG и WebP.";
  if (file.size > MAX_PHOTO_SIZE) return "Фото больше 5 МиБ. Выберите файл поменьше.";
  return "";
}

export function PhotoUpload({ point }: { point: ServiceProfilePoint }) {
  const client = useQueryClient();
  const request = useCabinetRequest();
  const reloadPoint = useReloadPoint(point.id);
  const writing = usePointWriting(point.id);
  const inputRef = useRef<HTMLInputElement>(null);
  const [selected, setSelected] = useState<{ file: File; preview: string } | null>(null);
  const [error, setError] = useState("");
  const imageUrl = selected?.preview ?? servicePointImageUrl(point.image_url);

  useEffect(() => {
    if (!selected) return;
    return () => URL.revokeObjectURL(selected.preview);
  }, [selected]);

  function clearSelection() {
    setSelected(null);
    if (inputRef.current) inputRef.current.value = "";
  }

  function choose(file: File | undefined) {
    const problem = file ? photoProblem(file) : "";
    setError(problem);
    if (file && !problem) setSelected({ file, preview: URL.createObjectURL(file) });
    else clearSelection();
  }

  const upload = useMutation({
    mutationKey: pointWriteKey(point.id),
    mutationFn: (file: File) => {
      const body = new FormData();
      body.append("updated_at", point.updated_at);
      body.append("photo", file);
      return request<ServiceProfilePoint>(`${pointPath(point.id)}/photo`, {
        method: "POST",
        body,
        messages: {
          400: "Файл не похож на изображение JPEG, PNG или WebP. Выберите другое фото.",
          413: "Фото больше 5 МиБ. Выберите файл поменьше.",
        },
      });
    },
    onSuccess: async (saved) => {
      clearSelection();
      toast.success("Главное фото обновлено");
      await replaceCachedPoint(client, saved);
    },
    onError: async (reason) => {
      if (!(reason instanceof ApiError) || reason.status !== 409) {
        setError(errorText(reason));
        return;
      }
      setError(await reloadPoint()
        ? "Карточку изменили в другом окне. Новые данные загружены, нажмите «Загрузить фото» ещё раз."
        : "Карточку изменили в другом окне, но загрузить новые данные не удалось. Попробуйте позже.");
    },
  });

  return (
    <section className="grid gap-4 rounded-2xl border border-line bg-canvas/60 p-4 sm:grid-cols-[180px_minmax(0,1fr)] sm:p-5" aria-labelledby={`photo-${point.id}`}>
      <div className="relative flex h-44 items-center justify-center overflow-hidden rounded-xl border border-line bg-white">
        {imageUrl ? (
          <Image className="object-cover" src={imageUrl} alt={selected ? "Выбранное фото" : `Фото: ${serviceDisplayName(point)}`} fill unoptimized />
        ) : (
          <p className="grid justify-items-center gap-2 p-4 text-center text-sm text-muted">
            <Store className="size-7 text-brand" aria-hidden="true" /> Фото ещё не добавлено
          </p>
        )}
      </div>
      <div className="grid min-w-0 content-start gap-3">
        <h4 className="text-base font-bold text-ink" id={`photo-${point.id}`}>Главное фото</h4>
        <Field label="Выберите файл" hint="JPEG, PNG или WebP, не более 5 МиБ">
          <Input
            className="file:mr-3 file:rounded-lg file:border-0 file:bg-brand-soft file:px-3 file:py-1.5 file:text-sm file:font-semibold file:text-brand-dark"
            ref={inputRef}
            type="file"
            accept="image/jpeg,image/png,image/webp,.jpg,.jpeg,.png,.webp"
            disabled={writing}
            onChange={(event) => choose(event.target.files?.[0])}
          />
        </Field>
        {error && <Alert>{error}</Alert>}
        {selected && (
          <div className="flex flex-wrap gap-2">
            <Button loading={upload.isPending} disabled={writing} onClick={() => { setError(""); upload.mutate(selected.file); }}>
              {!upload.isPending && <ImageUp className="size-4" aria-hidden="true" />} Загрузить фото
            </Button>
            <Button variant="ghost" disabled={writing} onClick={() => { clearSelection(); setError(""); }}>Отмена</Button>
          </div>
        )}
      </div>
    </section>
  );
}
