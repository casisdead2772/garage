"use client";

import { CircleCheck, CircleX, Clock3, ExternalLink, RefreshCw } from "lucide-react";
import { useState } from "react";
import { Alert } from "@/components/ui/alert";
import { Badge, type BadgeTone } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { SectionHeader } from "@/components/ui/card";
import { EmptyState, Skeleton } from "@/components/ui/states";
import { errorText } from "@/lib/api-client";
import { safeExternalUrl } from "@/lib/auto-service-points";
import { TAG_STATUS_LABELS, type ServicePointTag } from "@/lib/service-cabinet";
import { usePointTags } from "./api";
import { TagRequestForm } from "./tag-request-form";
import type { ReportDirty } from "./unsaved-changes";

const STATUS_VIEW: Record<ServicePointTag["status"], { tone: BadgeTone; icon: typeof Clock3; order: number }> = {
  rejected: { tone: "danger", icon: CircleX, order: 0 },
  pending: { tone: "warning", icon: Clock3, order: 1 },
  verified: { tone: "success", icon: CircleCheck, order: 2 },
};

function TagItem({ item, onResend }: { item: ServicePointTag; onResend?: () => void }) {
  const { tone, icon: Icon } = STATUS_VIEW[item.status];
  const evidenceUrl = safeExternalUrl(item.evidence.url ?? "");
  return (
    <li className="min-w-0 rounded-xl border border-line bg-white p-4">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <strong className="min-w-0 break-words text-sm text-ink">{item.tag.name_ru}</strong>
        <Badge tone={tone}><Icon aria-hidden="true" /> {TAG_STATUS_LABELS[item.status]}</Badge>
      </div>
      {item.status === "pending" && <p className="mt-2 text-sm leading-6 text-muted">Администратор проверяет подтверждение. Решение появится здесь.</p>}
      {item.status === "rejected" && (
        <div className="mt-3 rounded-xl bg-danger-soft px-4 py-3 text-sm leading-6 text-danger">
          <p className="font-semibold">Причина отказа</p>
          <p className="whitespace-pre-wrap break-words">{item.rejection_reason || "Администратор не указал причину."}</p>
          {onResend && <Button variant="secondary" size="sm" className="mt-2 min-h-11" onClick={onResend}>Исправить и отправить снова</Button>}
        </div>
      )}
      {(evidenceUrl || item.evidence.comment) && (
        <div className="mt-2 break-words text-sm leading-6 text-muted">
          {item.evidence.comment && <p className="whitespace-pre-wrap">{item.evidence.comment}</p>}
          {evidenceUrl && (
            <a className="inline-flex min-h-11 items-center gap-1.5 font-semibold text-brand underline-offset-4 hover:underline" href={evidenceUrl} target="_blank" rel="noreferrer">
              Открыть подтверждение <ExternalLink className="size-4" aria-hidden="true" />
            </a>
          )}
        </div>
      )}
    </li>
  );
}

export function SpecializationPanel({ pointId, canEdit, onDirtyChange }: {
  pointId: string;
  canEdit: boolean;
  onDirtyChange: ReportDirty;
}) {
  const tags = usePointTags(pointId);
  const [resend, setResend] = useState<ServicePointTag | null>(null);
  const items = tags.data ?? [];
  const sorted = [...items].sort((left, right) => STATUS_VIEW[left.status].order - STATUS_VIEW[right.status].order);

  return (
    <section className="grid gap-5" aria-label="Специализации и марки">
      <SectionHeader
        as="h3"
        title="Специализации и марки"
        description="Каждую заявку проверяет администратор."
        action={(
          <Button variant="secondary" size="sm" className="min-h-11" loading={tags.isFetching} onClick={() => void tags.refetch()}>
            {!tags.isFetching && <RefreshCw className="size-4" aria-hidden="true" />} Обновить статусы
          </Button>
        )}
      />
      {tags.isPending && (
        <div className="grid gap-3" role="status">
          <span className="sr-only">Загружаем специализации и марки…</span>
          <Skeleton className="h-20" /><Skeleton className="h-20" />
        </div>
      )}
      {tags.isError && (
        <Alert action={<Button variant="secondary" size="sm" className="min-h-11" loading={tags.isFetching} onClick={() => void tags.refetch()}>Повторить</Button>}>
          Не удалось загрузить статусы. {errorText(tags.error)}
        </Alert>
      )}
      {tags.data && items.length === 0 && (
        <EmptyState title="Пока ничего не добавлено" description={canEdit ? "Отправьте первую заявку с подтверждением." : undefined} />
      )}
      {sorted.length > 0 && (
        <ul className="grid gap-3 lg:grid-cols-2">
          {sorted.map((item) => <TagItem item={item} key={item.tag.id} onResend={canEdit ? () => setResend(item) : undefined} />)}
        </ul>
      )}
      {canEdit && (
        <TagRequestForm
          key={resend?.tag.id ?? "new"}
          pointId={pointId}
          items={items}
          initial={resend}
          onDirtyChange={onDirtyChange}
          onSent={() => setResend(null)}
        />
      )}
    </section>
  );
}
