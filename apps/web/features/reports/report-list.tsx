"use client";

import { useQuery } from "@tanstack/react-query";
import { ChevronRight, FileText } from "lucide-react";
import Link from "next/link";
import { Alert } from "@/components/ui/alert";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { EmptyState, Skeleton } from "@/components/ui/states";
import { CabinetPage } from "@/features/cabinet/cabinet-page";
import { errorText } from "@/lib/api-client";
import { formatMoney } from "@/lib/garage";
import { reportTitle } from "@/lib/reports";
import { fetchReports, reportKeys } from "./api";
import { reportUrl } from "./report-button";
import { WalkInReport } from "./walk-in-dialog";

export function ReportList({ pointId }: { pointId: string }) {
  return (
    <CabinetPage pointId={pointId} title="Отчёты о работе" description="Что сделали, сколько стоило и на каком пробеге. Клиент добавит отчёт в свой гараж.">
      {(point) => <Reports pointId={point.id} />}
    </CabinetPage>
  );
}

function Reports({ pointId }: { pointId: string }) {
  const query = useQuery({ queryKey: reportKeys.list(pointId), queryFn: () => fetchReports(pointId), gcTime: 0 });
  return (
    <>
      <div><WalkInReport pointId={pointId} /></div>
      {query.isPending && <div role="status" aria-label="Загружаем отчёты"><Skeleton className="h-64" /></div>}
      {query.isError && <Alert title="Не удалось загрузить отчёты" action={<Button size="sm" variant="secondary" loading={query.isFetching} onClick={() => void query.refetch()}>Повторить</Button>}>{errorText(query.error)}</Alert>}
      {query.data?.items.length === 0 && <EmptyState className="bg-white" icon={<FileText className="size-6" />} title="Отчётов пока нет" description="Нажмите «Готово» в записи клиента, когда работа сделана." />}
      {query.data && query.data.items.length > 0 && (
        <ul className="grid gap-2">
          {query.data.items.map((report) => (
            <li key={report.id}>
              <Link className="flex min-h-16 items-center gap-3 rounded-2xl border border-line bg-white px-4 py-3 text-ink no-underline transition hover:border-edge" href={reportUrl(pointId, report.id)}>
                <span className="min-w-0 flex-1">
                  <span className="block break-words font-bold">{report.customer_name}</span>
                  <span className="block break-words text-sm text-muted">{[reportTitle(report), report.vehicle_description].filter(Boolean).join(" · ")}</span>
                </span>
                <span className="grid justify-items-end gap-1">
                  <Badge tone={report.status === "completed" ? "success" : "neutral"}>{report.status === "completed" ? "Отправлен" : "Черновик"}</Badge>
                  <span className="whitespace-nowrap text-sm font-semibold">{formatMoney(report.total_minor, report.currency)}</span>
                </span>
                <ChevronRight className="size-5 shrink-0 text-muted" aria-hidden="true" />
              </Link>
            </li>
          ))}
        </ul>
      )}
    </>
  );
}
