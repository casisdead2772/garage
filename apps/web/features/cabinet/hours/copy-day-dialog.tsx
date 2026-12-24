"use client";

import { Copy } from "lucide-react";
import { useState } from "react";
import { OPENING_HOURS_DAY_LABELS, OPENING_HOURS_WEEKDAYS } from "@/app/components/opening-hours";
import { Button } from "@/components/ui/button";
import { Dialog, DialogClose } from "@/components/ui/dialog";
import type { OpeningHoursWeekday } from "@/lib/auto-service-points";

type CopyProps = { source: OpeningHoursWeekday; onCopy: (targets: ReadonlySet<OpeningHoursWeekday>) => void };

function TargetDays({ source, onCopy }: CopyProps) {
  const [targets, setTargets] = useState<ReadonlySet<OpeningHoursWeekday>>(new Set());
  const otherDays = OPENING_HOURS_WEEKDAYS.filter((weekday) => weekday !== source);

  function toggle(weekday: OpeningHoursWeekday, checked: boolean) {
    const next = new Set(targets);
    if (checked) next.add(weekday);
    else next.delete(weekday);
    setTargets(next);
  }

  return (
    <div className="grid gap-4">
      <div className="flex flex-wrap gap-2">
        <Button variant="soft" size="sm" className="min-h-11" onClick={() => setTargets(new Set(otherDays.filter((weekday) => weekday < 5)))}>Будни</Button>
        <Button variant="soft" size="sm" className="min-h-11" onClick={() => setTargets(new Set(otherDays))}>Все дни</Button>
      </div>
      <div className="grid gap-1 min-[420px]:grid-cols-2">
        {otherDays.map((weekday) => (
          <label className="flex min-h-11 cursor-pointer items-center gap-3 rounded-xl px-2 text-sm font-medium hover:bg-canvas" key={weekday}>
            <input type="checkbox" checked={targets.has(weekday)} onChange={(event) => toggle(weekday, event.target.checked)} />
            {OPENING_HOURS_DAY_LABELS[weekday]}
          </label>
        ))}
      </div>
      <DialogClose asChild>
        <Button disabled={targets.size === 0} onClick={() => onCopy(targets)}>Скопировать</Button>
      </DialogClose>
    </div>
  );
}

export function CopyDayDialog({ source, onCopy }: CopyProps) {
  const label = OPENING_HOURS_DAY_LABELS[source];
  return (
    <Dialog
      title={`Скопировать часы: ${label.toLowerCase()}`}
      description="Часы выбранных дней будут заменены. Изменения вступят в силу после сохранения."
      className="sm:max-w-md"
      trigger={(
        <Button variant="ghost" size="icon" aria-label={`Скопировать часы на другие дни: ${label}`} title="Скопировать на другие дни">
          <Copy className="size-4" aria-hidden="true" />
        </Button>
      )}
    >
      <TargetDays source={source} onCopy={onCopy} />
    </Dialog>
  );
}
