import { FilePlus, FileText, Pencil } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, SectionHeader } from "@/components/ui/card";
import { EmptyState } from "@/components/ui/states";
import { formatDate, type GarageDocument } from "@/lib/garage";
import { DOCUMENT_KINDS, documentName } from "./document-kinds";
import type { SectionProps } from "./editor";
import { FileLink } from "./files-field";
import { daysUntil, describeDaysLeft, SOON_DAYS } from "./reminder-plan";

export function DocumentsSection({ vehicle, today, onEdit }: SectionProps & { today: string }) {
  const add = () => onEdit({ kind: "document", vehicle });
  return (
    <Card>
      <SectionHeader
        as="h3"
        className="[&_h3]:text-xl"
        title="Документы"
        action={vehicle.documents.length > 0 && <Button size="sm" variant="secondary" onClick={add}><FilePlus className="size-4" aria-hidden="true" />Добавить документ</Button>}
      />
      {vehicle.documents.length === 0 ? (
        <EmptyState className="mt-5" icon={<FileText className="size-6" />} title="Документов пока нет" description="Сохраните страховку, техосмотр и регистрацию: видно, когда они заканчиваются, а фото всегда под рукой." action={<Button onClick={add}>Добавить документ</Button>} />
      ) : (
        <ul className="mt-2 divide-y divide-line">
          {vehicle.documents.map((document) => <DocumentItem document={document} today={today} key={document.id} onEdit={() => onEdit({ kind: "document", vehicle, document })} />)}
        </ul>
      )}
    </Card>
  );
}

function DocumentItem({ document, today, onEdit }: { document: GarageDocument; today: string; onEdit: () => void }) {
  const name = documentName(document);
  const days = document.expires_on === null ? null : daysUntil(document.expires_on, today);
  return (
    <li className="flex items-start gap-2 py-4">
      <div className="min-w-0 flex-1">
        <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
          <h4 className="min-w-0 break-words text-sm font-bold leading-6">{name}</h4>
          {days !== null && days < 0 && <Badge tone="danger">Закончился</Badge>}
          {days !== null && days >= 0 && days <= SOON_DAYS && <Badge tone="warning">Скоро закончится</Badge>}
        </div>
        <p className="text-xs leading-5 text-muted">
          {[document.title && DOCUMENT_KINDS[document.kind], document.expires_on === null ? "Без срока" : `${document.title ? "до" : "До"} ${formatDate(document.expires_on)}`, days !== null && days >= 0 && days <= SOON_DAYS && describeDaysLeft(days)].filter(Boolean).join(", ")}
        </p>
        {document.notes && <p className="mt-2 whitespace-pre-wrap break-words text-sm leading-6 text-muted">{document.notes}</p>}
        {document.files.length > 0 && <ul className="mt-1 flex flex-wrap gap-x-5">{document.files.map((file) => <li className="flex min-w-0 max-w-full" key={file.id}><FileLink file={file} /></li>)}</ul>}
      </div>
      <Button className="-mr-2 -mt-2" size="icon" variant="ghost" onClick={onEdit} aria-label={`Изменить: ${name}`}><Pencil className="size-4" aria-hidden="true" /></Button>
    </li>
  );
}
