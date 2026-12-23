"use client";

import { Plus } from "lucide-react";
import { ReactNode, useState } from "react";

import { handle } from "@/api/client";
import {
  adminStatisticsAlertCreate,
  adminStatisticsAlertDelete,
  adminStatisticsAlertUpdate,
} from "@/api/openapi-client/admin";
import {
  StatisticsAlert,
  StatisticsAlertCondition,
  StatisticsAlertInput,
  StatisticsAlertWindow,
} from "@/api/openapi-schema";

import styles from "./center.module.css";

import { Panel } from "./Panel";
import {
  AmountField,
  Editor,
  MeasureField,
  Reference,
  RowActions,
  SelectField,
} from "./WatchForm";
import { formatAgo, formatValue } from "./format";
import { GROUPS, SERVER_GROUP, findWatched } from "./measures";
import { addDays } from "./range";
import {
  CONDITION_LABEL,
  WINDOW_LABEL,
  alertRule,
  alertStanding,
  fromInput,
  isChange,
  toInput,
} from "./watch";

const NEW = "new";
const ALERT_GROUPS = [...GROUPS, SERVER_GROUP];
const CONDITIONS = Object.keys(CONDITION_LABEL) as StatisticsAlertCondition[];
const WINDOWS = Object.keys(WINDOW_LABEL) as StatisticsAlertWindow[];

const SUGGESTIONS: StatisticsAlertInput[] = [
  {
    measure: "server_disk",
    condition: "above",
    threshold: 0.9,
    window: "day",
    enabled: true,
  },
  {
    measure: "visit",
    condition: "drop",
    threshold: 0.4,
    window: "week",
    enabled: true,
  },
  {
    measure: "login_failed",
    condition: "above",
    threshold: 50,
    window: "day",
    enabled: true,
  },
  {
    measure: "server_errors",
    condition: "above",
    threshold: 20,
    window: "day",
    enabled: true,
  },
];

export function AlertPanel({
  alerts,
  today,
  canEdit,
  onChange,
}: {
  alerts: StatisticsAlert[];
  today: string;
  canEdit: boolean;
  onChange: () => Promise<unknown>;
}) {
  const [editing, setEditing] = useState<string>();
  const suggestions = SUGGESTIONS.filter(
    (s) => !alerts.some((a) => a.measure === s.measure),
  );

  async function handleSave(input: StatisticsAlertInput, id?: string) {
    await handle(
      async () => {
        await (id
          ? adminStatisticsAlertUpdate(id, input)
          : adminStatisticsAlertCreate(input));
        await onChange();
        setEditing(undefined);
      },
      {
        describeError: () => ({
          title: "Die Warnung wurde nicht gespeichert.",
        }),
      },
    );
  }

  async function handleDelete(id: string) {
    await handle(
      async () => {
        await adminStatisticsAlertDelete(id);
        await onChange();
      },
      { describeError: () => ({ title: "Die Warnung wurde nicht gelöscht." }) },
    );
  }

  return (
    <Panel
      title="Warnungen"
      action={
        canEdit &&
        editing !== NEW && (
          <button
            type="button"
            className={styles["add"]}
            onClick={() => setEditing(NEW)}
          >
            <Plus size={16} aria-hidden />
            Warnung hinzufügen
          </button>
        )
      }
    >
      {editing === NEW && (
        <AlertForm
          today={today}
          onSave={(input) => handleSave(input)}
          onCancel={() => setEditing(undefined)}
        />
      )}
      {alerts.length === 0 && editing !== NEW && (
        <p className={styles["empty"]}>
          Noch keine Warnung. Alle 15 Minuten wird geprüft, ob eine Kennzahl aus
          dem Rahmen fällt.
        </p>
      )}
      {alerts.length > 0 && (
        <ul className={styles["alerts"]}>
          {alerts.map((alert) => (
            <li key={alert.id}>
              {editing === alert.id ? (
                <AlertForm
                  alert={alert}
                  today={today}
                  onSave={(input) => handleSave(input, alert.id)}
                  onCancel={() => setEditing(undefined)}
                />
              ) : (
                <AlertStatus
                  alert={alert}
                  actions={
                    canEdit && (
                      <RowActions
                        name={`Warnung ${findWatched(alert.measure).label}`}
                        onEdit={() => setEditing(alert.id)}
                        onDelete={() => handleDelete(alert.id)}
                      />
                    )
                  }
                />
              )}
            </li>
          ))}
        </ul>
      )}
      {canEdit && !editing && suggestions.length > 0 && (
        <div className={styles["suggestions"]}>
          <h3>Vorschläge</h3>
          <ul>
            {suggestions.map((s) => (
              <li key={s.measure}>
                <button type="button" onClick={() => handleSave(s)}>
                  <Plus size={16} aria-hidden />
                  <span>
                    {findWatched(s.measure).label}
                    <small>{alertRule({ ...s, id: s.measure })}</small>
                  </span>
                </button>
              </li>
            ))}
          </ul>
        </div>
      )}
    </Panel>
  );
}

