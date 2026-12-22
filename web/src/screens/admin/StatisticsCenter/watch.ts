import type {
  StatisticsAlert,
  StatisticsAlertCondition,
  StatisticsAlertWindow,
  StatisticsGoal,
  StatisticsGoalPeriod,
  StatisticsWeekFigure,
} from "@/api/openapi-schema";

import { formatDate, formatValue } from "./format";
import {
  Change,
  Unit,
  changeBetween,
  findMeasure,
  findWatched,
} from "./measures";
import { daysBetween } from "./range";

export const PERIOD_LABEL: Record<
  StatisticsGoalPeriod,
  { now: string; every: string; before: string }
> = {
  week: { now: "Diese Woche", every: "Jede Woche", before: "Letzte Woche" },
  month: {
    now: "Dieser Monat",
    every: "Jeden Monat",
    before: "Letzter Monat",
  },
  semester: {
    now: "Dieses Semester",
    every: "Jedes Semester",
    before: "Letztes Semester",
  },
  year: { now: "Dieses Jahr", every: "Jedes Jahr", before: "Letztes Jahr" },
};

export const WINDOW_LABEL: Record<StatisticsAlertWindow, string> = {
  day: "an einem Tag",
  week: "in sieben Tagen",
};

export const CONDITION_LABEL: Record<StatisticsAlertCondition, string> = {
  above: "mehr als",
  below: "weniger als",
  rise: "gestiegen um",
  drop: "gefallen um",
};

const INPUT: Record<Unit, { factor: number; suffix?: string }> = {
  count: { factor: 1 },
  average: { factor: 1 },
  percent: { factor: 100, suffix: "%" },
  duration: { factor: 1, suffix: "Sekunden" },
  bytes: { factor: 1e-9, suffix: "GB" },
  euro: { factor: 1, suffix: "€" },
};

export function isChange(condition: StatisticsAlertCondition): boolean {
  return condition === "rise" || condition === "drop";
}

export function inputSuffix(unit: Unit): string | undefined {
  return INPUT[unit].suffix;
}

function rounded(value: number): number {
  return Number(value.toPrecision(12));
}

export function toInput(value: number, unit: Unit): string {
  return String(rounded(value * INPUT[unit].factor)).replace(".", ",");
}

const THOUSANDS = /(?<=^[1-9]\d{0,2}(\.\d{3})*)\.(?=\d{3}(\D|$))/g;

export function fromInput(text: string, unit: Unit): number | undefined {
  const plain = text.trim().replace(THOUSANDS, "").replace(",", ".");
  const value = Number(plain);
  return plain === "" || !Number.isFinite(value) || value < 0
    ? undefined
    : rounded(value / INPUT[unit].factor);
}

export function alertRule(alert: StatisticsAlert): string {
  const { unit } = findWatched(alert.measure);
  const window = WINDOW_LABEL[alert.window];
  const change = `mindestens ${formatValue(alert.threshold, "percent")}`;

  switch (alert.condition) {
    case "above":
      return `Mehr als ${formatValue(alert.threshold, unit)} ${window}`;
    case "below":
      return `Weniger als ${formatValue(alert.threshold, unit)} ${window}`;
    case "rise":
      return `${upperFirst(window)} ${change} mehr als eine Woche davor`;
    case "drop":
      return `${upperFirst(window)} ${change} weniger als eine Woche davor`;
  }
}

function upperFirst(text: string): string {
  return text.charAt(0).toUpperCase() + text.slice(1);
}

export type Standing = { tone: "good" | "bad" | "idle"; text: string };

export function alertStanding(alert: StatisticsAlert): Standing {
  if (!alert.enabled) return { tone: "idle", text: "Ausgeschaltet" };
  if (alert.triggered_at) {
    return {
      tone: "bad",
      text: `Trifft zu seit ${formatDate(alert.triggered_at)}`,
    };
  }
  if (!alert.checked_at) return { tone: "idle", text: "Noch keine Zahlen" };
  return { tone: "good", text: "Unauffällig" };
}

export function goalStanding(goal: StatisticsGoal): Standing {
  const over = goal.value !== undefined && goal.value > goal.target;

  switch (goal.state) {
    case "reached":
      return { tone: "good", text: "Geschafft" };
    case "missed":
      return { tone: "bad", text: "Überschritten" };
    case "on_track":
      return { tone: "good", text: goal.lower ? "Im Rahmen" : "Auf Kurs" };
    case "behind":
      if (!goal.lower) return { tone: "bad", text: "Reicht so nicht" };
      return {
        tone: "bad",
        text: over ? "Gerade darüber" : "Wird so überschritten",
      };
    case "open":
      return { tone: "idle", text: "Noch offen" };
  }
}

export function goalOutlook(goal: StatisticsGoal, today: string): string {
  const left = daysBetween(today, goal.to);
  const time =
    left <= 0
      ? "Heute ist der letzte Tag."
      : `Noch ${left} ${left === 1 ? "Tag" : "Tage"}.`;
  if (goal.forecast === undefined || goal.state === "reached") return time;

  const { unit } = findMeasure(goal.measure);
  return `${time} Geht es so weiter, werden es ${formatValue(goal.forecast, unit)}.`;
}

export function weekChange(figure: StatisticsWeekFigure): Change {
  return changeBetween(
    figure.value,
    figure.previous,
    findMeasure(figure.measure).higherIsBetter,
  );
}

const MOVED_PERCENT = 15;
const MOVED_COUNT = 10;
const MOVED_SHOWN = 2;

// The figures that changed the most, leaving out those too small to matter.
export function movers(figures: StatisticsWeekFigure[]): {
  up: { label: string; percent: number }[];
  down: { label: string; percent: number }[];
} {
  const moved = (kind: "up" | "down") =>
    figures
      .flatMap((f) => {
        const change = weekChange(f);
        return change.kind === kind &&
          change.percent >= MOVED_PERCENT &&
          Math.max(f.value, f.previous ?? 0) >= MOVED_COUNT
          ? [{ label: findMeasure(f.measure).label, percent: change.percent }]
          : [];
      })
      .sort((a, b) => b.percent - a.percent)
      .slice(0, MOVED_SHOWN);

  return { up: moved("up"), down: moved("down") };
}
