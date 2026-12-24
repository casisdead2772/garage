"use client";

import { Check, X } from "lucide-react";
import { useId, useRef, useState, type KeyboardEvent, type ReactNode } from "react";
import { cn } from "@/lib/cn";
import { controlClass } from "./field";
import { Popover, PopoverAnchor, PopoverContent } from "./popover";

export type ComboboxOption = {
  value: string;
  label: string;
  /** Heading above the option; options of one group must follow each other. */
  group?: string;
  /** Extra text to search by, for example other spellings. */
  keywords?: readonly string[];
  disabled?: boolean;
};

type CommonProps = {
  options: readonly ComboboxOption[];
  placeholder?: string;
  /** Shown when nothing matches the typed text. */
  emptyText?: string;
  required?: boolean;
  disabled?: boolean;
  autoFocus?: boolean;
  maxLength?: number;
  className?: string;
  "aria-label"?: string;
  "aria-invalid"?: boolean;
  "data-field"?: string;
};

const normalize = (text: string) => text.trim().toLocaleLowerCase("ru").replaceAll("ё", "е");

/** Options that start with the text go first inside their group; the given order is kept otherwise. */
function search(options: readonly ComboboxOption[], text: string): ComboboxOption[] {
  const query = normalize(text);
  if (!query) return [...options];
  const rank = (option: ComboboxOption) => {
    const words = [option.label, ...(option.keywords ?? [])].map(normalize);
    return words.some((word) => word.startsWith(query)) ? 0 : words.some((word) => word.includes(query)) ? 1 : 2;
  };
  const groups = [...new Set(options.map((option) => option.group))];
  return options
    .map((option) => ({ option, rank: rank(option), group: groups.indexOf(option.group) }))
    .filter((item) => item.rank < 2)
    .toSorted((a, b) => a.group - b.group || a.rank - b.rank)
    .map((item) => item.option);
}

