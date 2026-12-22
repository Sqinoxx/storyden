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
  return `${value < 10 ? oneDigit.format(value) : whole.format(value)} %`;
}

export function toCSV(rows: (string | number | undefined)[][]): string {
  const cell = (v: string | number | undefined) => {
    if (v === undefined) return "";
    if (typeof v === "number") return String(v).replace(".", ",");
    return /[";\n]/.test(v) ? `"${v.replaceAll('"', '""')}"` : v;
  };
  return `\uFEFF${rows.map((r) => r.map(cell).join(";")).join("\r\n")}`;
}
