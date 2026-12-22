"use client";

import { Plus } from "lucide-react";
import { ReactNode, useState } from "react";

import { handle } from "@/api/client";
import {
  adminStatisticsGoalCreate,
  adminStatisticsGoalDelete,
  adminStatisticsGoalUpdate,
} from "@/api/openapi-client/admin";
import {
  StatisticsGoal,
  StatisticsGoalInput,
  StatisticsGoalPeriod,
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
import { formatValue } from "./format";
import { GROUPS, findMeasure } from "./measures";
import { formatDay, periodBefore } from "./range";
import {
  PERIOD_LABEL,
  fromInput,
  goalOutlook,
  goalStanding,
  toInput,
} from "./watch";

const PERIODS = Object.keys(PERIOD_LABEL) as StatisticsGoalPeriod[];
const NEW = "new";

export function GoalPanel({
  goals,
  today,
  canEdit,
  onChange,
}: {
  goals: StatisticsGoal[];
  today: string;
  canEdit: boolean;
  onChange: () => Promise<unknown>;
}) {
  const [editing, setEditing] = useState<string>();

  async function handleSave(input: StatisticsGoalInput, id?: string) {
    await handle(
      async () => {
        await (id
          ? adminStatisticsGoalUpdate(id, input)
          : adminStatisticsGoalCreate(input));
        await onChange();
        setEditing(undefined);
      },
      { describeError: () => ({ title: "Das Ziel wurde nicht gespeichert." }) },
    );
  }

  async function handleDelete(id: string) {
    await handle(
      async () => {
        await adminStatisticsGoalDelete(id);
        await onChange();
      },
      { describeError: () => ({ title: "Das Ziel wurde nicht gelöscht." }) },
    );
  }

  return (
    <Panel
      title="Ziele"
      action={
        canEdit &&
        editing !== NEW && (
          <button
            type="button"
            className={styles["add"]}
            onClick={() => setEditing(NEW)}
          >
            <Plus size={16} aria-hidden />
            Ziel hinzufügen
          </button>
        )
      }
    >
      {editing === NEW && (
        <GoalForm
          today={today}
          onSave={(input) => handleSave(input)}
          onCancel={() => setEditing(undefined)}
        />
      )}
      {goals.length === 0 && editing !== NEW && (
        <p className={styles["empty"]}>
          Noch kein Ziel. Zum Beispiel: 500 neue Beiträge im Monat. Ein Ziel
          beginnt in jedem Zeitraum wieder von vorn.
        </p>
      )}
      {goals.length > 0 && (
        <ul className={styles["goals"]}>
          {goals.map((goal) => (
            <li key={goal.id}>
              {editing === goal.id ? (
                <GoalForm
                  goal={goal}
                  today={today}
                  onSave={(input) => handleSave(input, goal.id)}
                  onCancel={() => setEditing(undefined)}
                />
              ) : (
                <GoalStatus
                  goal={goal}
                  today={today}
                  actions={
                    canEdit && (
                      <RowActions
                        name={`Ziel ${findMeasure(goal.measure).label}`}
                        onEdit={() => setEditing(goal.id)}
                        onDelete={() => handleDelete(goal.id)}
                      />
                    )
                  }
                />
              )}
            </li>
          ))}
        </ul>
      )}
    </Panel>
  );
}

export function GoalStatus({
  goal,
  today,
  actions,
}: {
  goal: StatisticsGoal;
  today?: string;
  actions?: ReactNode;
}) {
  const measure = findMeasure(goal.measure);
  const standing = goalStanding(goal);
  const target = formatValue(goal.target, measure.unit);
  const share = Math.min(1, (goal.value ?? 0) / goal.target);

  return (
    <article className={styles["goal"]}>
      <header>
        <h3>{measure.label}</h3>
        <span>
          {today
            ? PERIOD_LABEL[goal.period].now
            : PERIOD_LABEL[goal.period].every}
        </span>
        {actions}
      </header>
      <p className={styles["goalValue"]}>
        <strong>{formatValue(goal.value, measure.unit)}</strong>{" "}
        {goal.lower ? `von höchstens ${target}` : `von ${target}`}
      </p>
      <div className={styles["progress"]} aria-hidden>
        <i data-tone={standing.tone} style={{ width: `${share * 100}%` }} />
        {goal.forecast !== undefined && goal.state !== "reached" && (
          <b style={{ left: `${goal.elapsed * 100}%` }} />
        )}
      </div>
      <p>
        <span className={styles["standing"]} data-tone={standing.tone}>
          {standing.text}
        </span>
        {today && <span>{goalOutlook(goal, today)}</span>}
      </p>
      {today && goal.earlier.length > 0 && <Earlier goal={goal} />}
    </article>
  );
}

function Earlier({ goal }: { goal: StatisticsGoal }) {
  const { unit } = findMeasure(goal.measure);
  const met = goal.earlier.filter((p) =>
    goal.lower ? (p.value ?? 0) <= goal.target : (p.value ?? 0) >= goal.target,
  ).length;
  const top = Math.max(goal.target, ...goal.earlier.map((p) => p.value ?? 0));

  return (
    <div className={styles["earlier"]}>
      <div aria-hidden>
        {goal.earlier.map((p) => (
          <i
            key={p.date}
            title={`Ab ${formatDay(p.date)}: ${formatValue(p.value, unit)}`}
            style={{ height: `${((p.value ?? 0) / top) * 100}%` }}
          />
        ))}
        <b style={{ bottom: `${(goal.target / top) * 100}%` }} />
      </div>
      <span>
        {goal.earlier.length === 1
          ? `Davor ${met ? "geschafft" : "nicht geschafft"}: ${formatValue(goal.earlier[0]?.value, unit)}`
          : `Davor in ${met} von ${goal.earlier.length} Zeiträumen geschafft`}
      </span>
    </div>
  );
}

function GoalForm({
  goal,
  today,
  onSave,
  onCancel,
}: {
  goal?: StatisticsGoal;
  today: string;
  onSave: (input: StatisticsGoalInput) => Promise<void>;
  onCancel: () => void;
}) {
  const [measureID, setMeasureID] = useState(goal?.measure ?? "active_members");
  const [period, setPeriod] = useState<StatisticsGoalPeriod>(
    goal?.period ?? "month",
  );
  const measure = findMeasure(measureID);
  const [amount, setAmount] = useState(
    goal ? toInput(goal.target, measure.unit) : "",
  );
  const target = fromInput(amount, measure.unit);
  const lower = measure.higherIsBetter === false;

  return (
    <Editor
      valid={!!target}
      submitLabel={goal ? "Ziel speichern" : "Ziel anlegen"}
      onSubmit={async () => {
        if (target) await onSave({ measure: measureID, period, target });
      }}
      onCancel={onCancel}
    >
      <MeasureField groups={GROUPS} value={measureID} onChange={setMeasureID} />
      <SelectField
        label="Zeitraum"
        value={period}
        onChange={(v) => setPeriod(v as StatisticsGoalPeriod)}
      >
        {PERIODS.map((p) => (
          <option key={p} value={p}>
            {PERIOD_LABEL[p].every}
          </option>
        ))}
      </SelectField>
      <AmountField
        label={lower ? "Höchstens" : "Mindestens"}
        unit={measure.unit}
        value={amount}
        onChange={setAmount}
      />
      <Reference
        measure={measure}
        label={PERIOD_LABEL[period].before}
        range={periodBefore(period, today)}
      />
    </Editor>
  );
}
