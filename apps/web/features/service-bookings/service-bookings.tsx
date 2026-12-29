"use client";

import { useQuery } from "@tanstack/react-query";
import { CalendarDays, Inbox, RefreshCw } from "lucide-react";
import { useState, type ReactNode } from "react";
import { Alert } from "@/components/ui/alert";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { EmptyState, Skeleton } from "@/components/ui/states";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { errorText } from "@/lib/api-client";
import { resolveTimeZone } from "@/lib/booking-time";
import { isOpenRequest, type Booking, type BookingRequest } from "@/lib/bookings";
import { fetchBookings, fetchRequests, serviceBookingKeys } from "./api";
import { BookingCard } from "./booking-card";
import { RequestCard } from "./request-card";

type Visit = { startsAt: string; endsAt: string } & ({ kind: "booking"; booking: Booking } | { kind: "request"; request: BookingRequest });

/** Requests and bookings of one service. Has no page chrome. */
export function ServiceBookings({ pointId, pointTimeZone }: {
  pointId: string;
  pointTimeZone: string;
}) {
  const [tab, setTab] = useState<string | null>(null);
  // Customer data is dropped from the cache when the page is left.
  const requests = useQuery({ queryKey: serviceBookingKeys.requests(pointId), queryFn: () => fetchRequests(pointId), gcTime: 0 });
  const bookings = useQuery({ queryKey: serviceBookingKeys.bookings(pointId), queryFn: () => fetchBookings(pointId), gcTime: 0 });

  // The zone of the card, as the clients see it.
  const timeZone = resolveTimeZone(pointTimeZone);

  const requestItems = requests.data?.items ?? [];
  const openRequests = requestItems.filter(isOpenRequest);
  const refusedRequests = requestItems.filter((item) => !isOpenRequest(item) && !["confirmed", "completed", "no_show"].includes(item.status));

  // A confirmed or finished request is a visit like any other, so the service looks for it among the visits.
  const visits: Visit[] = [
    ...(bookings.data?.items ?? []).map((booking): Visit => ({ kind: "booking", booking, startsAt: booking.starts_at, endsAt: booking.ends_at })),
    ...requestItems.flatMap((request): Visit[] => ["confirmed", "completed", "no_show"].includes(request.status) && request.agreed_starts_at && request.agreed_ends_at
      ? [{ kind: "request", request, startsAt: request.agreed_starts_at, endsAt: request.agreed_ends_at }]
      : []),
  ].sort((a, b) => Date.parse(a.startsAt) - Date.parse(b.startsAt));
  const now = Math.max(bookings.dataUpdatedAt, requests.dataUpdatedAt);
  const isUpcoming = (visit: Visit) => (visit.kind === "request" ? visit.request : visit.booking).status === "confirmed" && (Date.parse(visit.endsAt) > now
    // A car left for a day may be late, and it is here until the visit is closed.
    || (visit.kind === "booking" && visit.booking.kind === "day"));
  const upcoming = visits.filter(isUpcoming);
  const status = (visit: Visit) => (visit.kind === "request" ? visit.request : visit.booking).status;
  const isBlocked = (visit: Visit) => visit.kind === "booking" && visit.booking.customer_name === "";
  // The service has not said yet how these visits ended.
  const unfinished = visits.filter((visit) => !isUpcoming(visit) && status(visit) === "confirmed" && !isBlocked(visit)).reverse();
  const past = visits.filter((visit) => !isUpcoming(visit) && !unfinished.includes(visit) && !isBlocked(visit)).reverse();
  const visitCard = (visit: Visit) => visit.kind === "booking"
    ? <BookingCard booking={visit.booking} pointId={pointId} timeZone={timeZone} now={now} key={visit.booking.id} />
    : <RequestCard request={visit.request} pointId={pointId} timeZone={timeZone} now={now} key={visit.request.id} />;
  const visitsQuery = {
    data: bookings.data && requests.data,
    error: bookings.error ?? requests.error,
    isPending: bookings.isPending || requests.isPending,
    isFetching: bookings.isFetching || requests.isFetching,
    refetch: () => Promise.all([bookings.refetch(), requests.refetch()]),
  };

  return (
    <Tabs value={tab ?? (openRequests.length > 0 ? "requests" : "bookings")} onValueChange={setTab}>
      <TabsList className="flex w-full bg-white sm:inline-flex sm:w-auto" aria-label="Разделы">
        <TabsTrigger className="px-2 data-[state=active]:bg-brand-soft sm:px-4" value="requests">Заявки{openRequests.length > 0 && <Badge tone="brand">{openRequests.length}</Badge>}</TabsTrigger>
        <TabsTrigger className="px-2 data-[state=active]:bg-brand-soft sm:px-4" value="bookings">Записи{upcoming.length > 0 && <Badge>{upcoming.length}</Badge>}</TabsTrigger>
      </TabsList>

      <TabsContent className="mt-5" value="requests">
        <ListPanel query={requests} isEmpty={openRequests.length + refusedRequests.length === 0} empty={<EmptyState className="bg-white" icon={<Inbox className="size-6" />} title="Заявок пока нет" description="Здесь появятся запросы клиентов на удобное им время." />}>
          <CardGroup title="Ждут решения" count={openRequests.length}>
            {openRequests.map((item) => <RequestCard request={item} pointId={pointId} timeZone={timeZone} now={requests.dataUpdatedAt} key={item.id} />)}
          </CardGroup>
          <CardGroup title="Отклонённые и отменённые" count={refusedRequests.length}>
            {refusedRequests.map((item) => <RequestCard request={item} pointId={pointId} timeZone={timeZone} now={requests.dataUpdatedAt} key={item.id} />)}
          </CardGroup>
        </ListPanel>
      </TabsContent>

      <TabsContent className="mt-5" value="bookings">
        <ListPanel query={visitsQuery} isEmpty={visits.length === 0} empty={<EmptyState className="bg-white" icon={<CalendarDays className="size-6" />} title="Записей пока нет" description="Здесь появятся записи на свободное время и подтверждённые заявки." />}>
          <CardGroup title="Чем закончились?" count={unfinished.length}>
            {unfinished.map(visitCard)}
          </CardGroup>
          <CardGroup title="Предстоящие" count={upcoming.length}>
            {upcoming.map(visitCard)}
          </CardGroup>
          <CardGroup title="Прошедшие и отменённые" count={past.length}>
            {past.map(visitCard)}
          </CardGroup>
        </ListPanel>
      </TabsContent>
    </Tabs>
  );
}

