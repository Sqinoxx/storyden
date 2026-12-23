"use client";

import { ChevronDown, Pencil, Trash2 } from "lucide-react";
import { FormEvent, ReactNode, useState } from "react";

import { useAdminStatisticsReport } from "@/api/openapi-client/admin";
import { useConfirmation } from "@/components/site/useConfirmation";

import styles from "./center.module.css";

import { formatValue } from "./format";
import {
  Measure,
  MeasureGroup,
  Unit,
  indexMetrics,
  readMeasure,
} from "./measures";
import { Range, formatDay } from "./range";
import { inputSuffix } from "./watch";

export function Editor({
  valid,
  submitLabel,
  onSubmit,
  onCancel,
  children,
}: {
  valid: boolean;
  submitLabel: string;
  onSubmit: () => Promise<void>;
  onCancel: () => void;
  children: ReactNode;
}) {
  const [busy, setBusy] = useState(false);

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    setBusy(true);
    await onSubmit();
    setBusy(false);
  }

  return (
    <form className={styles["editor"]} onSubmit={handleSubmit}>
      {children}
      <div className={styles["editorActions"]}>
        <button
          type="submit"
          className={styles["primary"]}
          disabled={!valid || busy}
        >
          {submitLabel}
        </button>
        <button type="button" className={styles["quiet"]} onClick={onCancel}>
          Abbrechen
        </button>
      </div>
    </form>
  );
}

export function SelectField({
  label,
  value,
  onChange,
  children,
}: {
  label: string;
  value: string;
  onChange: (value: string) => void;
  children: ReactNode;
}) {
  return (
    <label className={styles["field"]}>
      <span>{label}</span>
      <span>
        <select value={value} onChange={(e) => onChange(e.target.value)}>
          {children}
        </select>
        <ChevronDown size={14} aria-hidden />
      </span>
    </label>
  );
}

export function MeasureField({
  groups,
  value,
  onChange,
}: {
  groups: MeasureGroup[];
  value: string;
  onChange: (id: string) => void;
}) {
  return (
    <SelectField label="Kennzahl" value={value} onChange={onChange}>
      {groups.map((g) => (
        <optgroup key={g.title} label={g.title}>
          {g.measures.map((m) => (
            <option key={m.id} value={m.id}>
              {m.label}
            </option>
          ))}
        </optgroup>
      ))}
    </SelectField>
  );
}

export function AmountField({
  label,
  unit,
  value,
  onChange,
}: {
  label: string;
  unit: Unit;
  value: string;
  onChange: (value: string) => void;
}) {
  const suffix = inputSuffix(unit);

  return (
    <label className={styles["field"]} data-narrow>
      <span>{suffix ? `${label} (${suffix})` : label}</span>
      <input
        type="text"
        inputMode="decimal"
        autoComplete="off"
        value={value}
        onChange={(e) => onChange(e.target.value)}
      />
    </label>
  );
}

// Without knowing the usual figure nobody can pick a sensible limit.
export function Reference({
  measure,
  label,
  range,
}: {
  measure: Measure;
  label: string;
  range: Required<Range>;
}) {
  const enabled = measure.metrics.length > 0;
  const { data } = useAdminStatisticsReport(
    { ...range, metric: measure.metrics },
    { swr: { enabled, keepPreviousData: false } },
  );
  if (!enabled) return <p>{measure.hint}</p>;

  const { current, since } = readMeasure(measure, indexMetrics(data));
  const partial = since && since > range.from && since <= range.to;

  return (
    <p>
      {measure.hint} {label}:{" "}
      <strong>
        {current === undefined && data
          ? "nicht bekannt"
          : formatValue(current, measure.unit)}
      </strong>
      {partial && ` (erst ab ${formatDay(since)} erfasst)`}
    </p>
  );
}

export function RowActions({
  name,
  onEdit,
  onDelete,
}: {
  name: string;
  onEdit: () => void;
  onDelete: () => Promise<void>;
}) {
  const { isConfirming, handleConfirmAction, handleCancelAction } =
    useConfirmation(onDelete);

  if (isConfirming) {
    return (
      <div className={styles["rowActions"]}>
        <button type="button" data-danger onClick={handleConfirmAction}>
          Löschen
        </button>
        <button type="button" onClick={handleCancelAction}>
          Behalten
        </button>
      </div>
    );
  }

  return (
    <div className={styles["rowActions"]}>
      <button
        type="button"
        aria-label={`${name} ändern`}
        title="Ändern"
        onClick={onEdit}
      >
        <Pencil size={16} aria-hidden />
      </button>
      <button
        type="button"
        aria-label={`${name} löschen`}
        title="Löschen"
        onClick={handleConfirmAction}
      >
        <Trash2 size={16} aria-hidden />
      </button>
    </div>
  );
}
