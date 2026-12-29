"use client";

import { useInfiniteQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { Bell, CheckCheck } from "lucide-react";
import Link from "next/link";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Card, SectionHeader } from "@/components/ui/card";
import { EmptyState, Skeleton } from "@/components/ui/states";
import { appConfig } from "@/config/app";
import { errorText } from "@/lib/api-client";
import { cn } from "@/lib/cn";
import { fetchNotifications, markRead, notificationKeys, type Notification } from "./api";
import { PersonalTelegram } from "./personal-telegram";
import { PersonalSettings } from "./personal-settings";

const time = new Intl.DateTimeFormat(appConfig.regional.locale, { day: "numeric", month: "long", hour: "2-digit", minute: "2-digit" });

function Item({ item, onOpen }: { item: Notification; onOpen: () => void }) {
  const unread = item.read_at === null;
  const content = (
    <>
      <span className={cn("mt-2 size-2.5 shrink-0 rounded-full", unread ? "bg-mark" : "border-2 border-edge")} aria-hidden="true" />
      <span className="min-w-0 flex-1">
        <span className={cn("block break-words text-ink", unread ? "font-bold" : "font-semibold")}>{item.title}{unread && <span className="sr-only"> (не прочитано)</span>}</span>
        {item.body && <span className="mt-1 block whitespace-pre-line break-words text-sm leading-6 text-muted">{item.body}</span>}
        <time className="mt-1.5 block text-xs text-muted" dateTime={item.created_at}>{time.format(new Date(item.created_at))}</time>
      </span>
    </>
  );
  const className = cn("flex w-full gap-3 px-4 py-4 text-left no-underline transition hover:bg-canvas focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-plate sm:px-6", unread && "bg-brand-soft/50");
  return item.link
    ? <Link className={className} href={item.link} onClick={onOpen}>{content}</Link>
    : <button className={className} type="button" onClick={onOpen}>{content}</button>;
}

function NotificationList() {
  const client = useQueryClient();
  const query = useInfiniteQuery({
    queryKey: notificationKeys.list,
    queryFn: ({ pageParam }) => fetchNotifications(pageParam),
    initialPageParam: "",
    getNextPageParam: (page) => page.next_cursor,
    // The page is opened to see what is new.
    staleTime: 0,
  });
  const read = useMutation({
    mutationFn: markRead,
    onSettled: () => client.invalidateQueries({ queryKey: notificationKeys.all }),
  });
  const items = query.data?.pages.flatMap((page) => page.items) ?? [];
  const newest = items[0];

  return (
    <Card className="overflow-hidden p-0 sm:p-0">
      {items.some((item) => item.read_at === null) && newest && (
        <div className="flex justify-end border-b border-line px-2 py-1.5">
          <Button variant="ghost" size="sm" className="min-h-11" loading={read.isPending} onClick={() => read.mutate({ before: newest.created_at })}>
            <CheckCheck className="size-4" aria-hidden="true" />Прочитать все
          </Button>
        </div>
      )}
      {query.isPending && <div className="grid gap-3 p-4 sm:p-6" role="status" aria-label="Загружаем уведомления"><Skeleton className="h-20" /><Skeleton className="h-20" /></div>}
      {query.isError && (
        <Alert className="m-4 sm:m-6" title="Не удалось загрузить уведомления" action={<Button size="sm" variant="secondary" className="min-h-11" loading={query.isFetching} onClick={() => void query.refetch()}>Повторить</Button>}>
          {errorText(query.error)}
        </Alert>
      )}
      {query.data && items.length === 0 && (
        <EmptyState
          className="border-0 bg-white"
          icon={<Bell className="size-6" />}
          title="Пока ничего нового"
          description="Здесь появятся ответы сервисов, напоминания о визитах и об обслуживании машины."
          action={<Button asChild><Link href="/">Найти сервис</Link></Button>}
        />
      )}
      <ul className="divide-y divide-line">
        {items.map((item) => <li key={item.id}><Item item={item} onOpen={() => { if (item.read_at === null) read.mutate({ ids: [item.id] }); }} /></li>)}
      </ul>
      {query.hasNextPage && <div className="border-t border-line p-4"><Button block variant="secondary" loading={query.isFetchingNextPage} onClick={() => void query.fetchNextPage()}>Показать ещё</Button></div>}
    </Card>
  );
}

export function NotificationsPage() {
  return (
    <div className="grid min-w-0 gap-6">
      <SectionHeader as="h1" title="Уведомления" />
      <NotificationList />
      <PersonalTelegram />
      <PersonalSettings />
    </div>
  );
}
