"use client";

import { useMutation } from "@tanstack/react-query";
import { Check, Copy, Share2 } from "lucide-react";
import { useState } from "react";
import { toast } from "sonner";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Card, SectionHeader } from "@/components/ui/card";
import { Input } from "@/components/ui/field";
import { errorText } from "@/lib/api-client";
import { formatDay } from "@/lib/garage";
import type { ServiceReport } from "@/lib/reports";
import { shareReport } from "./api";

/** A link that the service sends to the customer in any messenger. */
export function ShareReport({ pointId, report }: { pointId: string; report: ServiceReport }) {
  const [copied, setCopied] = useState(false);
  const share = useMutation({
    mutationFn: async () => {
      const { token, expires_at } = await shareReport(pointId, report.id);
      return { url: `${window.location.origin}/reports/${token}`, expires_at };
    },
  });
  const link = share.data;

  async function copy(url: string) {
    try {
      await navigator.clipboard.writeText(url);
      setCopied(true);
    } catch {
      toast.error("Не удалось скопировать. Выделите ссылку и скопируйте вручную");
    }
  }
  function send(url: string) {
    // The person may simply close the system dialog.
    navigator.share({ title: `Отчёт о работе, ${report.service_point_name}`, url }).catch(() => undefined);
  }

  return (
    <Card>
      <SectionHeader
        title="Отправьте ссылку клиенту"
        description="Подойдёт любой мессенджер. Клиент увидит работы и цены без регистрации и сможет сохранить их в гараж. Имени и телефона в ссылке нет."
        action={!link && <Button variant="secondary" loading={share.isPending} onClick={() => share.mutate()}><Share2 className="size-4" aria-hidden="true" />Создать ссылку</Button>}
      />
      {share.isError && <Alert className="mt-4">{errorText(share.error)}</Alert>}
      {link && (
        <div className="mt-4 grid gap-2">
          <div className="flex flex-col gap-2 sm:flex-row">
            <Input className="min-w-0 flex-1" readOnly value={link.url} aria-label="Ссылка на отчёт" onFocus={(event) => event.target.select()} />
            <Button onClick={() => void copy(link.url)}>{copied ? <Check className="size-4" aria-hidden="true" /> : <Copy className="size-4" aria-hidden="true" />}{copied ? "Скопировано" : "Скопировать"}</Button>
            {"share" in navigator && <Button variant="secondary" onClick={() => send(link.url)}><Share2 className="size-4" aria-hidden="true" />Поделиться</Button>}
          </div>
          <p className="text-sm text-muted">Отчёт откроет любой, у кого есть ссылка. Она работает до {formatDay(link.expires_at)}</p>
        </div>
      )}
    </Card>
  );
}
