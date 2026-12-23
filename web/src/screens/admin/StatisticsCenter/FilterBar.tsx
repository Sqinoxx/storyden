"use client";

import { Popover } from "@ark-ui/react/popover";
import { Portal } from "@ark-ui/react/portal";
import { Check, ChevronDown, ChevronLeft, ChevronRight } from "lucide-react";
import { FormEvent, ReactNode, useState } from "react";

import styles from "./center.module.css";

import { semesterLabel } from "./labels";
import {
  COMPARE_LABEL,
  PRESETS,
  PRESET_LABEL,
  customRange,
  formatRange,
  shiftRange,
} from "./range";
import type { Compare, Filters, StepChoice } from "./useFilters";

const SEMESTERS = Array.from({ length: 12 }, (_, i) => String(i + 1));

export function FilterBar({
  filters,
  from,
  busy,
  choices = ["compare", "segment", "step"],
}: {
  filters: Filters;
  from: string | undefined;
  busy: boolean;
  choices?: ("compare" | "segment" | "step")[];
}) {
  const { range, today, days } = filters;
  const back = shiftRange(range, -1, today);
  const forward = shiftRange(range, 1, today);

  return (
    <div className={styles["filters"]} aria-busy={busy}>
      <div className={styles["period"]}>
        <button
          type="button"
          className={styles["arrow"]}
          disabled={!back}
          onClick={() => back && filters.setRange(back)}
          aria-label="Einen Zeitraum zurück"
        >
          <ChevronLeft size={18} />
        </button>
        <PeriodPicker filters={filters} from={from} />
        <button
          type="button"
          className={styles["arrow"]}
          disabled={!forward}
          onClick={() => forward && filters.setRange(forward)}
          aria-label="Einen Zeitraum weiter"
        >
          <ChevronRight size={18} />
        </button>
      </div>

      {choices.includes("compare") && (
        <Choice
          label="Vergleich"
          value={range.from ? filters.compare : "none"}
          disabled={!range.from}
          onChange={(v) => filters.setCompare(v as Compare)}
        >
          <option value="previous">{COMPARE_LABEL.previous}</option>
          <option value="semester">{COMPARE_LABEL.semester}</option>
          <option value="year">{COMPARE_LABEL.year}</option>
          <option value="none">{COMPARE_LABEL.none}</option>
        </Choice>
      )}

      {choices.includes("segment") && (
        <Choice
          label="Wer"
          value={filters.segment}
          onChange={filters.setSegment}
        >
          <option value="all">Alle</option>
          <option value="member">Mitglieder ohne Admins</option>
          <option value="team">Admins</option>
          <option value="guest">Gäste</option>
          <optgroup label="Studiensemester">
            {[...SEMESTERS, "finished", "unknown"].map((s) => (
              <option key={s} value={`semester:${s}`}>
                {semesterLabel(s)}
              </option>
            ))}
          </optgroup>
        </Choice>
      )}

      {days !== 1 && choices.includes("step") && (
        <Choice
          label="Einteilung"
          value={filters.step}
          onChange={(v) => filters.setStep(v as StepChoice)}
        >
          <option value="auto">Automatisch</option>
          {(days === undefined || days <= 400) && (
            <option value="day">Tage</option>
          )}
          <option value="week">Wochen</option>
          <option value="month">Monate</option>
        </Choice>
      )}
    </div>
  );
}

function Choice({
  label,
  value,
  onChange,
  disabled,
  children,
}: {
  label: string;
  value: string;
  onChange: (value: string) => void;
  disabled?: boolean;
  children: ReactNode;
}) {
  return (
    <label className={styles["choice"]} data-disabled={disabled || undefined}>
      <span>{label}</span>
      <select
        value={value}
        disabled={disabled}
        onChange={(e) => onChange(e.target.value)}
      >
        {children}
      </select>
      <ChevronDown size={14} aria-hidden />
    </label>
  );
}

function PeriodPicker({
  filters,
  from,
}: {
  filters: Filters;
  from: string | undefined;
}) {
  const [open, setOpen] = useState(false);
  const { range, preset, today } = filters;
  const start = range.from ?? from;

  return (
    <Popover.Root
      open={open}
      onOpenChange={(e) => setOpen(e.open)}
      positioning={{ placement: "bottom-start" }}
      lazyMount
      unmountOnExit
    >
      <Popover.Trigger className={styles["periodTrigger"]}>
        <strong>{preset ? PRESET_LABEL[preset] : "Eigener Zeitraum"}</strong>
        <span>{start ? formatRange(start, range.to) : "Bis heute"}</span>
        <ChevronDown size={14} aria-hidden />
      </Popover.Trigger>
      <Portal>
        <Popover.Positioner>
          <Popover.Content className={`${styles["ink"]} ${styles["picker"]}`}>
            <Popover.Title className={styles["srOnly"]}>
              Zeitraum wählen
            </Popover.Title>
            <div className={styles["presets"]}>
              {PRESETS.map((p) => (
                <button
                  key={p}
                  type="button"
                  aria-pressed={p === preset}
                  onClick={() => {
                    filters.setPreset(p);
                    setOpen(false);
                  }}
                >
                  {PRESET_LABEL[p]}
                  {p === preset && <Check size={16} aria-hidden />}
                </button>
              ))}
            </div>
            <CustomRange
              from={start ?? today}
              to={range.to}
              today={today}
              onApply={(next) => {
                filters.setRange(next);
                setOpen(false);
              }}
            />
          </Popover.Content>
        </Popover.Positioner>
      </Portal>
    </Popover.Root>
  );
}

function CustomRange({
  from: initialFrom,
  to: initialTo,
  today,
  onApply,
}: {
  from: string;
  to: string;
  today: string;
  onApply: (range: { from?: string; to: string }) => void;
}) {
  const [from, setFrom] = useState(initialFrom);
  const [to, setTo] = useState(initialTo);
  const range = customRange(from, to, today);

  function handleSubmit(e: FormEvent) {
    e.preventDefault();
    if (range) onApply(range);
  }

  return (
    <form className={styles["custom"]} onSubmit={handleSubmit}>
      <label>
        <span>Von</span>
        <input
          type="date"
          value={from}
          max={today}
          onChange={(e) => setFrom(e.target.value)}
        />
      </label>
      <label>
        <span>Bis</span>
        <input
          type="date"
          value={to}
          max={today}
          onChange={(e) => setTo(e.target.value)}
        />
      </label>
      {!range && <p role="alert">Der erste Tag muss vor dem letzten liegen.</p>}
      <button type="submit" className={styles["primary"]} disabled={!range}>
        Zeitraum anzeigen
      </button>
    </form>
  );
}
