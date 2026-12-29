import { isOpenRequest, type Booking, type BookingRequest } from "@/lib/bookings";

export type Visit =
  | { kind: "booking"; item: Booking; startsAt: string; endsAt: string }
  | { kind: "request"; item: BookingRequest; startsAt: string; endsAt: string };

export type VisitGroups = {
  /** The service offered another time and waits for an answer. */
  proposals: Visit[];
  upcoming: Visit[];
  past: Visit[];
};

function requestVisit(item: BookingRequest): Visit {
  return {
    kind: "request",
    item,
    startsAt: item.agreed_starts_at ?? item.proposed_starts_at ?? item.desired_starts_at,
    endsAt: item.agreed_ends_at ?? item.proposed_ends_at ?? item.desired_ends_at,
  };
}

/** A visit the driver can still move or cancel. Same rule as in the API. */
export function canChange(visit: Visit, now: number): boolean {
  if (visit.kind === "request" && isOpenRequest(visit.item)) return true;
  return visit.item.status === "confirmed" && Date.parse(visit.startsAt) > now;
}

export function groupVisits(bookings: Booking[], requests: BookingRequest[], now: number): VisitGroups {
  const visits: Visit[] = [
    ...bookings.map((item): Visit => ({ kind: "booking", item, startsAt: item.starts_at, endsAt: item.ends_at })),
    ...requests.map(requestVisit),
  ].sort((a, b) => Date.parse(a.startsAt) - Date.parse(b.startsAt));

  const groups: VisitGroups = { proposals: [], upcoming: [], past: [] };
  for (const visit of visits) {
    if (visit.item.status === "proposed") groups.proposals.push(visit);
    // A car left for a day stays here until the service closes the visit, also when it is late.
    else if (visit.kind === "booking" && visit.item.kind === "day" && visit.item.status === "confirmed") groups.upcoming.push(visit);
    // An unanswered request stays here after its time: it still needs a decision.
    else if (visit.item.status === "pending") groups.upcoming.push(visit);
    else if (visit.item.status === "confirmed" && Date.parse(visit.endsAt) > now) groups.upcoming.push(visit);
    else groups.past.push(visit);
  }
  groups.past.reverse();
  return groups;
}

export function hint(visit: Visit, now: number): string | null {
  const isPast = Date.parse(visit.startsAt) <= now;
  if (visit.item.status === "pending") {
    return isPast
      ? "Время прошло, а сервис не ответил. Выберите другое время или отмените заявку."
      : "Ждём ответа сервиса. Он подтвердит время или предложит другое.";
  }
  if (visit.kind === "booking" && visit.item.kind === "day" && visit.item.status === "confirmed" && isPast) {
    return Date.parse(visit.endsAt) > now ? "Машина в сервисе. Если срок изменится, он появится здесь." : "Срок готовности прошёл. Уточните у сервиса, когда забрать машину.";
  }
  if (visit.item.status === "proposed" && isPast) return "Предложенное время уже прошло. Выберите другое.";
  return null;
}