function ListPanel({ query, isEmpty, empty, children }: {
  query: { data?: unknown; error: Error | null; isPending: boolean; isFetching: boolean; refetch: () => Promise<unknown> };
  isEmpty: boolean;
  empty: ReactNode;
  children: ReactNode;
}) {
  if (query.isPending) {
    return <div className="grid gap-4 lg:grid-cols-2" role="status" aria-label="Загружаем записи"><Skeleton className="h-72" /><Skeleton className="h-72" /></div>;
  }
  return (
    <div className="grid gap-6">
      {query.error && <Alert title="Не удалось загрузить записи">{errorText(query.error)}</Alert>}
      <Button className="-mb-3 justify-self-start" size="sm" variant="ghost" loading={query.isFetching} onClick={() => void query.refetch()}>
        {!query.isFetching && <RefreshCw className="size-4" aria-hidden="true" />}{query.data === undefined ? "Повторить" : "Обновить"}
      </Button>
      {query.data !== undefined && (isEmpty ? empty : children)}
    </div>
  );
}

function CardGroup({ title, count, children }: { title: string; count: number; children: ReactNode }) {
  if (count === 0) return null;
  return (
    <section>
      <h2 className="text-lg font-bold tracking-[-0.02em]">{title} <span className="font-normal text-muted">{count}</span></h2>
      <div className="mt-3 grid items-start gap-4 lg:grid-cols-2">{children}</div>
    </section>
  );
}
