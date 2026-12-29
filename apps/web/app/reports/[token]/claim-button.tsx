"use client";

import { useMutation } from "@tanstack/react-query";
import { CarFront } from "lucide-react";
import { useRouter } from "next/navigation";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { ApiError, apiRequest, errorText } from "@/lib/api-client";

/** Ties the report to the account of the person and opens it there. Without a session signs in first. */
export function ClaimButton({ token }: { token: string }) {
  const router = useRouter();
  const claim = useMutation({
    mutationFn: () => apiRequest<{ id: string }>("/api/my/work-reports/claim", {
      method: "POST", body: { token },
      messages: { 404: "Ссылка больше не работает", 409: "Этот отчёт уже сохранён в другом аккаунте" },
    }),
    onSuccess: ({ id }) => router.push(`/bookings/reports/${id}`),
    onError: (error) => {
      if (error instanceof ApiError && error.status === 401) router.push(`/login?next=${encodeURIComponent(`/reports/${token}`)}`);
    },
  });
  return (
    <div className="grid gap-3">
      <Button className="w-full sm:w-fit" size="lg" loading={claim.isPending || claim.isSuccess} onClick={() => claim.mutate()}><CarFront className="size-4" aria-hidden="true" />Сохранить в гараж</Button>
      {claim.isError && !(claim.error instanceof ApiError && claim.error.status === 401) && <Alert>{errorText(claim.error)}</Alert>}
    </div>
  );
}
