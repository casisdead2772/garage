"use client";

import { useMutation } from "@tanstack/react-query";
import { FileText } from "lucide-react";
import { useRouter } from "next/navigation";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { errorText } from "@/lib/api-client";
import { openReport, type NewReport } from "./api";

export const reportUrl = (pointId: string, id: string) => `/cabinet/reports/${encodeURIComponent(id)}?point_id=${encodeURIComponent(pointId)}`;

/** Opens the report of a finished visit or starts a new one. */
export function ReportButton({ pointId, visit }: {
  pointId: string;
  visit: Extract<NewReport, { booking_id: string } | { booking_request_id: string }>;
}) {
  const router = useRouter();
  const mutation = useMutation({
    mutationFn: () => openReport(pointId, visit),
    onSuccess: (report) => router.push(reportUrl(pointId, report.id)),
    onError: (error) => toast.error(errorText(error)),
  });
  return (
    <Button size="sm" className="min-h-11" variant="secondary" loading={mutation.isPending || mutation.isSuccess} onClick={() => mutation.mutate()}>
      <FileText className="size-4" aria-hidden="true" />Отчёт о работе
    </Button>
  );
}
