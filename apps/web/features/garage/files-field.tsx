"use client";

import { useRef } from "react";
import { FileText, ImageIcon, Paperclip, X } from "lucide-react";
import { Button } from "@/components/ui/button";
import type { GarageFile } from "@/lib/garage";
import { useDelete } from "./api";

export const MAX_FILES = 10;

/** Files that are already saved can be opened or deleted at once; new ones are sent together with the form. */
export function FilesField({ saved, added, onAdd }: { saved: GarageFile[]; added: File[]; onAdd: (files: File[]) => void }) {
  const input = useRef<HTMLInputElement>(null);
  const remove = useDelete({ kind: "files", message: "Файл удалён" });
  const left = MAX_FILES - saved.length - added.length;

  return (
    <div className="grid gap-2" role="group" aria-label="Фото и документы">
      <p className="text-sm font-semibold">Фото и документы</p>
      {saved.length + added.length > 0 && (
        <ul className="grid gap-1">
          {saved.map((file) => (
            <li className="flex min-h-11 items-center gap-2 rounded-xl bg-canvas pl-3 text-sm" key={file.id}>
              <FileLink file={file} />
              <Button className="ml-auto" size="icon" variant="ghost" disabled={remove.isPending} onClick={() => remove.mutate(file.id)} aria-label={`Удалить файл: ${file.name}`}><X className="size-4" aria-hidden="true" /></Button>
            </li>
          ))}
          {added.map((file, index) => (
            <li className="flex min-h-11 items-center gap-2 rounded-xl border border-dashed border-line pl-3 text-sm" key={`${file.name}-${index}`}>
              <span className="min-w-0 truncate">{file.name}</span>
              <Button className="ml-auto" size="icon" variant="ghost" onClick={() => onAdd(added.filter((item) => item !== file))} aria-label={`Не добавлять: ${file.name}`}><X className="size-4" aria-hidden="true" /></Button>
            </li>
          ))}
        </ul>
      )}
      {left > 0 && <Button className="w-full sm:w-fit" size="sm" variant="secondary" onClick={() => input.current?.click()}><Paperclip className="size-4" aria-hidden="true" />Приложить файл</Button>}
      <input
        ref={input}
        className="hidden"
        type="file"
        accept="image/jpeg,image/png,application/pdf"
        multiple
        aria-label="Выбрать файлы"
        onChange={(event) => {
          onAdd([...added, ...(event.target.files ?? [])].slice(0, MAX_FILES - saved.length));
          event.target.value = "";
        }}
      />
      <p className="text-xs leading-5 text-muted">JPEG, PNG или PDF до 10 МБ. Файлы видны только вам.</p>
    </div>
  );
}

export function FileLink({ file }: { file: GarageFile }) {
  const Icon = file.content_type === "application/pdf" ? FileText : ImageIcon;
  return (
    <a className="inline-flex min-h-11 min-w-0 items-center gap-2 text-sm font-semibold text-brand underline-offset-4 hover:underline" href={`/api/garage/files/${file.id}`} target="_blank" rel="noreferrer">
      <Icon className="size-4 shrink-0" aria-hidden="true" />
      <span className="min-w-0 truncate">{file.name}</span>
    </a>
  );
}
