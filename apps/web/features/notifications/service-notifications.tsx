"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import Link from "next/link";
import { useEffect, useState } from "react";
import { toast } from "sonner";
import { Alert } from "@/components/ui/alert";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, SectionHeader } from "@/components/ui/card";
import { Skeleton } from "@/components/ui/states";
import { pointPath, useCabinetRequest } from "@/features/cabinet/api";
import { CabinetPage } from "@/features/cabinet/cabinet-page";
import { errorText } from "@/lib/api-client";
import { MEMBERSHIP_ROLE_LABELS } from "@/lib/service-cabinet";
import { notificationKeys, type ServiceNotificationsView, type ServiceSettings, type TelegramLink } from "./api";
import { SwitchRow } from "./switch-row";
import { TELEGRAM_ERRORS, TelegramCard } from "./telegram-card";

const CHECK_LINK_MS = 3000;

type Member = ServiceNotificationsView["members"][number];

function MemberSettings({ pointId, member, smsAvailable }: { pointId: string; member: Member; smsAvailable: boolean }) {
  const request = useCabinetRequest();
  const client = useQueryClient();
  const save = useMutation({
    mutationFn: (body: ServiceSettings) =>
      request<ServiceNotificationsView>(`${pointPath(pointId)}/notifications/members/${member.user_id}`, { method: "PUT", body }),
    onSuccess: (view) => {
      client.setQueryData(notificationKeys.service(pointId), view);
      toast.success("Настройки сохранены");
    },
    onError: (reason) => toast.error(errorText(reason)),
  });
  const shown = save.isPending ? save.variables : member.settings;
  const row = (key: keyof ServiceSettings, label: string, hint?: string) => (
    <SwitchRow label={label} hint={hint} checked={shown[key]} disabled={save.isPending} onChange={(value) => save.mutate({ ...member.settings, [key]: value })} />
  );
  return (
    <li className="min-w-0 rounded-xl border border-line p-4">
      <fieldset className="min-w-0">
        <legend className="sr-only">{member.name}</legend>
        <div className="flex flex-wrap items-center gap-2 pb-2" aria-hidden="true">
          <span className="min-w-0 font-semibold wrap-anywhere">{member.name}{member.is_you && <span className="font-normal text-muted"> (вы)</span>}</span>
          <Badge>{MEMBERSHIP_ROLE_LABELS[member.role]}</Badge>
          {member.telegram_connected && <Badge tone="success">Telegram</Badge>}
        </div>
        <div className="grid gap-x-8 md:grid-cols-2">
          {row("new_bookings", "Новые записи и заявки")}
          {row("changes", "Переносы и отмены")}
          {row("morning_list", "Список визитов утром", "На сайте и в Telegram")}
          {smsAvailable && row("sms", "SMS", "Только если Telegram не подключён")}
        </div>
      </fieldset>
    </li>
  );
}

function PointNotifications({ pointId }: { pointId: string }) {
  const request = useCabinetRequest();
  const client = useQueryClient();
  const [link, setLink] = useState<TelegramLink | null>(null);
  const query = useQuery({
    queryKey: notificationKeys.service(pointId),
    queryFn: () => request<ServiceNotificationsView>(`${pointPath(pointId)}/notifications`),
    refetchInterval: link ? CHECK_LINK_MS : false,
  });
  const connected = query.data?.members.find((member) => member.is_you)?.telegram_connected ?? false;

  useEffect(() => {
    if (!link) return;
    if (connected) toast.success("Telegram подключён");
    const timer = setTimeout(() => setLink(null), connected ? 0 : Math.max(0, Date.parse(link.expires_at) - Date.now()));
    return () => clearTimeout(timer);
  }, [connected, link]);

  if (query.isPending) return <div className="grid gap-4" role="status" aria-label="Загружаем настройки"><Skeleton className="h-40" /><Skeleton className="h-64" /></div>;
  if (!query.data) {
    return <Alert title="Не удалось загрузить настройки" action={<Button size="sm" variant="secondary" className="min-h-11" loading={query.isFetching} onClick={() => void query.refetch()}>Повторить</Button>}>{errorText(query.error)}</Alert>;
  }
  const view = query.data;
  return (
    <>
      <TelegramCard
        description="Новые записи приходят сразу. Заявку можно принять или отклонить прямо в чате."
        offText="Администратор сайта ещё не подключил бота. Записи видны на сайте."
        disconnectText="Сообщения об этом сервисе перестанут приходить вам в Telegram."
        configured={view.telegram_configured}
        connected={connected}
        waiting={link}
        onWaiting={setLink}
        connect={() => request<TelegramLink>(`${pointPath(pointId)}/notifications/telegram-link`, { method: "POST", messages: TELEGRAM_ERRORS })}
        disconnect={async () => { client.setQueryData(notificationKeys.service(pointId), await request<ServiceNotificationsView>(`${pointPath(pointId)}/notifications/telegram`, { method: "DELETE" })); }}
      />
      <Card>
        <SectionHeader
          title={view.members.length > 1 ? "Кто что получает" : "Что вы получаете"}
          description={<>Уведомления видны на сайте. Тихие часы каждый настраивает себе сам, в <Link className="font-semibold text-brand" href="/notifications">своих уведомлениях</Link>.</>}
        />
        <ul className="mt-5 grid gap-3">
          {view.members.map((member) => <MemberSettings key={member.user_id} pointId={pointId} member={member} smsAvailable={view.sms_available} />)}
        </ul>
      </Card>
    </>
  );
}

export function ServiceNotifications({ pointId }: { pointId: string }) {
  return (
    <CabinetPage pointId={pointId} title="Уведомления" description="Как сервис узнаёт о записях.">
      {(point) => <PointNotifications pointId={point.id} />}
    </CabinetPage>
  );
}
