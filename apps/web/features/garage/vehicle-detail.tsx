"use client";

import type { ReactNode } from "react";
import { ChevronDown } from "lucide-react";
import { Card } from "@/components/ui/card";
import { Skeleton } from "@/components/ui/states";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { formatMoney, todayInRegion } from "@/lib/garage";
import { useVehicle } from "./api";
import { summarizeCosts } from "./costs";
import { CostsSection } from "./costs-section";
import { DocumentsSection } from "./documents-section";
import type { Editor } from "./editor";
import { HistoryForSale } from "./history-for-sale";
import { LoadError } from "./load-error";
import { FuelLog, WorkHistory } from "./records-section";
import { RemindersSection } from "./reminders-section";
import { VehicleSummary } from "./vehicle-summary";

export function VehicleDetail({ id, onEdit }: { id: string; onEdit: (editor: Editor) => void }) {
  const { data: vehicle, error, isFetching, refetch } = useVehicle(id);
  const loadError = error && (
    <LoadError
      title={vehicle ? "Показаны прежние данные, обновить их не удалось" : "Не удалось открыть автомобиль"}
      error={error}
      retrying={isFetching}
      onRetry={() => void refetch()}
    />
  );
  if (!vehicle) return loadError ?? <VehicleDetailSkeleton />;

  const today = todayInRegion();
  const costs = summarizeCosts(vehicle);
  return (
    <div className="grid min-w-0 gap-4">
      {loadError}
      <VehicleSummary vehicle={vehicle} today={today} onEdit={onEdit} />
      <Tabs defaultValue="plan">
        <TabsList className="flex w-full bg-white sm:inline-flex sm:w-auto" aria-label="Разделы автомобиля">
          <TabsTrigger className="data-[state=active]:bg-brand-soft" value="plan">План</TabsTrigger>
          <TabsTrigger className="data-[state=active]:bg-brand-soft" value="history">История</TabsTrigger>
          <TabsTrigger className="data-[state=active]:bg-brand-soft" value="documents">Документы</TabsTrigger>
        </TabsList>
        <TabsContent className="mt-4" value="plan"><RemindersSection vehicle={vehicle} today={today} onEdit={onEdit} /></TabsContent>
        <TabsContent className="mt-4 grid gap-4" value="history">
          <Card><WorkHistory vehicle={vehicle} onEdit={onEdit} /></Card>
          <Folded title="Заправки" detail={String(vehicle.fuel_entries.length)}><FuelLog vehicle={vehicle} costs={costs} onEdit={onEdit} /></Folded>
          <Folded title="Расходы" detail={`в этом году ${formatMoney(vehicle.costs.this_year_minor, vehicle.currency)}`}><CostsSection vehicle={vehicle} costs={costs} /></Folded>
          <HistoryForSale vehicle={vehicle} onEdit={onEdit} />
        </TabsContent>
        <TabsContent className="mt-4" value="documents"><DocumentsSection vehicle={vehicle} today={today} onEdit={onEdit} /></TabsContent>
      </Tabs>
    </div>
  );
}

function Folded({ title, detail, children }: { title: string; detail: string; children: ReactNode }) {
  return (
    <details className="group min-w-0 rounded-2xl border border-line bg-white">
      <summary className="flex min-h-16 cursor-pointer list-none items-center gap-3 rounded-2xl px-5 py-3 focus-visible:outline-2 focus-visible:outline-brand sm:px-6 [&::-webkit-details-marker]:hidden">
        <h3 className="text-xl font-bold tracking-[-0.025em]">{title}</h3>
        <span className="min-w-0 flex-1 text-sm text-muted">{detail}</span>
        <ChevronDown className="size-5 shrink-0 text-muted transition-transform group-open:rotate-180" aria-hidden="true" />
      </summary>
      <div className="border-t border-line px-5 py-5 sm:px-6">{children}</div>
    </details>
  );
}

export function VehicleDetailSkeleton() {
  return (
    <div className="grid gap-4" role="status">
      <span className="sr-only">Загружаем автомобиль…</span>
      <Skeleton className="h-64 rounded-2xl" />
      <Skeleton className="h-44 rounded-2xl" />
      <Skeleton className="h-56 rounded-2xl" />
    </div>
  );
}
