"use client";

import { ChevronRight, FileText } from "lucide-react";
import Link from "next/link";
import { Button } from "@/components/ui/button";
import { formatDate, formatMoney } from "@/lib/garage";
import { isInGarage } from "@/lib/reports";
import { useMyReports } from "./api";

export const myReportUrl = (id: string) => `/bookings/reports/${encodeURIComponent(id)}`;

/** Reports that are not in the garage yet, also those of visits without a booking. */
export function NewReports() {
  const reports = useMyReports().data?.items.filter((report) => !isInGarage(report) && !report.garage?.is_deleted) ?? [];
  if (reports.length === 0) return null;
  return (
    <section>
      <h2 className="text-xl font-bold tracking-[-0.025em]">Отчёты сервисов <span className="font-normal text-muted">{reports.length}</span></h2>
      <ul className="mt-4 grid gap-2">
        {reports.map((report) => (
          <li key={report.id}>
            <Link className="flex min-h-16 items-center gap-3 rounded-2xl border border-line bg-white px-4 py-3 text-ink no-underline transition hover:border-edge" href={myReportUrl(report.id)}>
              <FileText className="size-5 shrink-0 text-brand" aria-hidden="true" />
              <span className="min-w-0 flex-1">
                <span className="block break-words font-bold">{report.service_point_name}</span>
                <span className="block break-words text-sm text-muted">{[formatDate(report.performed_on), formatMoney(report.total_minor, report.currency), report.garage ? "отличается от записи в гараже" : "ещё не в гараже"].join(" · ")}</span>
              </span>
              <ChevronRight className="size-5 shrink-0 text-muted" aria-hidden="true" />
            </Link>
          </li>
        ))}
      </ul>
    </section>
  );
}

/** Shown on a finished visit when the service has sent its report. */
export function VisitReportLink({ visitId }: { visitId: string }) {
  const report = useMyReports().data?.items.find((item) => item.booking_id === visitId || item.booking_request_id === visitId);
  if (!report) return null;
  return <Button asChild size="sm" className="min-h-11" variant={isInGarage(report) ? "secondary" : "primary"}><Link href={myReportUrl(report.id)}><FileText className="size-4" aria-hidden="true" />Отчёт о работе</Link></Button>;
}