export function AlertStatus({
  alert,
  actions,
}: {
  alert: StatisticsAlert;
  actions?: ReactNode;
}) {
  const measure = findWatched(alert.measure);
  const standing = alertStanding(alert);

  return (
    <article className={styles["alert"]}>
      <div>
        <h3>{measure.label}</h3>
        <p>{alertRule(alert)}</p>
      </div>
      {actions}
      <p>
        <span className={styles["standing"]} data-tone={standing.tone}>
          {standing.text}
        </span>
        {alert.enabled && alert.value !== undefined && (
          <span>
            Gemessen: {formatValue(alert.value, measure.unit)}
            {alert.base !== undefined &&
              `, eine Woche davor ${formatValue(alert.base, measure.unit)}`}
          </span>
        )}
        {!alert.triggered_at && alert.last_triggered_at && (
          <span>
            Letzte Warnung {formatAgo(alert.last_triggered_at, Date.now())}
          </span>
        )}
      </p>
    </article>
  );
}

function AlertForm({
  alert,
  today,
  onSave,
  onCancel,
}: {
  alert?: StatisticsAlert;
  today: string;
  onSave: (input: StatisticsAlertInput) => Promise<void>;
  onCancel: () => void;
}) {
  const [measureID, setMeasureID] = useState(alert?.measure ?? "visit");
  const [chosen, setCondition] = useState<StatisticsAlertCondition>(
    alert?.condition ?? "drop",
  );
  const [window, setWindow] = useState<StatisticsAlertWindow>(
    alert?.window ?? "week",
  );
  const [enabled, setEnabled] = useState(alert?.enabled ?? true);
  const measure = findWatched(measureID);
  const isServer = SERVER_GROUP.measures.includes(measure);

  const condition = isServer && isChange(chosen) ? "above" : chosen;
  const unit = isChange(condition) ? "percent" : measure.unit;
  const [amount, setAmount] = useState(
    alert ? toInput(alert.threshold, unit) : "",
  );
  const threshold = fromInput(amount, unit);
  const valid =
    threshold !== undefined &&
    (!isChange(condition) || threshold > 0) &&
    (condition !== "drop" || threshold <= 1);

  return (
    <Editor
      valid={valid}
      submitLabel={alert ? "Warnung speichern" : "Warnung anlegen"}
      onSubmit={async () => {
        if (threshold === undefined) return;
        await onSave({
          measure: measureID,
          condition,
          threshold,
          window,
          enabled,
        });
      }}
      onCancel={onCancel}
    >
      <MeasureField
        groups={ALERT_GROUPS}
        value={measureID}
        onChange={setMeasureID}
      />
      <SelectField
        label="Warnen bei"
        value={condition}
        onChange={(v) => setCondition(v as StatisticsAlertCondition)}
      >
        {CONDITIONS.filter((c) => !isServer || !isChange(c)).map((c) => (
          <option key={c} value={c}>
            {CONDITION_LABEL[c]}
          </option>
        ))}
      </SelectField>
      <AmountField
        label="Grenze"
        unit={unit}
        value={amount}
        onChange={setAmount}
      />
      <SelectField
        label="Gemessen"
        value={window}
        onChange={(v) => setWindow(v as StatisticsAlertWindow)}
      >
        {WINDOWS.map((w) => (
          <option key={w} value={w}>
            {WINDOW_LABEL[w]}
          </option>
        ))}
      </SelectField>
      <Reference
        measure={measure}
        label={window === "day" ? "Gestern" : "In den letzten sieben Tagen"}
        range={{
          from: addDays(today, window === "day" ? -1 : -7),
          to: addDays(today, -1),
        }}
      />
      {isChange(condition) && (
        <p>Verglichen wird mit denselben Wochentagen eine Woche davor.</p>
      )}
      {alert && (
        <label className={styles["check"]}>
          <input
            type="checkbox"
            checked={enabled}
            onChange={(e) => setEnabled(e.target.checked)}
          />
          Warnung ist eingeschaltet
        </label>
      )}
    </Editor>
  );
}
