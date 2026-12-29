"use client";

import { useMutation } from "@tanstack/react-query";
import { Check, FileText } from "lucide-react";
import { useRouter } from "next/navigation";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { errorText } from "@/lib/api-client";
import { toZonedInput, zonedDateKey } from "@/lib/booking-time";
import { openReport, type NewReport } from "./api";

export const reportUrl = (pointId: string, id: string) => `/cabinet/reports/${encodeURIComponent(id)}?point_id=${encodeURIComponent(pointId)}`;

/** "Готово" on the day of a confirmed visit and later. A finished visit opens its report. */
export function ReportButton({ pointId, visit, status, startsAt, timeZone, now, className }: {
  pointId: string;
  visit: Extract<NewReport, { booking_id: string } | { booking_request_id: string }>;
  status: string;
  startsAt: string | null;
  timeZone: string;
  now: number;
  className?: string;
}) {
  const router = useRouter();
  const mutation = useMutation({
    mutationFn: () => openReport(pointId, visit),
    onSuccess: (report) => router.push(reportUrl(pointId, report.id)),
    onError: (error) => toast.error(errorText(error)),
  });
  const isCompleted = status === "completed";
  const hasCome = startsAt !== null && zonedDateKey(startsAt, timeZone) <= toZonedInput(now, timeZone).slice(0, 10);
  if (!isCompleted && !(status === "confirmed" && hasCome)) return null;
  const Icon = isCompleted ? FileText : Check;
  return (
    <Button size="sm" className={className} variant={isCompleted ? "secondary" : "primary"} loading={mutation.isPending || mutation.isSuccess} onClick={() => mutation.mutate()}>
      <Icon className="size-4" aria-hidden="true" />{isCompleted ? "Отчёт о работе" : "Готово"}
    </Button>
  );
}
