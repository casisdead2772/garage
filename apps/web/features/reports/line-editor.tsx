import { Repeat, Trash2 } from "lucide-react";
import { useState } from "react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Combobox } from "@/components/ui/combobox";
import { Field, Input } from "@/components/ui/field";
import { useWorks, workOptions } from "@/features/garage/dictionary";
import { cn } from "@/lib/cn";
import { formatMoney } from "@/lib/garage";
import { draftLineTotal, type Line } from "./draft";

export function LineEditor({ line, currency, disabled, onChange, onRemove }: {
  line: Line;
  currency: string;
  disabled: boolean;
  onChange: (patch: Partial<Line>) => void;
  onRemove: () => void;
}) {
  const works = useWorks();
  const [showsInterval, setShowsInterval] = useState(line.repeatKm !== "" || line.repeatMonths !== "");
  const isLabor = line.kind === "labor";
  const work = works.find((item) => item.id === line.workId);
  // A single unit is the usual case for a work, so its quantity is shown only when it differs.
  const [hadQuantity] = useState(line.quantity !== "1");
  const showsQuantity = !isLabor || hadQuantity || line.quantity !== "1";
  // Any edit means that a person has looked at the line.
  const change = (patch: Partial<Line>) => onChange({ ...patch, uncertain: false });
  const name = line.title || (isLabor ? "работа" : "запчасть");

  return (
    <li className={cn("grid gap-3 rounded-2xl border border-line p-3 sm:p-4", line.uncertain && "border-warning/50 bg-warning-soft")}>
      {line.uncertain && <div className="flex flex-wrap items-center gap-2"><Badge tone="warning">Проверьте</Badge><Button size="sm" variant="ghost" onClick={() => change({})}>Всё верно</Button></div>}
      <div className={cn("grid grid-cols-2 items-start gap-3", showsQuantity ? "sm:grid-cols-[minmax(0,1fr)_6rem_5rem_8rem_auto]" : "sm:grid-cols-[minmax(0,1fr)_8rem_auto]")}>
        <Field className="col-span-2 sm:col-span-1" label={isLabor ? "Работа" : "Запчасть"}>
          {isLabor ? (
            <Combobox
              options={workOptions(works)}
              // A title of the service's own keeps its kind of work until it is retyped.
              value={work?.name_ru === line.title ? line.workId : ""}
              text={line.title}
              allowCustom
              required
              maxLength={200}
              disabled={disabled}
              placeholder="Замена масла"
              onChange={({ value, text }) => { if (value !== line.workId || text !== line.title) change({ workId: value, title: text }); }}
            />
          ) : <Input value={line.title} onChange={(event) => change({ title: event.target.value })} required maxLength={200} disabled={disabled} placeholder="Масляный фильтр" />}
        </Field>
        {showsQuantity && (
          <>
            <Field label="Кол-во"><Input type="number" inputMode="decimal" value={line.quantity} onChange={(event) => change({ quantity: event.target.value })} min={0.001} max={10000} step="0.001" required disabled={disabled} /></Field>
            <Field label="Ед."><Input value={line.unit} onChange={(event) => change({ unit: event.target.value })} maxLength={20} disabled={disabled} /></Field>
          </>
        )}
        <Field label={`Цена, ${currency}`}><Input type="number" inputMode="decimal" value={line.price} onChange={(event) => change({ price: event.target.value })} min={0} max={10000000} step="0.01" required disabled={disabled} placeholder="150" /></Field>
        <Button className="mt-7 justify-self-end" size="icon" variant="ghost" disabled={disabled} onClick={onRemove} aria-label={`Удалить: ${name}`}><Trash2 className="size-4" aria-hidden="true" /></Button>
      </div>
      {showsQuantity && line.quantity !== "1" && <p className="text-sm text-muted">Сумма: {formatMoney(draftLineTotal(line), currency)}</p>}
      {isLabor && line.title && !line.workId && <p className="text-xs leading-5 text-muted">Такой работы нет в списке, поэтому напоминание клиента само не сдвинется.</p>}
      {isLabor && (showsInterval ? (
        <div className="grid grid-cols-2 gap-3 sm:max-w-md">
          <Field label="Повторить через, км"><Input type="number" inputMode="numeric" value={line.repeatKm} onChange={(event) => change({ repeatKm: event.target.value })} min={1} max={2000000} disabled={disabled} placeholder={work?.default_interval_km?.toString()} /></Field>
          <Field label="Или через, месяцев"><Input type="number" inputMode="numeric" value={line.repeatMonths} onChange={(event) => change({ repeatMonths: event.target.value })} min={1} max={240} disabled={disabled} placeholder={work?.default_interval_months?.toString()} /></Field>
        </div>
      ) : <Button className="justify-self-start" size="sm" variant="ghost" disabled={disabled} onClick={() => setShowsInterval(true)}><Repeat className="size-4" aria-hidden="true" />Когда повторить</Button>)}
    </li>
  );
}
