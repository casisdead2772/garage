"use client";

import { useMutation } from "@tanstack/react-query";
import { ExternalLink, Send } from "lucide-react";
import { toast } from "sonner";
import { Alert } from "@/components/ui/alert";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, SectionHeader } from "@/components/ui/card";
import { ConfirmDialog } from "@/components/ui/confirm-dialog";
import { errorText } from "@/lib/api-client";
import type { TelegramLink } from "./api";

export const TELEGRAM_ERRORS = { 503: "Telegram сейчас не отвечает. Попробуйте позже" };

/** Links one chat: of a member of a service or of a driver. */
export function TelegramCard({ description, offText, disconnectText, configured, connected, waiting, onWaiting, connect, disconnect }: {
  description: string;
  offText: string;
  disconnectText: string;
  configured: boolean;
  connected: boolean;
  /** The link has been created and the chat is not connected yet. */
  waiting: TelegramLink | null;
  onWaiting: (link: TelegramLink | null) => void;
  connect: () => Promise<TelegramLink>;
  disconnect: () => Promise<void>;
}) {
  const connecting = useMutation({ mutationFn: connect, onSuccess: onWaiting });
  const disconnecting = useMutation({
    mutationFn: disconnect,
    onSuccess: () => toast.success("Telegram отключён"),
    onError: (reason) => toast.error(errorText(reason)),
  });
  return (
    <Card>
      <SectionHeader icon={<Send className="size-5" />} title="Telegram" description={description} action={connected && <Badge tone="success">Подключён</Badge>} />
      <div className="mt-5">
        {!configured ? (
          <Alert tone="info" title="Telegram не настроен">{offText}</Alert>
        ) : connected ? (
          <ConfirmDialog
            trigger={<Button variant="secondary" loading={disconnecting.isPending}>Отключить</Button>}
            title="Отключить Telegram?"
            description={disconnectText}
            confirmLabel="Отключить"
            destructive
            onConfirm={() => disconnecting.mutate()}
          />
        ) : waiting ? (
          <div className="grid justify-items-start gap-3">
            <p className="text-sm leading-6">Откройте бота и нажмите «Запустить». Ссылка одноразовая и действует 15 минут. Не пересылайте её: она связывает чат с вашим аккаунтом.</p>
            <Button asChild><a href={waiting.url} target="_blank" rel="noopener noreferrer"><ExternalLink className="size-4" aria-hidden="true" />Открыть Telegram</a></Button>
            <p className="text-sm text-muted" role="status">Ждём подключения…</p>
          </div>
        ) : (
          <Button loading={connecting.isPending} onClick={() => connecting.mutate()}>Подключить Telegram</Button>
        )}
        {connecting.isError && <Alert className="mt-3">{errorText(connecting.error)}</Alert>}
      </div>
    </Card>
  );
}
