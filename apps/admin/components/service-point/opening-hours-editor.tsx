import { Plus, Trash2 } from 'lucide-react';
import { Alert } from '@/components/ui/alert';
import { Button } from '@/components/ui/button';
import { Field, Textarea } from '@/components/ui/field';
import { Select } from '@/components/ui/select';
import { TimeInput } from '@/components/ui/time-input';
import { cn } from '@/lib/cn';
import { WEEKDAYS, type DayDraft, type DayKind, type HoursDraft, type IntervalDraft } from '@/lib/opening-hours';

const KIND_LABELS: Record<DayKind, string> = {
  unset: 'Не указано',
  open: 'По часам',
  all_day: 'Круглосуточно',
  closed: 'Выходной',
};

const KIND_OPTIONS = (Object.keys(KIND_LABELS) as DayKind[])
  .map((kind) => ({ value: kind, label: KIND_LABELS[kind], disabled: kind === 'unset' }));

const MODES = [
  { value: 'structured', label: 'По дням' },
  { value: 'raw', label: 'Текстом' },
] as const;

function DayRow({ day, disabled, onChange }: { day: DayDraft; disabled: boolean; onChange: (day: DayDraft) => void }) {
  const name = WEEKDAYS[day.weekday]?.full;

  function changeInterval(index: number, change: Partial<IntervalDraft>) {
    onChange({ ...day, intervals: day.intervals.map((interval, position) => position === index ? { ...interval, ...change } : interval) });
  }

  function changeKind(kind: DayKind) {
    const intervals = kind === 'open' && day.intervals.length === 0 ? [{ opens_at: '', closes_at: '' }] : day.intervals;
    onChange({ ...day, kind, intervals });
  }

  return (
    <div className="grid gap-3 border-b border-line py-4 last:border-b-0 sm:grid-cols-[8rem_10rem_minmax(0,1fr)] sm:items-start">
      <p className="text-sm font-semibold sm:pt-3.5">{name}</p>
      <Select aria-label={`${name}: режим работы`} value={day.kind} disabled={disabled} options={KIND_OPTIONS}
        onValueChange={(kind) => changeKind(kind as DayKind)} />
      {day.kind === 'open' && (
        <div className="grid gap-2">
          {day.intervals.map((interval, index) => (
            <div className="flex items-center gap-2" key={index}>
              <TimeInput className="w-32" aria-label={`${name}, начало интервала ${index + 1}`} value={interval.opens_at} disabled={disabled}
                onValueChange={(opens_at) => changeInterval(index, { opens_at })} />
              <span className="text-muted" aria-hidden="true">–</span>
              <TimeInput className="w-32" aria-label={`${name}, окончание интервала ${index + 1}`} value={interval.closes_at} disabled={disabled}
                onValueChange={(closes_at) => changeInterval(index, { closes_at })} />
              {day.intervals.length > 1 && (
                <Button variant="ghost" size="icon" aria-label={`${name}: удалить интервал ${index + 1}`} disabled={disabled}
                  onClick={(event) => {
                    event.currentTarget.parentElement?.parentElement?.querySelector<HTMLButtonElement>('[data-add-interval]')?.focus();
                    onChange({ ...day, intervals: day.intervals.filter((_, position) => position !== index) });
                  }}>
                  <Trash2 className="size-4" aria-hidden="true" />
                </Button>
              )}
            </div>
          ))}
          <Button data-add-interval variant="ghost" size="sm" className="min-h-11 w-fit" aria-label={`${name}: добавить интервал`} disabled={disabled}
            onClick={() => onChange({ ...day, intervals: [...day.intervals, { opens_at: '', closes_at: '' }] })}>
            <Plus className="size-4" aria-hidden="true" />Интервал
          </Button>
        </div>
      )}
    </div>
  );
}

export function OpeningHoursEditor({ original, value, error, disabled, onChange }: {
  /** Stored hours, to warn when saving would replace them. */
  original: HoursDraft;
  value: HoursDraft;
  error?: string;
  disabled: boolean;
  onChange: (value: HoursDraft) => void;
}) {
  const storedText = original.text.trim();
  const untouchedWeek = value.days.every((day) => day.kind === 'unset');
  const monday = value.days[0];

  return (
    <div className="grid gap-4">
      <div className="flex w-full gap-1 rounded-2xl border border-line bg-canvas p-1 sm:w-fit" role="group" aria-label="Формат часов работы">
        {MODES.map((mode) => (
          <button key={mode.value} type="button" aria-pressed={value.mode === mode.value} disabled={disabled}
            className={cn(
              'min-h-11 flex-1 whitespace-nowrap rounded-xl px-5 text-sm font-semibold transition-colors',
              value.mode === mode.value ? 'bg-white text-brand-dark shadow-sm' : 'text-muted hover:text-ink',
            )}
            onClick={() => onChange({ ...value, mode: mode.value })}>
            {mode.label}
          </button>
        ))}
      </div>

      {original.mode === 'structured' && value.mode === 'raw' && (
        <Alert tone="warning" title="Расписание по дням будет удалено">
          После сохранения останется только текст. Чтобы сохранить расписание, вернитесь к режиму «По дням».
        </Alert>
      )}
      {original.mode === 'raw' && value.mode === 'structured' && storedText && (
        <Alert tone="warning" title={untouchedWeek ? 'Сейчас часы записаны текстом' : 'Текст будет заменён расписанием'}>
          <p className="whitespace-pre-line">{storedText}</p>
          {untouchedWeek && <p className="mt-1">Пока вы не заполните дни, текст не изменится.</p>}
        </Alert>
      )}
      {error && <Alert>{error}</Alert>}

      {value.mode === 'raw' ? (
        <Field label="Часы работы текстом">
          <Textarea name="opening_hours" value={value.text} rows={3} maxLength={1000} disabled={disabled}
            onChange={(event) => onChange({ ...value, text: event.target.value })} />
        </Field>
      ) : (
        <>
          <div className="flex flex-wrap gap-2">
            <Button variant="secondary" size="sm" className="min-h-11" disabled={disabled}
              onClick={() => onChange({ ...value, days: value.days.map((day) => ({ ...day, kind: 'all_day' })) })}>
              Круглосуточно всю неделю
            </Button>
            <Button variant="secondary" size="sm" className="min-h-11" disabled={disabled || !monday || monday.kind === 'unset'}
              onClick={() => onChange({
                ...value,
                days: value.days.map((day) => monday && day.weekday > 0 && day.weekday < 5
                  ? { ...day, kind: monday.kind, intervals: monday.intervals }
                  : day),
              })}>
              Понедельник на все будни
            </Button>
          </div>
          <div>
            {value.days.map((day) => (
              <DayRow key={day.weekday} day={day} disabled={disabled}
                onChange={(next) => onChange({ ...value, days: value.days.map((item) => item.weekday === next.weekday ? next : item) })} />
            ))}
          </div>
          <p className="text-xs leading-5 text-muted">Интервал 22:00–02:00 означает работу через полночь.</p>
        </>
      )}
    </div>
  );
}
