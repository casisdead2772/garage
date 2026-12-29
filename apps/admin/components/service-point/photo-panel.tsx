'use client';

import { ImageUp, Trash2 } from 'lucide-react';
import Image from 'next/image';
import { useEffect, useRef, useState } from 'react';
import { toast } from 'sonner';
import { CARD_CONFLICT, pointPath, ReloadButton, useReportDirty, type EditorProps } from './section';
import { RequestError } from '@/components/request-error';
import { Button } from '@/components/ui/button';
import { Card, SectionHeader } from '@/components/ui/card';
import { ConfirmDialog } from '@/components/ui/confirm-dialog';
import { Field, Input } from '@/components/ui/field';
import { fromResponse, type AdminPointResponse } from '@/lib/admin-point';
import { apiRequest } from '@/lib/api-client';
import { servicePointImageUrl } from '@/lib/service-point-image';

const PHOTO_TYPES = ['image/jpeg', 'image/png', 'image/webp'];
const MAX_PHOTO_SIZE = 5 * 1024 * 1024;

export function PhotoPanel({ point, onSaved, onDirty }: EditorProps) {
  const inputRef = useRef<HTMLInputElement>(null);
  const [selected, setSelected] = useState<{ file: File; preview: string } | null>(null);
  const [fileError, setFileError] = useState('');
  const [error, setError] = useState<unknown>(null);
  const [uploading, setUploading] = useState(false);
  useReportDirty('photo', selected !== null, onDirty);
  const imageUrl = selected?.preview ?? servicePointImageUrl(point.image_url);

  useEffect(() => {
    if (!selected) return;
    return () => URL.revokeObjectURL(selected.preview);
  }, [selected]);

  function select(file: File | undefined) {
    setError(null);
    const problem = !file ? '' : !PHOTO_TYPES.includes(file.type)
      ? 'Подойдёт только JPEG, PNG или WebP'
      : file.size > MAX_PHOTO_SIZE ? 'Файл больше 5 МБ' : '';
    setFileError(problem);
    setSelected(file && !problem ? { file, preview: URL.createObjectURL(file) } : null);
  }

  async function upload() {
    if (!selected) return;
    const body = new FormData();
    body.append('updated_at', point.updated_at);
    body.append('photo', selected.file);
    setUploading(true);
    setError(null);
    try {
      const saved = await apiRequest<AdminPointResponse>(`${pointPath(point.id)}/photo`, {
        method: 'POST',
        body,
        messages: {
          400: 'Не удалось прочитать изображение. Выберите другой файл',
          409: 'Карточка изменилась в другом окне. Фото не загружено.',
          413: 'Файл больше 5 МБ',
        },
      });
      onSaved(fromResponse(saved));
      setSelected(null);
      if (inputRef.current) inputRef.current.value = '';
      toast.success('Главное фото обновлено');
    } catch (reason) {
      setError(reason);
    } finally {
      setUploading(false);
    }
  }

  async function remove() {
    setUploading(true);
    setError(null);
    try {
      onSaved(fromResponse(await apiRequest<AdminPointResponse>(`${pointPath(point.id)}/photo`, {
        method: 'DELETE',
        body: { updated_at: point.updated_at },
        messages: { 409: CARD_CONFLICT },
      })));
      toast.success('Фото удалено');
    } catch (reason) {
      setError(reason);
    } finally {
      setUploading(false);
    }
  }

  return (
    <Card id="photo" className="scroll-mt-20">
      <SectionHeader title="Главное фото" description="Загружается сразу, отдельно от остальных полей." className="mb-5" />
      <div className="grid gap-5 sm:grid-cols-[minmax(0,18rem)_minmax(0,1fr)]">
        <div className="relative flex aspect-[4/3] items-center justify-center overflow-hidden rounded-2xl bg-canvas">
          {imageUrl
            ? <Image src={imageUrl} alt={selected ? 'Выбранное фото, ещё не загружено' : 'Главное фото сервиса'} fill unoptimized className="object-cover" />
            : <p className="px-4 text-center text-sm text-muted">Фото пока нет</p>}
        </div>
        <div className="grid content-start gap-4">
          <Field label="Новое фото" hint="JPEG, PNG или WebP до 5 МБ" error={fileError}>
            <Input ref={inputRef} type="file" accept={PHOTO_TYPES.join(',')} disabled={uploading}
              className="file:mr-3 file:rounded-lg file:border-0 file:bg-brand-soft file:px-3 file:py-1.5 file:font-semibold file:text-brand-dark"
              onChange={(event) => select(event.target.files?.[0])} />
          </Field>
          {error !== null && (
            <RequestError error={error} conflictAction={<ReloadButton />} />
          )}
          {!selected && point.image_url && (
            <ConfirmDialog
              trigger={<Button variant="secondary" className="w-fit" disabled={uploading}><Trash2 className="size-4" aria-hidden="true" />Удалить фото</Button>}
              title="Удалить фото?" description="Карточка останется без фотографии." confirmLabel="Удалить" destructive
              onConfirm={() => void remove()}
            />
          )}
          {selected && (
            <div className="flex flex-wrap gap-3">
              <Button loading={uploading} onClick={upload}>
                {!uploading && <ImageUp className="size-4" aria-hidden="true" />}
                Загрузить фото
              </Button>
              <Button variant="ghost" disabled={uploading} onClick={() => {
                select(undefined);
                if (inputRef.current) {
                  inputRef.current.value = '';
                  inputRef.current.focus();
                }
              }}>
                Отмена
              </Button>
            </div>
          )}
        </div>
      </div>
    </Card>
  );
}
