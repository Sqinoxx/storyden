import type {
  StatisticsReport,
  StatisticsReportCompare,
} from "@/api/openapi-schema";

import {
  Reading,
  changeOf,
  indexMetrics,
  median,
  readMeasures,
} from "./measures";

// Only plain counts: how much of a change is chance can be told for those.
const WATCHED = [
  "active_members",
  "visit",
  "signup",
  "posts",
  "reactions",
  "search",
  "file_download",
  "upload",
  "listing",
  "not_found",
  "login_failed",
  "report",
];

const PEAKS = ["visit", "posts", "signup", "file_download"];

const MIN_PERCENT = 20;
const MIN_CERTAINTY = 3;
const MIN_DAYS = 14;
const PEAK_FACTOR = 2;
const MAX_CHANGES = 4;

export type Hint =
  | {
      kind: "change";
      id: string;
      label: string;
      up: boolean;
      percent: number;
      good?: boolean;
    }
  | { kind: "peak"; id: string; label: string; date: string; factor: number };

// How far apart two counts are, measured in the spread that chance alone causes.
function certainty(a: number, b: number): number {
  return a + b === 0 ? 0 : Math.abs(a - b) / Math.sqrt(a + b);
}

export function findHints(report: StatisticsReport): Hint[] {
  const metrics = indexMetrics(report);

  const changes = readMeasures(WATCHED, metrics)
    .flatMap((reading): (Hint & { weight: number })[] => {
      const change = changeOf(reading);
      if (change.kind !== "up" && change.kind !== "down") return [];
      const weight = certainty(reading.current!, reading.previous!);
      if (change.percent < MIN_PERCENT || weight < MIN_CERTAINTY) return [];
      return [
        {
          kind: "change",
          id: reading.measure.id,
          label: reading.measure.label,
          up: change.kind === "up",
          percent: change.percent,
          good: change.good,
          weight,
        },
      ];
    })
    .sort((a, b) => b.weight - a.weight)
    .slice(0, MAX_CHANGES)
    .map(({ weight: _, ...hint }) => hint);

  const peaks =
    report.step === "day"
      ? readMeasures(PEAKS, metrics)
          .flatMap((r) => findPeak(r) ?? [])
          .sort((a, b) => b.factor - a.factor)
          .slice(0, 1)
      : [];

  return [...changes, ...peaks];
}

function findPeak({ measure, points }: Reading) {
  const known = points.flatMap((p) =>
    p.current === undefined ? [] : [{ date: p.date, value: p.current }],
  );
  if (known.length < MIN_DAYS) return undefined;

  const usual = median(known.map((p) => p.value));
  const top = known.reduce((best, p) => (p.value > best.value ? p : best));
  if (
    usual === 0 ||
    top.value < usual * PEAK_FACTOR ||
    certainty(top.value, usual) < MIN_CERTAINTY
  ) {
    return undefined;
  }
  return {
    kind: "peak" as const,
    id: measure.id,
    label: measure.label,
    date: top.date,
    factor: top.value / usual,
  };
}

export const THAN: Record<StatisticsReportCompare, string> = {
  previous: "als im Zeitraum davor",
  semester: "als ein Semester vorher",
  year: "als vor einem Jahr",
  none: "",
};
