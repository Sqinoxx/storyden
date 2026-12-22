"use client";

import { Plus, Trash2 } from "lucide-react";
import { useState } from "react";

import { handle } from "@/api/client";
import {
  adminStatisticsMarkerCreate,
  adminStatisticsMarkerDelete,
  useAdminStatisticsMarkerList,
} from "@/api/openapi-client/admin";
import {
  StatisticsMarker,
  StatisticsMarkerInput,
  StatisticsMarkerKind,
} from "@/api/openapi-schema";
import { useConfirmation } from "@/components/site/useConfirmation";

import styles from "./center.module.css";

import { Panel } from "./Panel";
import { Editor, SelectField } from "./WatchForm";
import { MARKER_LABEL, markerName } from "./markers";
import { formatRange, isDay } from "./range";

const MAX_LABEL = 60;
const SHORT = 8;

export function MarkerPanel({
  today,
  canEdit,
}: {
  today: string;
  canEdit: boolean;
}) {
  const [adding, setAdding] = useState(false);
  const [expanded, setExpanded] = useState(false);
  const { data, mutate } = useAdminStatisticsMarkerList();
  const markers = [...(data?.markers ?? [])].reverse();
  const visible = expanded ? markers : markers.slice(0, SHORT);

  async function handleSave(input: StatisticsMarkerInput) {
    await handle(
      async () => {
        await adminStatisticsMarkerCreate(input);
        await mutate();
        setAdding(false);
      },
      {
        describeError: () => ({
          title: "Die Markierung wurde nicht gespeichert.",
        }),
      },
    );
  }

  async function handleDelete(id: string) {
    await handle(
      async () => {
        await adminStatisticsMarkerDelete(id);
        await mutate();
      },
      {
        describeError: () => ({
          title: "Die Markierung wurde nicht gelöscht.",
        }),
      },
    );
  }

  return (
    <Panel
      title="Markierungen"
      action={
        canEdit &&
        !adding && (
          <button
            type="button"
            className={styles["add"]}
            onClick={() => setAdding(true)}
          >
            <Plus size={16} aria-hidden />
            Markierung hinzufügen
          </button>
        )
      }
    >
      {adding && (
        <MarkerForm
          today={today}
          onSave={handleSave}
          onCancel={() => setAdding(false)}
        />
      )}
      {!adding && (
        <p className={styles["lead"]}>
          Erscheinen in den Diagrammen und erklären, warum sich etwas verändert.
          Neue Versionen des Forums trägt es selbst ein.
        </p>
      )}
      {visible.length > 0 && (
        <ul className={styles["saved"]}>
          {visible.map((m) => (
            <MarkerRow
              key={m.id}
              marker={m}
              canDelete={canEdit}
              onDelete={() => handleDelete(m.id)}
            />
          ))}
        </ul>
      )}
      {markers.length > SHORT && (
        <button
          type="button"
          className={styles["more"]}
          onClick={() => setExpanded(!expanded)}
        >
          {expanded ? "Weniger anzeigen" : `Alle ${markers.length} anzeigen`}
        </button>
      )}
    </Panel>
  );
}

function MarkerRow({
  marker,
  canDelete,
  onDelete,
}: {
  marker: StatisticsMarker;
  canDelete: boolean;
  onDelete: () => Promise<void>;
}) {
  const { isConfirming, handleConfirmAction, handleCancelAction } =
    useConfirmation(onDelete);
  const name = markerName(marker);

  return (
    <li>
      <span className={styles["marker"]}>
        {isConfirming ? `„${name}“ löschen?` : name}
        {!isConfirming && <small>{formatRange(marker.from, marker.to)}</small>}
      </span>
      {canDelete && (
        <div className={styles["rowActions"]}>
          {isConfirming ? (
            <>
              <button type="button" data-danger onClick={handleConfirmAction}>
                Löschen
              </button>
              <button type="button" onClick={handleCancelAction}>
                Behalten
              </button>
            </>
          ) : (
            <button
              type="button"
              aria-label={`Markierung ${name} löschen`}
              title="Löschen"
              onClick={handleConfirmAction}
            >
              <Trash2 size={16} aria-hidden />
            </button>
          )}
        </div>
      )}
    </li>
  );
}

function MarkerForm({
  today,
  onSave,
  onCancel,
}: {
  today: string;
  onSave: (input: StatisticsMarkerInput) => Promise<void>;
  onCancel: () => void;
}) {
  const [kind, setKind] = useState<StatisticsMarkerKind>("exams");
  const [label, setLabel] = useState("");
  const [from, setFrom] = useState(today);
  const [to, setTo] = useState(today);
  const ordered = isDay(from) && isDay(to) && from <= to;

  return (
    <Editor
      valid={!!label.trim() && ordered}
      submitLabel="Markierung speichern"
      onSubmit={() => onSave({ kind, label: label.trim(), from, to })}
      onCancel={onCancel}
    >
      <SelectField
        label="Art"
        value={kind}
        onChange={(v) => setKind(v as StatisticsMarkerKind)}
      >
        {Object.entries(MARKER_LABEL).map(([id, name]) => (
          <option key={id} value={id}>
            {name}
          </option>
        ))}
      </SelectField>
      <label className={styles["field"]}>
        <span>Name</span>
        <input
          type="text"
          value={label}
          maxLength={MAX_LABEL}
          placeholder="Zum Beispiel: Physikum"
          onChange={(e) => setLabel(e.target.value)}
        />
      </label>
      <label className={styles["field"]} data-narrow>
        <span>Erster Tag</span>
        <input
          type="date"
          value={from}
          onChange={(e) => {
            setFrom(e.target.value);
            if (e.target.value > to) setTo(e.target.value);
          }}
        />
      </label>
      <label className={styles["field"]} data-narrow>
        <span>Letzter Tag</span>
        <input
          type="date"
          value={to}
          min={from}
          onChange={(e) => setTo(e.target.value)}
        />
      </label>
      {!ordered && (
        <p role="alert">Der erste Tag muss vor dem letzten liegen.</p>
      )}
    </Editor>
  );
}
