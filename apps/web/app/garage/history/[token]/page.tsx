import type { Metadata } from "next";
import Link from "next/link";
import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { Plate } from "@/components/ui/plate";
import { apiBaseUrl } from "@/lib/auth";
import { formatCount, formatDate, formatDay, formatMoney, formatOdometer, todayInRegion, type SharedHistory } from "@/lib/garage";
import { PrintButton } from "./print-button";

// The address is the permission: it must not reach search engines or other sites.
export const metadata: Metadata = {
  title: "История обслуживания автомобиля",
  robots: { index: false, follow: false },
  referrer: "no-referrer",
};

/** Null when the link is wrong, expired or revoked: the API does not say which. */
async function loadHistory(token: string): Promise<SharedHistory | null> {
  if (!/^[A-Za-z0-9_-]{43}$/.test(token)) return null;
  const response = await fetch(`${apiBaseUrl()}/api/v1/garage/shared-history`, {
    headers: { "garage-share-token": token },
    cache: "no-store",
    signal: AbortSignal.timeout(5000),
  });
  if (response.status === 404) return null;
  if (!response.ok) throw new Error("Shared history request failed");
  return (await response.json()) as SharedHistory;
}

export default async function SharedHistoryPage({ params }: PageProps<"/garage/history/[token]">) {
  const history = await loadHistory((await params).token);
  return (
    <main id="main" className="min-h-screen bg-canvas py-6 text-ink sm:py-10">
      <div className="mx-auto w-[calc(100%-2rem)] max-w-3xl print:w-full print:max-w-none">
        {history ? <History history={history} /> : <Expired />}
      </div>
    </main>
  );
}

function Expired() {
  return (
    <Card className="py-14 text-center">
      <h1 className="text-2xl font-bold">Ссылка не работает</h1>
      <p className="mx-auto mt-3 max-w-md leading-7 text-muted">Срок закончился, или владелец отключил её. Попросите у него новую ссылку.</p>
      <Button asChild className="mt-6" variant="secondary"><Link href="/">На главную</Link></Button>
    </Card>
  );
}

function History({ history }: { history: SharedHistory }) {
  const { entries, show } = history;
  return (
    <Card className="print:border-0 print:p-0">
      <p className="text-sm text-muted">История обслуживания на {formatDate(todayInRegion())}</p>
      <h1 className="mt-1 break-words text-3xl font-extrabold tracking-[-0.035em] sm:text-4xl">{history.make} {history.model}</h1>
      {history.license_plate && <Plate className="mt-4">{history.license_plate}</Plate>}
      <dl className="mt-5 flex flex-wrap gap-x-10 gap-y-3">
        {history.model_year !== null && <Fact label="Год выпуска" value={String(history.model_year)} />}
        <Fact label="Пробег" value={history.odometer_km === null ? "Не указан" : formatOdometer(history.odometer_km)} />
        {history.vin && <Fact label="VIN" value={history.vin} />}
        <Fact label="Записей" value={formatCount(entries.length, "работа", "работы", "работ")} />
      </dl>
      <div className="mt-6"><PrintButton /></div>
      {entries.length === 0 ? <p className="mt-8 text-muted">Владелец ещё не записал ни одной работы.</p> : (
        <ol className="mt-8 divide-y divide-line border-y border-line">
          {entries.map((entry, index) => (
            <li className="grid gap-x-6 gap-y-1 py-4 sm:grid-cols-[10rem_minmax(0,1fr)_auto] print:grid-cols-[10rem_minmax(0,1fr)_auto]" key={index}>
              <p className="text-sm leading-6 text-muted">
                {formatDate(entry.performed_on)}
                <span className="block">{entry.odometer_km === null ? "пробег не указан" : formatOdometer(entry.odometer_km)}</span>
              </p>
              <div className="min-w-0">
                <p className="break-words font-bold leading-6">{entry.title}</p>
                {entry.service_confirmed && <p className="text-sm font-semibold leading-6 text-success">Подтверждено сервисом</p>}
                {entry.notes && <p className="mt-1 whitespace-pre-wrap break-words text-sm leading-6 text-muted">{entry.notes}</p>}
              </div>
              {show.show_prices && <p className="text-sm font-bold leading-6">{formatMoney(entry.cost_minor ?? null, history.currency)}</p>}
            </li>
          ))}
        </ol>
      )}
      <p className="mt-6 text-xs leading-5 text-muted">Записи с отметкой «Подтверждено сервисом» взяты из отчётов автосервисов. Остальные внёс владелец, Garage их не проверял. Срок действия ссылки: {formatDay(history.expires_at)}</p>
    </Card>
  );
}

function Fact({ label, value }: { label: string; value: string }) {
  return <div className="min-w-0"><dt className="text-sm text-muted">{label}</dt><dd className="break-all font-bold">{value}</dd></div>;
}
