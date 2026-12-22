import type { StatisticsReportCompare } from "@/api/openapi-schema";

export const PRESETS = [
  "heute",
  "gestern",
  "7",
  "30",
  "90",
  "365",
  "semester",
  "vorsemester",
  "alles",
] as const;

export type Preset = (typeof PRESETS)[number];

export const PRESET_LABEL: Record<Preset, string> = {
  heute: "Heute",
  gestern: "Gestern",
  "7": "Letzte 7 Tage",
  "30": "Letzte 30 Tage",
  "90": "Letzte 90 Tage",
  "365": "Letzte 12 Monate",
  semester: "Dieses Semester",
  vorsemester: "Letztes Semester",
  alles: "Seit Beginn",
};

export type Range = { from?: string; to: string };

const DAY_MS = 86_400_000;
const DAY_PATTERN = /^\d{4}-\d{2}-\d{2}$/;

const berlinDay = new Intl.DateTimeFormat("sv-SE", {
  timeZone: "Europe/Berlin",
  year: "numeric",
  month: "2-digit",
  day: "2-digit",
});

export function todayInBerlin(now = new Date()): string {
  return berlinDay.format(now);
}

const berlinHour = new Intl.DateTimeFormat("en-GB", {
  hour: "2-digit",
  hourCycle: "h23",
  timeZone: "Europe/Berlin",
});

export function hourInBerlin(at: Date): number {
  return Number(berlinHour.format(at));
}

function parse(day: string): number {
  return Date.parse(`${day}T00:00:00Z`);
}

export function isDay(day: string | null | undefined): day is string {
  return !!day && DAY_PATTERN.test(day) && !Number.isNaN(parse(day));
}

export function addDays(day: string, count: number): string {
  return new Date(parse(day) + count * DAY_MS).toISOString().slice(0, 10);
}

export function daysBetween(from: string, to: string): number {
  return Math.round((parse(to) - parse(from)) / DAY_MS);
}

// Summer term from April, winter term from October, like everywhere else here.
function termStart(day: string): string {
  const year = Number(day.slice(0, 4));
  const month = Number(day.slice(5, 7));
  if (month >= 10) return `${year}-10-01`;
  if (month >= 4) return `${year}-04-01`;
  return `${year - 1}-10-01`;
}

export function presetRange(preset: Preset, today: string): Range {
  switch (preset) {
    case "heute":
      return { from: today, to: today };
    case "gestern":
      return { from: addDays(today, -1), to: addDays(today, -1) };
    case "semester":
      return { from: termStart(today), to: today };
    case "vorsemester":
      return periodBefore("semester", today);
    case "alles":
      return { to: today };
    default:
      return { from: addDays(today, 1 - Number(preset)), to: today };
  }
}

function monday(day: string): string {
  return addDays(day, -((new Date(parse(day)).getUTCDay() + 6) % 7));
}

// The last whole period before the running one.
export function periodBefore(
  period: "week" | "month" | "semester" | "year",
  today: string,
): Required<Range> {
  switch (period) {
    case "week": {
      const start = monday(today);
      return { from: addDays(start, -7), to: addDays(start, -1) };
    }
    case "month": {
      const to = addDays(`${today.slice(0, 7)}-01`, -1);
      return { from: `${to.slice(0, 7)}-01`, to };
    }
    case "semester": {
      const to = addDays(termStart(today), -1);
      return { from: termStart(to), to };
    }
    case "year": {
      const year = Number(today.slice(0, 4)) - 1;
      return { from: `${year}-01-01`, to: `${year}-12-31` };
    }
  }
}

export function customRange(
  from: string | null,
  to: string | null,
  today: string,
): Range | undefined {
  if (!isDay(from) || !isDay(to) || from > to || from > today) return undefined;
  return { from, to: to > today ? today : to };
}

export function shiftRange(
  range: Range,
  direction: -1 | 1,
  today: string,
): Range | undefined {
  if (!range.from) return undefined;
  const length = daysBetween(range.from, range.to) + 1;
  const to = addDays(range.to, direction * length);
  const from = addDays(range.from, direction * length);
  if (from > today) return undefined;
  return { from, to: to > today ? today : to };
}

const full = new Intl.DateTimeFormat("de-DE", {
  day: "numeric",
  month: "long",
  year: "numeric",
  timeZone: "UTC",
});
const withoutYear = new Intl.DateTimeFormat("de-DE", {
  day: "numeric",
  month: "long",
  timeZone: "UTC",
});
const withWeekday = new Intl.DateTimeFormat("de-DE", {
  weekday: "short",
  day: "numeric",
  month: "short",
  year: "numeric",
  timeZone: "UTC",
});
const monthAndYear = new Intl.DateTimeFormat("de-DE", {
  month: "long",
  year: "numeric",
  timeZone: "UTC",
});
const tick = new Intl.DateTimeFormat("de-DE", {
  day: "numeric",
  month: "numeric",
  timeZone: "UTC",
});
const monthTick = new Intl.DateTimeFormat("de-DE", {
  month: "short",
  year: "2-digit",
  timeZone: "UTC",
});

export function formatDay(day: string): string {
  return full.format(parse(day));
}

export function formatRange(from: string, to: string): string {
  if (from === to) return formatDay(from);
  const start =
    from.slice(0, 4) === to.slice(0, 4)
      ? withoutYear.format(parse(from))
      : full.format(parse(from));
  return `${start} bis ${full.format(parse(to))}`;
}

export type StepName = "hour" | "day" | "week" | "month";

export function formatTick(day: string, hour: number | undefined): string {
  return hour === undefined ? tick.format(parse(day)) : `${hour} Uhr`;
}

export function formatPointTick(
  step: StepName,
  day: string,
  hour?: number,
): string {
  return step === "month"
    ? monthTick.format(parse(day))
    : formatTick(day, hour);
}

export function formatPoint(
  step: StepName,
  day: string,
  hour?: number,
): string {
  switch (step) {
    case "hour":
      return `${withWeekday.format(parse(day))}, ${hour ?? 0} bis ${(hour ?? 0) + 1} Uhr`;
    case "week":
      return `Woche ab ${withWeekday.format(parse(day))}`;
    case "month":
      return monthAndYear.format(parse(day));
    default:
      return withWeekday.format(parse(day));
  }
}

export const COMPARE_LABEL: Record<StatisticsReportCompare, string> = {
  previous: "Zeitraum davor",
  year: "Vor einem Jahr",
  semester: "Ein Semester vorher",
  none: "Kein Vergleich",
};
