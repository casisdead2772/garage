"use client";

import { useMutation } from "@tanstack/react-query";
import { useState } from "react";
import { DatePicker } from "@/components/ui/date-picker";
import { Field, Input } from "@/components/ui/field";
import { Spinner } from "@/components/ui/states";
import { apiRequest } from "@/lib/api-client";
import { addMonths, todayInRegion, type GarageDocumentInput, type GarageVehicle, type MaintenanceReminderInput } from "@/lib/garage";
import { useRefreshGarage } from "./api";
import { useWorks, type DictionaryWork } from "./dictionary";
import { FormDialog } from "./form-dialog";
import { optionalNumber } from "./use-draft";

const INSURANCE = "insurance";
const INSPECTION = "technical-inspection";
const TYRES = "tyre-fitting";
/** Works counted from the last time, in the order of the form. The intervals come from the dictionary. */
const REPEATED_WORKS = ["oil-change", "brake-fluid-replacement", "air-filter-replacement", "cabin-filter-replacement"];
/** Usual days to change tyres, MM-DD. */
const TYRE_DAYS = ["04-15", "10-15"];

type Row = { on: boolean; date: string; odometer: string; km: string; months: string };

const nextTyreDay = (today: string) => [...TYRE_DAYS, ...TYRE_DAYS]
  .map((day, index) => `${Number(today.slice(0, 4)) + (index < TYRE_DAYS.length ? 0 : 1)}-${day}`)
  .find((day) => day > today) ?? today;

