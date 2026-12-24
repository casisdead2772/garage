"use client";

import { useState } from "react";
import { DatePicker } from "@/components/ui/date-picker";
import { Field, Input, Textarea } from "@/components/ui/field";
import { Select } from "@/components/ui/select";
import type { GarageDocument, GarageDocumentInput, GarageDocumentKind, GarageVehicleDetail } from "@/lib/garage";
import { useDelete, useRecordSave, useVehicle } from "./api";
import { DOCUMENT_KINDS } from "./document-kinds";
import { FilesField } from "./files-field";
import { FormDialog } from "./form-dialog";
import { useDraft } from "./use-draft";

const kindOptions = Object.entries(DOCUMENT_KINDS).map(([value, label]) => ({ value, label }));

export function DocumentForm({ vehicle, document, onSaved, onClose }: {
  vehicle: GarageVehicleDetail;
  document?: GarageDocument;
  onSaved: () => void;
  onClose: () => void;
}) {
  const [files, setFiles] = useState<File[]>([]);
  const { values, change, dirty } = useDraft(() => ({
    kind: document?.kind ?? "insurance" as string,
    title: document?.title ?? "",
    expiresOn: document?.expires_on ?? "",
    notes: document?.notes ?? "",
  }));
  const save = useRecordSave<GarageDocumentInput>({
    owner: "documents",
    files,
    path: document ? `/api/garage/documents/${document.id}` : `/api/garage/vehicles/${vehicle.id}/documents`,
    method: document ? "PATCH" : "POST",
    fallback: "Не удалось сохранить документ. Попробуйте ещё раз",
    onSaved,
  });
  const remove = useDelete({ kind: "documents", message: "Документ удалён", onDeleted: onClose });
  const savedFiles = useVehicle(vehicle.id).data?.documents.find((item) => item.id === document?.id)?.files ?? document?.files ?? [];
  const other = values.kind === "other";

  return (
    <FormDialog
      title={document ? "Изменить документ" : "Добавить документ"}
      dirty={dirty || files.length > 0}
      saving={save.isPending}
      error={save.error}
      submitLabel="Сохранить документ"
      onSubmit={() => save.mutate({ kind: values.kind as GarageDocumentKind, title: values.title.trim(), expires_on: values.expiresOn || null, notes: values.notes.trim() })}
      onDelete={document && (() => remove.mutate(document.id))}
      deleting={remove.isPending}
      onClose={onClose}
    >
      <div className="grid gap-4 sm:grid-cols-2">
        <Field label="Что это"><Select value={values.kind} options={kindOptions} onValueChange={(kind) => change({ kind })} /></Field>
        <Field label="Действует до"><DatePicker value={values.expiresOn} onValueChange={(expiresOn) => change({ expiresOn })} clearable /></Field>
      </div>
      <Field label={other ? "Название" : "Название, если нужно"}><Input value={values.title} onChange={(event) => change({ title: event.target.value })} maxLength={200} placeholder={other ? "Гарантия на коробку" : "OC и AC, PZU"} required={other} /></Field>
      <Field label="Заметка"><Textarea value={values.notes} onChange={(event) => change({ notes: event.target.value })} maxLength={5000} rows={3} placeholder="Номер полиса, телефон, условия" /></Field>
      <FilesField saved={savedFiles} added={files} onAdd={setFiles} />
    </FormDialog>
  );
}