/** Input with a list below it. Focus never leaves the input; the list is driven by aria-activedescendant. */
function ComboboxField({
  options, text, query, selected, custom, before, clear, keepOpen = false, onText, onPick, onCustom, onClose, onEmptyBackspace,
  placeholder, emptyText = "Ничего не нашлось", className, disabled, ...input
}: CommonProps & {
  text: string;
  /** What to filter by; it differs from the text while the chosen label is shown. */
  query: string;
  selected: readonly string[];
  /** Offered as the last row: "keep what I typed". */
  custom?: string;
  /** Chips before the input. */
  before?: ReactNode;
  /** Present when there is something to clear. */
  clear?: () => void;
  keepOpen?: boolean;
  onText: (text: string) => void;
  onPick: (option: ComboboxOption) => void;
  onCustom?: () => void;
  onClose: () => void;
  onEmptyBackspace?: () => void;
}) {
  const id = useId();
  const inputRef = useRef<HTMLInputElement>(null);
  const boxRef = useRef<HTMLSpanElement>(null);
  const [open, setOpen] = useState(false);
  const [active, setActive] = useState(-1);
  const found = search(options, query);
  const rows = found.length + (custom ? 1 : 0);
  const expanded = open && !disabled;
  const rowId = (index: number) => `${id}-${index}`;

  function show() {
    setActive(-1);
    setOpen(true);
  }

  function close() {
    setOpen(false);
    setActive(-1);
    onClose();
  }

  function choose(index: number) {
    const option = found[index];
    if (option?.disabled) return;
    if (option) onPick(option);
    else onCustom?.();
    if (option && keepOpen) setActive(-1);
    else {
      setOpen(false);
      setActive(-1);
    }
  }

  function move(step: 1 | -1) {
    if (rows === 0) return;
    let next = active;
    for (let tries = 0; tries < rows; tries += 1) {
      next = next < 0 ? (step === 1 ? 0 : rows - 1) : (next + step + rows) % rows;
      if (!found[next]?.disabled) break;
    }
    setActive(next);
  }

  function onKeyDown(event: KeyboardEvent<HTMLInputElement>) {
    if (event.key === "ArrowDown" || event.key === "ArrowUp") {
      event.preventDefault();
      if (!expanded) show();
      else move(event.key === "ArrowDown" ? 1 : -1);
    } else if (event.key === "Enter" && expanded && (active >= 0 || query)) {
      // Never submits the form from an open list: takes the marked row, or the first match.
      event.preventDefault();
      if (active >= 0) choose(active);
      else if (custom && normalize(found[0]?.label ?? "") !== normalize(query)) choose(found.length);
      else if (found.length > 0) choose(0);
    } else if (event.key === "Escape" && expanded) {
      event.preventDefault();
      close();
    } else if (event.key === "Backspace" && !text) {
      onEmptyBackspace?.();
    }
  }

  const row = (index: number) => cn(
    "flex min-h-10 pointer-coarse:min-h-11 cursor-pointer items-center justify-between gap-3 rounded-lg px-3 py-2 text-sm font-normal leading-5",
    index === active ? "bg-canvas ring-1 ring-inset ring-edge" : "hover:bg-canvas",
  );

  return (
    <Popover open={expanded}>
      <PopoverAnchor asChild>
        <span
          ref={boxRef}
          className={cn(controlClass, "flex min-h-12 flex-wrap items-center gap-1.5 py-1.5 focus-within:border-plate focus-within:ring-4 focus-within:ring-plate/15", before && "pl-2", input["aria-invalid"] && "border-danger focus-within:border-danger focus-within:ring-danger/15", disabled && "cursor-not-allowed bg-canvas text-muted", className)}
        >
          {/* First in the DOM: a surrounding label belongs to its first control, which must not be a chip button. */}
          <input
            {...input}
            ref={inputRef}
            className="min-h-8 w-0 min-w-24 flex-1 bg-transparent outline-none placeholder:text-muted disabled:cursor-not-allowed"
            type="text"
            role="combobox"
            autoComplete="off"
            aria-autocomplete="list"
            aria-expanded={expanded}
            aria-controls={expanded ? id : undefined}
            aria-activedescendant={expanded && active >= 0 ? rowId(active) : undefined}
            placeholder={placeholder}
            disabled={disabled}
            value={text}
            onChange={(event) => { onText(event.target.value); show(); }}
            onClick={() => { if (!expanded) show(); }}
            onBlur={close}
            onKeyDown={onKeyDown}
          />
          {before && <span className="contents [&>*]:-order-1">{before}</span>}
          {clear && !disabled && (
            <button
              className="-mr-2 grid size-8 pointer-coarse:size-11 shrink-0 place-items-center rounded-lg text-muted hover:bg-canvas hover:text-ink"
              type="button"
              aria-label="Очистить"
              onMouseDown={(event) => event.preventDefault()}
              onClick={() => { clear(); inputRef.current?.focus(); }}
            >
              <X className="size-4" aria-hidden="true" />
            </button>
          )}
        </span>
      </PopoverAnchor>
      <PopoverContent
        className="w-[var(--radix-popover-trigger-width)]"
        role={undefined}
        onOpenAutoFocus={(event) => event.preventDefault()}
        onCloseAutoFocus={(event) => event.preventDefault()}
        // A press on the list must not take focus from the input.
        onMouseDown={(event) => event.preventDefault()}
        // The scroll lock of a surrounding dialog would block scrolling here.
        onWheel={(event) => event.stopPropagation()}
        onTouchMove={(event) => event.stopPropagation()}
      >
        <div className="max-h-[min(18rem,var(--radix-popover-content-available-height))] overflow-y-auto overscroll-contain p-1.5" id={id} role="listbox" aria-label="Варианты" aria-multiselectable={keepOpen || undefined}>
          {found.map((option, index) => {
            const chosen = selected.includes(option.value);
            return (
              <div role="presentation" key={option.value}>
                {option.group && option.group !== found[index - 1]?.group && (
                  <p className="px-3 pb-1 pt-3 text-xs font-semibold text-muted" role="presentation">{option.group}</p>
                )}
                <div
                  id={rowId(index)}
                  ref={index === active ? (node) => node?.scrollIntoView({ block: "nearest" }) : undefined}
                  role="option"
                  aria-selected={chosen}
                  aria-disabled={option.disabled || undefined}
                  className={cn(row(index), chosen && "font-semibold", option.disabled && "cursor-not-allowed opacity-45")}
                  onClick={() => choose(index)}
                >
                  <span className="min-w-0 break-words">{option.label}</span>
                  {chosen && <Check className="size-4 shrink-0 text-brand" aria-hidden="true" />}
                </div>
              </div>
            );
          })}
          {custom && (
            <div
              id={rowId(found.length)}
              ref={active === found.length ? (node) => node?.scrollIntoView({ block: "nearest" }) : undefined}
              role="option"
              aria-selected={false}
              className={cn(row(found.length), found.length > 0 && "mt-1 border-t border-line")}
              onClick={() => choose(found.length)}
            >
              <span className="min-w-0 break-words">Оставить «{custom}»</span>
            </div>
          )}
          {rows === 0 && <p className="px-3 py-3 text-sm text-muted">{emptyText}</p>}
        </div>
        <span className="sr-only" role="status">{found.length === 0 ? emptyText : `Вариантов: ${found.length}`}</span>
      </PopoverContent>
    </Popover>
  );
}

