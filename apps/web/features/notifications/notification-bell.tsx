"use client";

import { useQuery } from "@tanstack/react-query";
import { Bell } from "lucide-react";
import Link from "next/link";
import { Button } from "@/components/ui/button";
import { fetchUnread, notificationKeys } from "./api";

const REFRESH_MS = 60_000;

/** Bell with the unread count for the header. Render it only for a signed-in person. */
export function NotificationBell() {
  // Reading the count writes nothing, so it may be polled. A hidden tab does not poll.
  const unread = useQuery({ queryKey: notificationKeys.unread, queryFn: fetchUnread, refetchInterval: REFRESH_MS, refetchOnWindowFocus: true });
  const count = unread.data?.count ?? 0;
  return (
    <Button asChild variant="ghost" size="icon" className="relative">
      <Link href="/notifications" aria-label={count > 0 ? `Уведомления, непрочитанных: ${count}` : "Уведомления"}>
        <Bell className="size-6" aria-hidden="true" />
        {count > 0 && (
          <span className="absolute right-0.5 top-0.5 grid min-w-5 place-items-center rounded-full bg-brand px-1 text-xs font-bold leading-5 text-white" aria-hidden="true">
            {count > 99 ? "99+" : count}
          </span>
        )}
      </Link>
    </Button>
  );
}