/** What to remind about for a new car, with real dates. Nothing is saved until the driver agrees. */
export function UsualReminders({ vehicle, onSaved, onClose }: { vehicle: GarageVehicle; onSaved: () => void; onClose: () => void }) {
  const works = useWorks();
  const refresh = useRefreshGarage();
  const [today] = useState(() => todayInRegion());
  const [changes, setChanges] = useState<Record<string, Partial<Row>>>({});
  const [problem, setProblem] = useState("");
  const [savedInsurance, setSavedInsurance] = useState(false);
  const save = useMutation({
    mutationFn: async ({ items, insurance }: { items: MaintenanceReminderInput[]; insurance: GarageDocumentInput | null }) => {
      const base = `/api/garage/vehicles/${vehicle.id}`;
      const fallback = "Не удалось сохранить напоминания. Попробуйте ещё раз";
      // A retry after a failed second request must not add the insurance twice.
      if (insurance && !savedInsurance) {
        await apiRequest(`${base}/documents`, { method: "POST", body: insurance, fallback });
        setSavedInsurance(true);
      }
      if (items.length > 0) await apiRequest(`${base}/reminders/batch`, { method: "POST", body: { items }, fallback });
    },
    onSuccess: () => { onSaved(); refresh(); },
  });

  const find = (slug: string) => works.find((item) => item.slug === slug);
  function row(slug: string): Row {
    const work = find(slug);
    return {
      on: slug === "oil-change", date: "", odometer: "",
      km: work?.default_interval_km?.toString() ?? "", months: work?.default_interval_months?.toString() ?? "",
      ...changes[slug],
    };
  }
  function change(slug: string, patch: Partial<Row>) {
    setProblem("");
    setChanges((current) => ({ ...current, [slug]: { ...current[slug], ...patch } }));
  }

  const inspection = find(INSPECTION);
  const tyres = find(TYRES);
  const repeated = REPEATED_WORKS.flatMap((slug) => find(slug) ?? []);
  const slugs = [INSURANCE, ...[inspection, ...repeated, tyres].flatMap((work) => work ? [work.slug] : [])];
  const chosen = works.length === 0 ? [] : slugs.filter((slug) => row(slug).on);

  function repeatedReminder(work: DictionaryWork): MaintenanceReminderInput {
    const { date, odometer, km, months } = row(work.slug);
    const everyKm = optionalNumber(km);
    const everyMonths = optionalNumber(months);
    // Without the last time the work is counted from today and from the current mileage.
    const from = optionalNumber(odometer) ?? (date === "" ? vehicle.current_odometer_km : null);
    return {
      title: work.name_ru, work_tag_id: work.id, is_active: true,
      repeat_every_km: everyKm, repeat_every_months: everyMonths,
      next_due_odometer_km: everyKm !== null && from !== null ? from + everyKm : null,
      next_due_date: everyMonths === null ? null : addMonths(date || today, everyMonths),
    };
  }

  function submit() {
    if (chosen.length === 0) return onClose();
    const insuranceUntil = row(INSURANCE).date;
    if (chosen.includes(INSURANCE) && !insuranceUntil) return setProblem("Укажите, до какого числа действует страховка");
    const items: MaintenanceReminderInput[] = [];
    if (inspection && chosen.includes(INSPECTION)) {
      const { date } = row(INSPECTION);
      if (!date) return setProblem("Укажите, до какого числа действует техосмотр");
      items.push({ title: inspection.name_ru, work_tag_id: inspection.id, is_active: true, repeat_every_km: null, repeat_every_months: inspection.default_interval_months ?? 12, next_due_date: date, next_due_odometer_km: null });
    }
    for (const work of repeated.filter((item) => chosen.includes(item.slug))) {
      const item = repeatedReminder(work);
      if (item.next_due_date === null && item.next_due_odometer_km === null) return setProblem(`Укажите интервал в месяцах или пробег: ${work.name_ru}`);
      items.push(item);
    }
    if (tyres && chosen.includes(TYRES)) {
      items.push({ title: "Сезонная смена шин", work_tag_id: tyres.id, is_active: true, repeat_every_km: null, repeat_every_months: 6, next_due_date: nextTyreDay(today), next_due_odometer_km: null });
    }
    save.mutate({ items, insurance: chosen.includes(INSURANCE) ? { kind: "insurance", title: "", expires_on: insuranceUntil, notes: "" } : null });
  }

  return (
    <FormDialog
      title="О чём напоминать?"
      description={`${vehicle.make} ${vehicle.model}. Включите нужное, остальное можно добавить потом.`}
      dirty={Object.keys(changes).length > 0}
      saving={save.isPending}
      error={problem || save.error}
      submitLabel={chosen.length > 0 ? `Включить: ${chosen.length}` : "Не включать"}
      onSubmit={submit}
      onClose={onClose}
    >
      {works.length === 0 ? <Spinner label="Загружаем список работ…" /> : (
        <ul className="grid gap-3">
          <Item title="Страховка" row={row(INSURANCE)} onChange={(patch) => change(INSURANCE, patch)}>
            <Field label="Действует до"><DatePicker value={row(INSURANCE).date} onValueChange={(date) => change(INSURANCE, { date })} /></Field>
          </Item>
          {inspection && (
            <Item title={inspection.name_ru} row={row(INSPECTION)} onChange={(patch) => change(INSPECTION, patch)}>
              <Field label="Действует до"><DatePicker value={row(INSPECTION).date} onValueChange={(date) => change(INSPECTION, { date })} /></Field>
            </Item>
          )}
          {repeated.map((work) => {
            const value = row(work.slug);
            return (
              <Item title={work.name_ru} row={value} key={work.slug} onChange={(patch) => change(work.slug, patch)}>
                <div className="grid grid-cols-2 gap-3">
                  <Field label="Когда делали"><DatePicker value={value.date} onValueChange={(date) => change(work.slug, { date })} max={today} /></Field>
                  <Field label="На пробеге, км"><Input type="number" inputMode="numeric" value={value.odometer} onChange={(event) => change(work.slug, { odometer: event.target.value })} min={0} max={2000000} /></Field>
                  <Field label="Каждые, км"><Input type="number" inputMode="numeric" value={value.km} onChange={(event) => change(work.slug, { km: event.target.value })} min={1} max={2000000} placeholder="Не важно" /></Field>
                  <Field label="Каждые, мес."><Input type="number" inputMode="numeric" value={value.months} onChange={(event) => change(work.slug, { months: event.target.value })} min={1} max={240} placeholder="Не важно" /></Field>
                </div>
                <p className="text-xs leading-5 text-muted">Не помните, когда делали? Оставьте пустым, посчитаем от сегодняшнего дня.</p>
              </Item>
            );
          })}
          {tyres && <Item title="Сезонная смена шин" row={row(TYRES)} onChange={(patch) => change(TYRES, patch)}><p className="text-sm leading-6 text-muted">Напомним в середине апреля и октября.</p></Item>}
        </ul>
      )}
      <p className="text-xs leading-5 text-muted">Интервалы обычные, сверьтесь с руководством по автомобилю.</p>
    </FormDialog>
  );
}

function Item({ title, row, onChange, children }: { title: string; row: Row; onChange: (patch: Partial<Row>) => void; children: React.ReactNode }) {
  return (
    <li className="rounded-2xl border border-line p-4">
      <label className="flex min-h-8 cursor-pointer items-center justify-between gap-3 font-semibold">
        {title}
        <input type="checkbox" role="switch" checked={row.on} onChange={(event) => onChange({ on: event.target.checked })} />
      </label>
      {row.on && <div className="mt-3 grid gap-3">{children}</div>}
    </li>
  );
}