/**
 * Searchable choice of one option.
 * With allowCustom, typed text that is not an option is reported as { value: "", text }.
 * Without it, text that was not picked is dropped when the field loses focus.
 */
export function Combobox({ value, text, allowCustom = false, onChange, ...props }: CommonProps & {
  /** Value of the chosen option, or an empty string. */
  value: string;
  /** Free text when no option is chosen. */
  text?: string;
  allowCustom?: boolean;
  onChange: (next: { value: string; text: string }) => void;
}) {
  // Text being typed; null when the field shows the current choice.
  const [draft, setDraft] = useState<string | null>(null);
  const chosen = props.options.find((option) => value !== "" && option.value === value);
  const shown = draft ?? chosen?.label ?? text ?? "";
  const typed = draft?.trim() ?? "";
  const exact = props.options.some((option) => normalize(option.label) === normalize(typed));

  function type(next: string) {
    setDraft(next);
    if (allowCustom) {
      const match = props.options.find((option) => !option.disabled && normalize(option.label) === normalize(next));
      onChange(match ? { value: match.value, text: match.label } : { value: "", text: next });
    } else if (!next) {
      onChange({ value: "", text: "" });
    }
  }

  return (
    <ComboboxField
      {...props}
      text={shown}
      query={draft ?? ""}
      selected={chosen ? [chosen.value] : []}
      custom={allowCustom && typed && !exact ? typed : undefined}
      clear={shown && !props.required ? () => { setDraft(null); onChange({ value: "", text: "" }); } : undefined}
      onText={type}
      onPick={(option) => { setDraft(null); onChange({ value: option.value, text: option.label }); }}
      onCustom={() => setDraft(null)}
      onClose={() => setDraft(null)}
    />
  );
}

/** Searchable choice of several options, shown as removable chips. */
export function MultiCombobox({ values, onValuesChange, ...props }: CommonProps & {
  values: readonly string[];
  onValuesChange: (values: string[]) => void;
}) {
  const [query, setQuery] = useState("");
  const remove = (value: string) => onValuesChange(values.filter((item) => item !== value));

  return (
    <ComboboxField
      {...props}
      placeholder={values.length > 0 ? undefined : props.placeholder}
      required={props.required && values.length === 0}
      text={query}
      query={query}
      selected={values}
      keepOpen
      before={values.length > 0 && values.map((value) => {
        const label = props.options.find((option) => option.value === value)?.label ?? value;
        return (
          <span className="inline-flex max-w-full items-center rounded-lg bg-canvas pl-2.5 text-sm font-medium text-ink" key={value}>
            <span className="min-w-0 truncate">{label}</span>
            <button
              className="grid size-8 shrink-0 place-items-center rounded-lg text-muted hover:text-danger pointer-coarse:size-11 disabled:pointer-events-none"
              type="button"
              disabled={props.disabled}
              aria-label={`Убрать: ${label}`}
              onClick={(event) => { event.preventDefault(); remove(value); }}
            >
              <X className="size-3.5" aria-hidden="true" />
            </button>
          </span>
        );
      })}
      onText={setQuery}
      onPick={(option) => {
        setQuery("");
        if (values.includes(option.value)) remove(option.value);
        else onValuesChange([...values, option.value]);
      }}
      onClose={() => setQuery("")}
      onEmptyBackspace={() => { if (values.length > 0) onValuesChange(values.slice(0, -1)); }}
    />
  );
}
