"use client";

import { Skeleton } from "@/components/ui/states";
import { todayInRegion } from "@/lib/garage";
import { useVehicle } from "./api";
import { summarizeCosts } from "./costs";
import { CostsSection } from "./costs-section";
import { DocumentsSection } from "./documents-section";
import type { Editor } from "./editor";
import { HistoryForSale } from "./history-for-sale";
import { LoadError } from "./load-error";
import { RecordsSection } from "./records-section";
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
      <RemindersSection vehicle={vehicle} today={today} onEdit={onEdit} />
      <RecordsSection vehicle={vehicle} costs={costs} onEdit={onEdit} />
      <DocumentsSection vehicle={vehicle} today={today} onEdit={onEdit} />
      <CostsSection vehicle={vehicle} costs={costs} />
      <HistoryForSale vehicle={vehicle} onEdit={onEdit} />
    </div>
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
