"use client";

import { useQuery } from "@tanstack/react-query";
import { LogIn, Store } from "lucide-react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { SectionHeader } from "@/components/ui/card";
import { Field } from "@/components/ui/field";
import { Select } from "@/components/ui/select";
import { EmptyState, Skeleton } from "@/components/ui/states";
import { ApiError, errorText } from "@/lib/api-client";
import { fetchPoints, serviceBookingKeys } from "./api";
import { NewVisitButton } from "./new-visit-dialog";
import { ServiceBookings } from "./service-bookings";

const pageUrl = (pointId: string) => `/cabinet/bookings${pointId ? `?point_id=${encodeURIComponent(pointId)}` : ""}`;

export function ServiceBookingsApp({ pointId }: { pointId: string }) {
  const router = useRouter();
  const query = useQuery({ queryKey: serviceBookingKeys.points, queryFn: fetchPoints, gcTime: 0 });
  const points = query.data?.items ?? [];
  // A link to a service of somebody else must not silently open another one.
  const point = pointId ? points.find((item) => item.id === pointId) : points[0];
  const unauthorized = query.error instanceof ApiError && query.error.status === 401;
  const name = (item: (typeof points)[number]) => item.name_ru || item.name;

  return (
    <div className="grid min-w-0 gap-5">
      <SectionHeader
        as="h1"
        title="Записи клиентов"
        description={point ? name(point) : undefined}
        action={point && (
          <div className="flex flex-wrap gap-2">
            <NewVisitButton pointId={point.id} pointTimeZone={point.time_zone} />
            <Button asChild variant="secondary"><Link href={`/cabinet/hours?point_id=${encodeURIComponent(point.id)}#booking-hours`}>Часы записи</Link></Button>
            <Button asChild variant="secondary"><Link href={`/services/${point.id}/booking`} target="_blank">Как видит клиент</Link></Button>
          </div>
        )}
      />
      {query.isPending && <div role="status" aria-label="Загружаем сервисы"><Skeleton className="h-72" /></div>}
      {unauthorized && (
        <EmptyState
          className="bg-white"
          icon={<LogIn className="size-6" />}
          title="Войдите, чтобы увидеть записи"
          description="Записи доступны владельцу, менеджерам и сотрудникам сервиса."
          action={<Button asChild><Link href={`/login?next=${encodeURIComponent(pageUrl(pointId))}`}>Войти по номеру телефона</Link></Button>}
        />
      )}
      {query.isError && !unauthorized && (
        <Alert title="Не удалось загрузить сервисы" action={<Button size="sm" variant="secondary" className="min-h-11" loading={query.isFetching} onClick={() => void query.refetch()}>Повторить</Button>}>
          {errorText(query.error)}
        </Alert>
      )}
      {query.data && (points.length > 1 || (points.length > 0 && !point)) && (
        <Field className="max-w-md" label="Сервис">
          <Select
            value={point?.id ?? ""}
            placeholder="Выберите сервис"
            options={points.map((item) => ({ value: item.id, label: item.address ? `${name(item)}, ${item.address}` : name(item) }))}
            onValueChange={(id) => router.replace(pageUrl(id))}
          />
        </Field>
      )}
      {query.data && !point && (
        <EmptyState
          className="bg-white"
          icon={<Store className="size-6" />}
          title={pointId ? "Нет доступа к этому сервису" : "У вас пока нет сервиса"}
          description={pointId ? "Попросите владельца добавить вас или выберите свой сервис." : "Подключите сервис, и записи клиентов появятся здесь."}
          action={<Button asChild><Link href="/cabinet">Перейти в кабинет</Link></Button>}
        />
      )}
      {point && (
        <ServiceBookings
          key={point.id}
          pointId={point.id}
          pointTimeZone={point.time_zone}
        />
      )}
    </div>
  );
}
