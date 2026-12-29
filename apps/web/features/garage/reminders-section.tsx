import Link from "next/link";
import { BellPlus, CalendarClock, CalendarPlus, Check, ChevronDown, FileText, Pencil } from "lucide-react";
import { Badge, type BadgeTone } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, SectionHeader } from "@/components/ui/card";
import { EmptyState } from "@/components/ui/states";
import { cn } from "@/lib/cn";
import { formatDate, formatOdometer, type GarageDocument } from "@/lib/garage";
import { bookingHref } from "./booking-link";
import { useWorks } from "./dictionary";
import { documentName } from "./document-kinds";
import type { SectionProps } from "./editor";
import { describeDaysLeft, describeKmLeft, describeRepeat, daysUntil, planReminders, SOON_DAYS, type PlannedReminder, type ReminderStatus } from "./reminder-plan";

const statusView: Record<ReminderStatus, { label: string; tone: BadgeTone; box: string }> = {
  overdue: { label: "Просрочено", tone: "danger", box: "border-danger/30 bg-danger-soft" },
  soon: { label: "Скоро", tone: "warning", box: "border-warning/30 bg-warning-soft" },
  planned: { label: "В плане", tone: "neutral", box: "border-line" },
  done: { label: "Выполнено", tone: "success", box: "border-line" },
  paused: { label: "Отключено", tone: "neutral", box: "border-line bg-canvas" },
};

function summaryText(statuses: ReminderStatus[]): string {
  const count = (status: ReminderStatus) => statuses.filter((item) => item === status).length;
  const overdue = count("overdue");
  const soon = count("soon");
  if (overdue && soon) return `Просрочено: ${overdue}, скоро: ${soon}`;
  if (overdue) return `Просрочено: ${overdue}`;
  return soon ? `Скоро: ${soon}` : "Срочных работ нет";
}

export function RemindersSection({ vehicle, today, onEdit }: SectionProps & { today: string }) {
  const planned = planReminders(vehicle.reminders, today);
  const works = useWorks();
  const workName = (id: string | null) => works.find((work) => work.id === id)?.name_ru;
  const add = () => onEdit({ kind: "reminder", vehicle });
  const inspectionId = works.find((work) => work.slug === "technical-inspection")?.id;
  const followsInspection = vehicle.reminders.some((item) => item.is_active && item.work_tag_id === inspectionId);
  const documents = vehicle.documents.flatMap((document) => {
    if (document.expires_on === null || document.kind === "inspection" && followsInspection) return [];
    // A newer document of the same kind replaces this one.
    if (vehicle.documents.some((item) => item.kind === document.kind && item.title === document.title && (item.expires_on ?? "") > document.expires_on!)) return [];
    const days = daysUntil(document.expires_on, today);
    return days <= SOON_DAYS ? [{ document, days }] : [];
  });
  const urgent = planned.filter((item) => item.status === "overdue" || item.status === "soon");
  const later = planned.filter((item) => !urgent.includes(item));
  const statuses = [...planned.map((item) => item.status), ...documents.map(({ days }): ReminderStatus => days < 0 ? "overdue" : "soon")];
  const renderItem = (item: PlannedReminder) => (
    <ReminderItem
      item={item}
      key={item.reminder.id}
      // A title in the driver's own words may find nothing, so only works of the dictionary lead to the search.
      bookHref={item.reminder.work_tag_id === null ? null : bookingHref(vehicle, workName(item.reminder.work_tag_id) ?? item.reminder.title)}
      odometerKnown={vehicle.current_odometer_km !== null}
      onComplete={() => onEdit({ kind: "entry", vehicle, completed: item.reminder })}
      onEdit={() => onEdit({ kind: "reminder", vehicle, reminder: item.reminder })}
      onAddOdometer={() => {
        const entry = vehicle.entries.find((candidate) => candidate.id === item.reminder.last_entry_id);
        if (entry) onEdit({ kind: "entry", vehicle, entry });
      }}
    />
  );

  return (
    <Card>
      <SectionHeader
        as="h3"
        className="[&_h3]:text-xl"
        title="Что сделать дальше"
        description={statuses.length > 0 && summaryText(statuses)}
        action={planned.length > 0 && <Button size="sm" variant="secondary" onClick={add}><BellPlus className="size-4" aria-hidden="true" />Добавить напоминание</Button>}
      />
      {statuses.length === 0 ? (
        <EmptyState
          className="mt-5"
          icon={<CalendarClock className="size-6" />}
          title="Напоминаний пока нет"
          description="Укажите дату или пробег, и здесь будет видно, когда пора менять масло или ехать на ТО."
          action={(
            <div className="flex flex-col gap-2 sm:flex-row">
              <Button onClick={() => onEdit({ kind: "usual", vehicle })}>Выбрать обычные работы</Button>
              <Button variant="secondary" onClick={add}>Добавить своё</Button>
            </div>
          )}
        />
      ) : (
        <>
          {documents.length + urgent.length > 0 && (
            <ul className="mt-5 grid gap-3 lg:grid-cols-2">
              {documents.map(({ document, days }) => <DocumentItem document={document} days={days} key={document.id} onEdit={() => onEdit({ kind: "document", vehicle, document })} />)}
              {urgent.map(renderItem)}
            </ul>
          )}
          {later.length > 0 && (
            <details className="group mt-4" open={documents.length + urgent.length === 0 || undefined}>
              <summary className="inline-flex min-h-11 cursor-pointer list-none items-center gap-2 text-sm font-semibold text-brand [&::-webkit-details-marker]:hidden">
                Дальше в плане: {later.length}<ChevronDown className="size-4 transition-transform group-open:rotate-180" aria-hidden="true" />
              </summary>
              <ul className="mt-2 grid gap-3 lg:grid-cols-2">{later.map(renderItem)}</ul>
            </details>
          )}
        </>
      )}
    </Card>
  );
}

