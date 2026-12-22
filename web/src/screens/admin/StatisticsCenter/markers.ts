import type {
  StatisticsMarker,
  StatisticsMarkerKind,
  StatisticsReport,
} from "@/api/openapi-schema";

import type { Point } from "./measures";
import { addDays, formatRange } from "./range";

export const MARKER_LABEL: Record<
  Exclude<StatisticsMarkerKind, "release">,
  string
> = {
  exams: "Klausurphase",
  holidays: "Ferien",
  event: "Ereignis",
};

// More dashed lines than this hide the curve instead of explaining it.
const MAX_RELEASE_LINES = 8;

export type PlacedMarker = {
  marker: StatisticsMarker;
  start: number;
  end: number;
};

export function pointKey({ date, hour }: Pick<Point, "date" | "hour">): string {
  return `${date} ${hour ?? ""}`;
}

export function bucketEnd(
  report: Pick<StatisticsReport, "to">,
  points: Point[],
  index: number,
): string {
  const next = points[index + 1];
  return next ? addDays(next.date, -1) : report.to;
}

export function placeMarkers(
  markers: StatisticsMarker[],
  report: Pick<StatisticsReport, "from" | "to" | "step">,
  points: Point[],
): PlacedMarker[] {
  if (report.step === "hour" || points.length === 0) return [];

  const placed = markers.flatMap((marker) => {
    if (marker.to < report.from || marker.from > report.to) return [];
    const from = marker.from < report.from ? report.from : marker.from;
    const start = points.findLastIndex((p) => p.date <= from);
    const end = points.findLastIndex((p) => p.date <= marker.to);
    return start < 0 ? [] : [{ marker, start, end }];
  });

  const releases = placed.filter((p) => p.marker.kind === "release");
  return releases.length > MAX_RELEASE_LINES
    ? placed.filter((p) => p.marker.kind !== "release")
    : placed;
}

export function markerName({ kind, label }: StatisticsMarker): string {
  return kind === "release" ? `Release ${label}` : label;
}

export function describeMarkers(placed: PlacedMarker[]): string[] {
  return placed.map(
    ({ marker }) =>
      `${markerName(marker)}: ${formatRange(marker.from, marker.to)}`,
  );
}
