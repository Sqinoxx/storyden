import type { Unit } from "./measures";

const whole = new Intl.NumberFormat("de-DE", { maximumFractionDigits: 0 });
const oneDigit = new Intl.NumberFormat("de-DE", { maximumFractionDigits: 1 });
const percent = new Intl.NumberFormat("de-DE", {
  style: "percent",
  maximumFractionDigits: 1,
});
const euro = new Intl.NumberFormat("de-DE", {
  style: "currency",
  currency: "EUR",
  maximumFractionDigits: 0,
});

export function formatDuration(seconds: number): string {
  if (seconds < 10) return `${oneDigit.format(seconds)} s`;
  const rounded = Math.round(seconds);
  if (rounded < 60) return `${rounded} s`;
  const minutes = Math.floor(rounded / 60);
  if (minutes < 60) {
    const rest = rounded % 60;
    return rest && minutes < 10 ? `${minutes} min ${rest} s` : `${minutes} min`;
  }
  return `${Math.floor(minutes / 60)} h ${minutes % 60} min`;
}

const BYTE_UNITS = ["B", "KB", "MB", "GB", "TB"];

export function formatBytes(bytes: number): string {
  let value = bytes;
  let unit = 0;
  while (value >= 1000 && unit < BYTE_UNITS.length - 1) {
    value /= 1000;
    unit++;
  }
  return `${(value < 10 && unit > 0 ? oneDigit : whole).format(value)} ${BYTE_UNITS[unit]}`;
}

const relative = new Intl.RelativeTimeFormat("de-DE", { numeric: "auto" });

export function formatAgo(date: string, now: number): string {
  const seconds = Math.max(0, (now - Date.parse(date)) / 1000);
  if (seconds < 60) return "gerade eben";
  if (seconds < 3600)
    return relative.format(-Math.floor(seconds / 60), "minute");
  if (seconds < 86_400)
    return relative.format(-Math.floor(seconds / 3600), "hour");
  return relative.format(-Math.floor(seconds / 86_400), "day");
}

const moment = new Intl.DateTimeFormat("de-DE", {
  day: "numeric",
  month: "long",
  year: "numeric",
  timeZone: "Europe/Berlin",
});
const clock = new Intl.DateTimeFormat("de-DE", {
  hour: "2-digit",
  minute: "2-digit",
  timeZone: "Europe/Berlin",
});

export function formatDate(date: string): string {
  return moment.format(new Date(date));
}

export function formatClock(date: string): string {
  return clock.format(new Date(date));
}

export function formatMillis(ms: number): string {
  return ms < 1000
    ? `${whole.format(ms)} ms`
    : `${oneDigit.format(ms / 1000)} s`;
}

export function formatPrice(cents: number): string {
  return cents === 0 ? "Geschenkt" : euro.format(cents / 100);
}

export function formatSpan(hours: number): string {
  if (hours < 1) return `${Math.max(1, Math.round(hours * 60))} min`;
  if (hours < 36) return `${whole.format(hours)} h`;
  const days = Math.round(hours / 24);
  return `${days} ${days === 1 ? "Tag" : "Tagen"}`;
}

export function formatRunway(days: number): string {
  if (days < 60) return `${days} ${days === 1 ? "Tag" : "Tage"}`;
  if (days < 730) return `etwa ${Math.round(days / 30.4)} Monate`;
  if (days < 3650) return `etwa ${Math.round(days / 365)} Jahre`;
  return "mehr als zehn Jahre";
}

export function formatValue(value: number | undefined, unit: Unit): string {
  if (value === undefined) return "–";
  switch (unit) {
    case "average":
      return oneDigit.format(value);
    case "percent":
      return percent.format(value);
    case "duration":
      return formatDuration(value);
    case "bytes":
      return formatBytes(value);
    case "euro":
      return euro.format(value);
    default:
      return whole.format(value);
  }
}

export function formatCount(value: number): string {
  return value > 0 && value < 10 && !Number.isInteger(value)
    ? oneDigit.format(value)
    : whole.format(value);
}

export function formatShare(part: number, total: number): string {
  if (!total) return "";
  const share = part / total;
  return share > 0 && share < 0.01
    ? "unter 1 %"
    : percent.format(Math.round(share * 100) / 100);
}

export function formatPercent(value: number): string {
  return `${value < 10 ? oneDigit.format(value) : whole.format(value)}\u00a0%`;
}

export function toCSV(rows: (string | number | undefined)[][]): string {
  const cell = (v: string | number | undefined) => {
    if (v === undefined) return "";
    if (typeof v === "number") return String(v).replace(".", ",");
    return /[";\n]/.test(v) ? `"${v.replaceAll('"', '""')}"` : v;
  };
  return `\uFEFF${rows.map((r) => r.map(cell).join(";")).join("\r\n")}`;
}
