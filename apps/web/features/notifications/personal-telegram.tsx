"use client";

import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useState } from "react";
import { toast } from "sonner";
import { apiRequest } from "@/lib/api-client";
import { notificationKeys, type PersonalTelegram as TelegramState, type TelegramLink } from "./api";
import { TELEGRAM_ERRORS, TelegramCard } from "./telegram-card";

const CHECK_LINK_MS = 3000;

/** Reminders of the driver. Hidden while the site has no bot: there is nothing to do about it here. */
export function PersonalTelegram() {
  const client = useQueryClient();
  const [link, setLink] = useState<TelegramLink | null>(null);
  const { data } = useQuery({
    queryKey: notificationKeys.telegram,
    queryFn: () => apiRequest<TelegramState>("/api/notifications/telegram"),
    refetchInterval: link ? CHECK_LINK_MS : false,
  });
  const connected = data?.connected ?? false;
  useEffect(() => {
    if (!link) return;
    if (connected) toast.success("Telegram подключён");
    const timer = setTimeout(() => setLink(null), connected ? 0 : Math.max(0, Date.parse(link.expires_at) - Date.now()));
    return () => clearTimeout(timer);
  }, [connected, link]);

  if (!data?.configured) return null;
  return (
    <TelegramCard
      description="Напоминания о визитах, страховке и обслуживании машины, с кнопкой записи."
      offText=""
      disconnectText="Напоминания останутся на сайте, а SMS включаются ниже."
      configured
      connected={connected}
      waiting={link}
      onWaiting={setLink}
      connect={() => apiRequest<TelegramLink>("/api/notifications/telegram-link", { method: "POST", messages: TELEGRAM_ERRORS })}
      disconnect={async () => { client.setQueryData(notificationKeys.telegram, await apiRequest<TelegramState>("/api/notifications/telegram", { method: "DELETE" })); }}
    />
  );
}
