import type { Metadata } from "next";
import Link from "next/link";
import SiteFooter from "@/app/components/site-footer";
import SiteHeader from "@/app/components/site-header";
import { Button } from "@/components/ui/button";
import { Card, SectionHeader } from "@/components/ui/card";
import { Lines } from "@/features/reports/driver-report";
import { apiBaseUrl, currentUser } from "@/lib/auth";
import { formatDate, formatMoney, formatOdometer } from "@/lib/garage";
import type { WorkReport } from "@/lib/reports";
import { ClaimButton } from "./claim-button";

// The address is the permission: it must not reach search engines or other sites.
export const metadata: Metadata = { title: "Отчёт о работе", robots: { index: false, follow: false }, referrer: "no-referrer" };

type SharedReport = Pick<WorkReport, "service_point_name" | "document_number" | "vehicle_description" | "odometer_km" | "performed_on" | "recommendations" | "currency" | "total_minor" | "items"> & {
  service_point_id: string;
  is_claimed: boolean;
};

/** Null when the link is wrong or expired: the API does not say which. */
async function loadReport(token: string): Promise<SharedReport | null> {
  if (!/^[A-Za-z0-9_-]{43}$/.test(token)) return null;
  const response = await fetch(`${apiBaseUrl()}/api/v1/shared-work-report`, {
    headers: { "work-report-token": token }, cache: "no-store", signal: AbortSignal.timeout(5000),
  });
  if (response.status === 404) return null;
  if (!response.ok) throw new Error("Shared report request failed");
  return (await response.json()) as SharedReport;
}

export default async function SharedReportPage({ params }: PageProps<"/reports/[token]">) {
  const { token } = await params;
  const [report, user] = await Promise.all([loadReport(token), currentUser()]);
  return (
    <>
      <SiteHeader loggedIn={Boolean(user)} />
      <main id="main" className="min-h-[70vh] bg-canvas py-6 text-ink sm:py-10">
        <div className="mx-auto grid w-[calc(100%-2rem)] max-w-2xl gap-5">
          {report ? <Report report={report} token={token} /> : (
            <Card className="py-14 text-center">
              <h1 className="text-2xl font-bold">Ссылка не работает</h1>
              <p className="mx-auto mt-3 max-w-md leading-7 text-muted">Возможно, её срок закончился. Попросите у сервиса новую.</p>
              <Button asChild className="mt-6" variant="secondary"><Link href="/">На главную</Link></Button>
            </Card>
          )}
        </div>
      </main>
      <SiteFooter loggedIn={Boolean(user)} />
    </>
  );
}

function Report({ report, token }: { report: SharedReport; token: string }) {
  return (
    <>
      <SectionHeader as="h1" title={report.service_point_name} description={`Отчёт № ${report.document_number} от ${formatDate(report.performed_on)}`} />
      <Card>
        <p className="break-words text-sm leading-6 text-muted">{[report.vehicle_description, report.odometer_km !== null && formatOdometer(report.odometer_km)].filter(Boolean).join(", ") || "Автомобиль не указан"}</p>
        <Lines title="Работы" items={report.items.filter((item) => item.kind === "labor")} currency={report.currency} />
        <Lines title="Запчасти" items={report.items.filter((item) => item.kind === "part")} currency={report.currency} />
        <p className="mt-5 flex justify-between gap-4 border-t border-line pt-4 text-lg font-bold"><span>Итого</span><span>{formatMoney(report.total_minor, report.currency)}</span></p>
        {report.recommendations && <div className="mt-5 rounded-xl bg-canvas p-4"><h2 className="text-sm font-bold">Рекомендации</h2><p className="mt-1 whitespace-pre-wrap break-words text-sm leading-6">{report.recommendations}</p></div>}
      </Card>
      <Card>
        <SectionHeader title="Сохраните, чтобы не искать потом" description="Гараж бесплатно хранит историю машины и напомнит, когда пора на следующее обслуживание." />
        <div className="mt-5 flex flex-col gap-3">
          <ClaimButton token={token} />
          <Link className="inline-flex min-h-11 items-center text-sm font-semibold text-brand underline-offset-4 hover:underline" href={`/services/${report.service_point_id}`}>Страница сервиса</Link>
        </div>
      </Card>
    </>
  );
}