function DocumentItem({ document, days, onEdit }: { document: GarageDocument; days: number; onEdit: () => void }) {
  const view = statusView[days < 0 ? "overdue" : "soon"];
  return (
    <li className={cn("flex min-w-0 flex-col rounded-2xl border p-4", view.box)}>
      <div className="flex items-start justify-between gap-3">
        <h4 className="min-w-0 break-words font-bold leading-6">{documentName(document)}</h4>
        <Badge className="shrink-0" tone={view.tone}>{days < 0 ? "Закончился" : "Скоро закончится"}</Badge>
      </div>
      {document.expires_on && <p className="mt-2 text-sm leading-6">До {formatDate(document.expires_on)}, <strong>{describeDaysLeft(days)}</strong></p>}
      <div className="mt-auto pt-3"><Button size="sm" variant="secondary" onClick={onEdit}><FileText className="size-4" aria-hidden="true" />Обновить срок</Button></div>
    </li>
  );
}

function ReminderItem({ item: { reminder, status, daysLeft }, bookHref, odometerKnown, onComplete, onEdit, onAddOdometer }: {
  item: PlannedReminder;
  bookHref: string | null;
  odometerKnown: boolean;
  onComplete: () => void;
  onEdit: () => void;
  /** Opens the last work, which has no mileage. */
  onAddOdometer: () => void;
}) {
  const view = statusView[status];
  const active = status !== "paused" && status !== "done";
  const due = status === "overdue" || status === "soon";

  return (
    <li className={cn("flex min-w-0 flex-col rounded-2xl border p-4", view.box)}>
      <div className="flex items-start justify-between gap-3">
        <h4 className="min-w-0 break-words font-bold leading-6">{reminder.title}</h4>
        <Badge className="shrink-0" tone={view.tone}>{view.label}</Badge>
      </div>
      <div className="mt-2 grid gap-1 text-sm leading-6">
        {reminder.next_due_date && <p>До {formatDate(reminder.next_due_date)}{active && daysLeft !== null && <>, <strong>{describeDaysLeft(daysLeft)}</strong></>}</p>}
        {reminder.next_due_odometer_km !== null && <p>На {formatOdometer(reminder.next_due_odometer_km)}{active && reminder.remaining_km !== null && <>, <strong>{describeKmLeft(reminder.remaining_km)}</strong></>}</p>}
        {reminder.next_due_odometer_km !== null && !odometerKnown && <p className="text-xs text-muted">Укажите пробег автомобиля, чтобы видеть остаток.</p>}
        {status === "done" && reminder.last_performed_on && <p>Сделано {formatDate(reminder.last_performed_on)}</p>}
        {reminder.needs_odometer && (
          <p>
            В последней записи нет пробега, поэтому срок по километрам не сдвинулся.{" "}
            <button className="min-h-11 font-semibold text-brand underline underline-offset-4" type="button" onClick={onAddOdometer}>Указать пробег</button>
          </p>
        )}
        <p className="text-xs text-muted">{describeRepeat(reminder)}</p>
      </div>
      <div className="mt-auto flex flex-wrap gap-2 pt-3">
        {due && bookHref && <Button asChild size="sm" className="w-full sm:w-auto"><Link href={bookHref} aria-label={`Записаться: ${reminder.title}`}><CalendarPlus className="size-4" aria-hidden="true" />Записаться</Link></Button>}
        {active && <Button size="sm" variant="secondary" className="flex-1 px-2 sm:flex-none sm:px-4" onClick={onComplete} aria-label={`Выполнено: ${reminder.title}`}><Check className="size-4" aria-hidden="true" />Выполнено</Button>}
        <Button size="sm" variant="ghost" className="flex-1 px-2 sm:flex-none sm:px-4" onClick={onEdit} aria-label={`Изменить напоминание: ${reminder.title}`}><Pencil className="size-4" aria-hidden="true" />Изменить</Button>
      </div>
    </li>
  );
}
