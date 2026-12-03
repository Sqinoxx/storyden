export function fill(text: string, vars: Record<string, string | number>) {
  return Object.entries(vars).reduce(
    (out, [key, v]) => out.replaceAll(`{${key}}`, String(v)),
    text,
  );
}

export function formatDateTime(iso: string) {
  return new Date(iso).toLocaleString("de-AT", {
    day: "2-digit",
    month: "2-digit",
    year: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  });
}

export const DEFAULT_LOGO_PATH = "/exam-protocol/logo.png";
