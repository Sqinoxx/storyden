export type UsageEvent = {
  t:
    | "page_view"
    | "page_time"
    | "page_exit"
    | "not_found"
    | "outbound"
    | "file_preview"
    | "file_download"
    | "vital";
  p?: string;
  f?: string;
  r?: string;
  u?: string;
  n?: string;
  q?: string;
  v?: number;
  i?: boolean;
};

export const MAX_BATCH = 40;

export class VisibleTimer {
  private total = 0;
  private since: number | null = null;

  start(now: number) {
    this.since ??= now;
  }

  pause(now: number) {
    if (this.since === null) return;
    this.total += Math.max(0, now - this.since);
    this.since = null;
  }

  take(now: number) {
    const running = this.since !== null;
    this.pause(now);
    const spent = this.total;
    this.total = 0;
    if (running) this.since = now;
    return Math.round(spent);
  }
}

const FILE_PATH = /\/api\/(assets\/|drive\/folders\/[^/]+\/files\/)/;

export function classifyLink(
  href: string,
  isDownload: boolean,
  pageURL: string,
  apiURL: string,
): UsageEvent | undefined {
  let url: URL;
  try {
    url = new URL(href, pageURL);
  } catch {
    return undefined;
  }

  if (url.protocol !== "https:" && url.protocol !== "http:") return undefined;

  const own = [pageURL, apiURL].some((v) => new URL(v).origin === url.origin);
  if (!own) return { t: "outbound", u: url.hostname };

  if (!FILE_PATH.test(url.pathname)) return undefined;
  return { t: isDownload ? "file_download" : "file_preview", u: url.pathname };
}

export function externalReferrer(referrer: string, pageURL: string) {
  try {
    const url = new URL(referrer);
    return url.origin === new URL(pageURL).origin ? undefined : url.hostname;
  } catch {
    return undefined;
  }
}

export function encodeReport(events: UsageEvent[], standalone: boolean) {
  return JSON.stringify({ s: standalone, e: events });
}
