"use client";

import { useQuery } from "@tanstack/react-query";
import Link from "next/link";
import { Alert } from "@/components/ui/alert";
import { Badge, type BadgeTone } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, SectionHeader } from "@/components/ui/card";
import { EmptyState, Skeleton } from "@/components/ui/states";
import { appConfig } from "@/config/app";
import { useCabinetRequest } from "@/features/cabinet/api";
import { errorText } from "@/lib/api-client";
import type { AppealStatus, OwnAppeal } from "@/lib/service-cabinet";

export const ownAppealsKey = ["cabinet", "own-appeals"] as const;

const STATUS: Record<AppealStatus, { label: string; tone: BadgeTone }> = {
  sent: { label: "Отправлено", tone: "warning" },
  under_review: { label: "На рассмотрении", tone: "warning" },
  approved: { label: "Одобрено", tone: "success" },
  declined: { label: "Отклонено", tone: "danger" },
};

const dates = new Intl.DateTimeFormat(appConfig.regional.locale, { day: "numeric", month: "long", hour: "2-digit", minute: "2-digit", timeZone: appConfig.regional.timeZone });
export const formatMoment = (value: string) => dates.format(new Date(value));

function statusText(appeal: OwnAppeal): string {
  if (appeal.status === "approved") return "Сервис теперь ваш. Откройте его в кабинете.";
  if (appeal.status === "declined") return `Причина: ${appeal.decision_comment}`;
  if (appeal.owner_deadline) return `Мы спросили нынешнего владельца. На ответ у него есть время до ${formatMoment(appeal.owner_deadline)}, затем решит администратор.`;
  return "Администратор проверит документы и примет решение.";
}

/** Appeals sent by the signed-in person. */
export function AppealList({ hideWhenEmpty = false }: { hideWhenEmpty?: boolean }) {
  const request = useCabinetRequest();
  const appeals = useQuery({ queryKey: ownAppealsKey, queryFn: async () => (await request<{ items: OwnAppeal[] }>("/api/service/appeals")).items });
  if (hideWhenEmpty && !appeals.data?.length) return null;
  return (
    <section className="grid gap-4">
      <SectionHeader as={hideWhenEmpty ? "h2" : "h1"} title="Мои обращения" />
      {appeals.isPending && <Skeleton className="h-28" />}
      {appeals.isError && <Alert>{errorText(appeals.error)}</Alert>}
      {appeals.data?.length === 0 && <EmptyState className="bg-white" title="Обращений нет" action={<Button asChild><Link href="/cabinet/connect">Подключить сервис</Link></Button>} />}
      {appeals.data?.map((appeal) => (
        <Card key={appeal.id}>
          <div className="flex flex-wrap items-center justify-between gap-2">
            <h3 className="min-w-0 break-words font-bold">{appeal.point_name}</h3>
            <Badge tone={STATUS[appeal.status].tone}>{STATUS[appeal.status].label}</Badge>
          </div>
          <p className="mt-2 whitespace-pre-wrap break-words text-sm leading-6 text-muted">{statusText(appeal)}</p>
          <p className="mt-1 text-xs text-muted">Отправлено {formatMoment(appeal.created_at)}</p>
          {appeal.status === "approved" && <Button asChild className="mt-4"><Link href={`/cabinet?point_id=${appeal.point_id}`}>Открыть кабинет</Link></Button>}
          {appeal.status === "declined" && <Button asChild className="mt-4" variant="secondary"><Link href={`/cabinet/appeals/new?point=${appeal.point_id}`}>Отправить новое обращение</Link></Button>}
        </Card>
      ))}
    </section>
  );
}
