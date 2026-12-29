"use client";

import { useInfiniteQuery } from "@tanstack/react-query";
import { CalendarX, RefreshCw } from "lucide-react";
import { useState, type ReactNode } from "react";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { EmptyState, Skeleton } from "@/components/ui/states";
import { errorText } from "@/lib/api-client";
import type { BookingSlot, BookingSlotsResponse } from "@/lib/bookings";
import { SLOT_DAYS, SLOT_PAGE_SIZE } from "./api";
import { SlotPicker } from "./slot-picker";
import { groupSlotsByDay } from "./slots";

/** One read per key, then only on the user's request, so that the list does not jump under the finger. */
export function useSlots({ queryKey, fetchPage, enabled = true }: {
  queryKey: readonly unknown[];
  fetchPage: (from: string | null) => Promise<BookingSlotsResponse>;
  enabled?: boolean;
}) {
  return useInfiniteQuery({
    queryKey,
    queryFn: ({ pageParam }) => fetchPage(pageParam),
    initialPageParam: null as string | null,
    getNextPageParam: (page) => page.items.length === SLOT_PAGE_SIZE ? page.items.at(-1)?.starts_at : undefined,
    enabled,
    staleTime: Infinity,
    gcTime: 0,
    retry: false,
  });
}

export function SlotPanel({ query, timeZone, slot, error, disabled, emptyDescription, emptyAction, onChange }: {
  query: ReturnType<typeof useSlots>;
  timeZone: string;
  slot: BookingSlot | null;
  error?: string;
  disabled: boolean;
  emptyDescription: string;
  emptyAction?: ReactNode;
  onChange: (slot: BookingSlot | null) => void;
}) {
  const [chosenDay, setChosenDay] = useState("");
  const loaded = query.data !== undefined;
  const days = groupSlotsByDay(query.data?.pages ?? [], timeZone, query.hasNextPage);
  const day = days.find((item) => item.key === chosenDay)
    ?? days.find((item) => item.slots.some((candidate) => candidate.starts_at === slot?.starts_at)) ?? days[0];
  const pickerDisabled = disabled || query.isFetching;

  return (
    <div aria-busy={query.isFetching}>
      {query.isLoading && (
        <div className="grid gap-4" role="status" aria-label="Загружаем свободное время">
          <div className="flex gap-2 overflow-hidden">{Array.from({ length: 6 }, (_, index) => <Skeleton className="h-20 w-20 shrink-0" key={index} />)}</div>
          <Skeleton className="h-28" />
        </div>
      )}
      {loaded && days.length === 0 && (
        <EmptyState
          icon={<CalendarX className="size-6" />}
          title={`Свободного времени на ближайшие ${SLOT_DAYS} дней нет`}
          description={emptyDescription}
          action={emptyAction}
        />
      )}
      {day && (
        <SlotPicker
          days={days}
          dayKey={day.key}
          startsAt={slot?.starts_at ?? ""}
          timeZone={timeZone}
          error={error}
          disabled={pickerDisabled}
          onDayChange={(key) => { setChosenDay(key); onChange(null); }}
          onSlotChange={(next) => { setChosenDay(day.key); onChange(next); }}
        />
      )}
      {query.isError && (
        <Alert className={loaded ? "mt-4" : undefined} title={loaded ? undefined : "Не удалось загрузить время"}>{errorText(query.error, "Не удалось обновить время")}</Alert>
      )}
      {(loaded || query.isError) && (
        <div className="mt-4 flex flex-wrap gap-2">
          {query.hasNextPage && (
            <Button variant="secondary" loading={query.isFetchingNextPage} disabled={pickerDisabled} onClick={() => void query.fetchNextPage()}>Показать более позднее время</Button>
          )}
          <Button variant="ghost" loading={query.isRefetching} disabled={pickerDisabled} onClick={() => { onChange(null); void query.refetch(); }}>
            {!query.isRefetching && <RefreshCw className="size-4" aria-hidden="true" />}Обновить время
          </Button>
        </div>
      )}
    </div>
  );
}
