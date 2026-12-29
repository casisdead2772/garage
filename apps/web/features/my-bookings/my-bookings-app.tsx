"use client";

import { useQuery } from "@tanstack/react-query";
import { CalendarDays, LogIn, RefreshCw } from "lucide-react";
import Link from "next/link";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { SectionHeader } from "@/components/ui/card";
import { EmptyState, Skeleton } from "@/components/ui/states";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { NewReports } from "@/features/reports/my-reports";
import { ApiError, errorText } from "@/lib/api-client";
import { fetchMyBookings, myBookingsKey } from "./api";
import { VisitCard } from "./visit-card";
import { groupVisits, type Visit } from "./visits";

export function MyBookingsApp() {
  // Personal data is dropped from the cache on leave, so another account never sees it.
  const query = useQuery({ queryKey: myBookingsKey, queryFn: fetchMyBookings, gcTime: 0 });
  const unauthorized = query.error instanceof ApiError && query.error.status === 401;
  const now = query.dataUpdatedAt;
  const groups = query.data && !unauthorized ? groupVisits(query.data.bookings, query.data.requests, now) : null;
  // A confirmed visit is what the driver is getting ready for; a request without an answer comes second.
  const nearest = groups?.upcoming.find((visit) => visit.item.status === "confirmed") ?? groups?.upcoming[0];
  const isEmpty = groups && groups.proposals.length + groups.upcoming.length + groups.past.length === 0;

  return (
    <>
      <SectionHeader
        as="h1"
        title="Мои записи"
        description="Визиты в автосервисы: подтверждённые и ожидающие ответа."
        action={groups && (
          <Button variant="secondary" loading={query.isFetching} onClick={() => void query.refetch()}>
            {!query.isFetching && <RefreshCw className="size-4" aria-hidden="true" />}Обновить
          </Button>
        )}
      />
      <div className="mt-6 grid gap-8">
        {query.isPending && (
          <div className="grid gap-4 md:grid-cols-2" role="status" aria-label="Загружаем ваши записи">
            <Skeleton className="h-56" /><Skeleton className="h-56" />
          </div>
        )}
        {unauthorized && (
          <EmptyState
            className="bg-white"
            icon={<LogIn className="size-6" />}
            title="Войдите, чтобы увидеть записи"
            description="Записи видны только вам и выбранному сервису."
            action={<Button asChild><Link href="/login?next=%2Fbookings">Войти по номеру телефона</Link></Button>}
          />
        )}
        {query.isError && !unauthorized && (
          <Alert title="Не удалось загрузить записи" action={<Button size="sm" variant="secondary" className="min-h-11" loading={query.isFetching} onClick={() => void query.refetch()}>Повторить</Button>}>
            {errorText(query.error)}
          </Alert>
        )}
        {groups && <NewReports />}
        {isEmpty && (
          <EmptyState
            className="bg-white"
            icon={<CalendarDays className="size-6" />}
            title="Записей пока нет"
            description="Выберите сервис и удобное время, и запись появится здесь."
            action={<Button asChild><Link href="/#catalog-results">Найти автосервис</Link></Button>}
          />
        )}
        {groups && !isEmpty && (
          <Tabs defaultValue="upcoming">
            <TabsList className="flex w-full bg-white sm:inline-flex sm:w-auto" aria-label="Записи">
              <TabsTrigger className="data-[state=active]:bg-brand-soft" value="upcoming">Предстоящие</TabsTrigger>
              <TabsTrigger className="data-[state=active]:bg-brand-soft" value="past">Прошедшие</TabsTrigger>
            </TabsList>
            <TabsContent className="mt-6 grid gap-8" value="upcoming">
              {groups.proposals.length + groups.upcoming.length === 0 && (
                <EmptyState
                  className="bg-white"
                  icon={<CalendarDays className="size-6" />}
                  title="Предстоящих визитов нет"
                  action={<Button asChild><Link href="/#catalog-results">Найти автосервис</Link></Button>}
                />
              )}
              <VisitSection title="Нужен ваш ответ" visits={groups.proposals} now={now} />
              {nearest && <section><h2 className="text-xl font-bold tracking-[-0.025em]">Ближайший визит</h2><div className="mt-4"><VisitCard large visit={nearest} now={now} key={visitKey(nearest)} /></div></section>}
              <VisitSection title="Дальше" visits={groups.upcoming.filter((visit) => visit !== nearest)} now={now} />
            </TabsContent>
            <TabsContent className="mt-6" value="past">
              {groups.past.length === 0
                ? <EmptyState className="bg-white" icon={<CalendarDays className="size-6" />} title="Прошедших визитов пока нет" />
                : <div className="grid gap-4 md:grid-cols-2">{groups.past.map((visit) => <VisitCard visit={visit} now={now} key={visitKey(visit)} />)}</div>}
            </TabsContent>
          </Tabs>
        )}
      </div>
    </>
  );
}

const visitKey = (visit: Visit) => `${visit.kind}:${visit.item.id}`;

function VisitSection({ title, visits, now }: { title: string; visits: Visit[]; now: number }) {
  if (visits.length === 0) return null;
  return (
    <section>
      <h2 className="text-xl font-bold tracking-[-0.025em]">{title} <span className="font-normal text-muted">{visits.length}</span></h2>
      <div className="mt-4 grid gap-4 md:grid-cols-2">
        {visits.map((visit) => <VisitCard visit={visit} now={now} key={visitKey(visit)} />)}
      </div>
    </section>
  );
}
