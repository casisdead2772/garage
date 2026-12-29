"use client";

import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Dialog } from "@/components/ui/dialog";
import { Spinner } from "@/components/ui/states";
import { errorText } from "@/lib/api-client";
import { formatDate, formatDay, type DeletedGarageItem, type GarageDocumentKind } from "@/lib/garage";
import { useDeletedItems, useRestore, type DeletablePath } from "./api";
import { DOCUMENT_KINDS } from "./document-kinds";

const KINDS: Record<DeletedGarageItem["kind"], { path: DeletablePath; label: string }> = {
  vehicle: { path: "vehicles", label: "Автомобиль" },
  entry: { path: "entries", label: "Работа" },
  fuel_entry: { path: "fuel-entries", label: "Заправка" },
  reminder: { path: "reminders", label: "Напоминание" },
  document: { path: "documents", label: "Документ" },
  file: { path: "files", label: "Файл" },
};

function itemTitle({ kind, title }: DeletedGarageItem): string {
  if (kind === "fuel_entry") return formatDate(title);
  return kind === "document" ? DOCUMENT_KINDS[title as GarageDocumentKind] ?? title : title;
}

export function DeletedItems({ onClose }: { onClose: () => void }) {
  const { data, error, isPending } = useDeletedItems();
  const restore = useRestore();
  return (
    <Dialog open onOpenChange={(open) => { if (!open) onClose(); }} title="Недавно удалённое" description="Удалённое можно вернуть в течение 7 дней. Потом оно стирается вместе с файлами.">
      {isPending && <Spinner />}
      {error && <Alert>{errorText(error)}</Alert>}
      {data?.items.length === 0 && <p className="py-6 text-center text-sm text-muted">Здесь пусто</p>}
      <ul className="divide-y divide-line">
        {data?.items.map((item) => (
          <li className="flex items-center justify-between gap-3 py-3" key={item.id}>
            <div className="min-w-0">
              <p className="break-words text-sm font-semibold">{itemTitle(item)}</p>
              <p className="text-xs leading-5 text-muted">{KINDS[item.kind].label}, можно вернуть до {formatDay(item.restore_until)}</p>
            </div>
            <Button size="sm" variant="secondary" disabled={restore.isPending} onClick={() => restore.mutate({ kind: KINDS[item.kind].path, id: item.id })} aria-label={`Вернуть: ${itemTitle(item)}`}>Вернуть</Button>
          </li>
        ))}
      </ul>
    </Dialog>
  );
}
