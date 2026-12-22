import type {
  StatisticsReport,
  StatisticsReportMetric,
  StatisticsReportValue,
} from "@/api/openapi-schema";

export type Unit =
  | "count"
  | "average"
  | "percent"
  | "duration"
  | "bytes"
  | "euro";

type Read = (metric: string) => StatisticsReportValue | undefined;

export type Measure = {
  id: string;
  label: string;
  hint: string;
  unit: Unit;
  metrics: string[];
  value: (read: Read) => number | undefined;
  // Whether a higher figure is good news. Undefined leaves changes uncoloured.
  higherIsBetter?: boolean;
  // Which metric shows when in the week this happens.
  hours?: string;
};

export type MeasureGroup = { title: string; measures: Measure[] };

function count(
  id: string,
  label: string,
  hint: string,
  options: Partial<Measure> = {},
): Measure {
  return {
    id,
    label,
    hint,
    unit: "count",
    metrics: [id],
    value: (read) => read(id)?.count,
    higherIsBetter: true,
    ...options,
  };
}

function ratio(
  top: number | undefined,
  bottom: number | undefined,
): number | undefined {
  return top === undefined || !bottom ? undefined : top / bottom;
}

const NEUTRAL = { higherIsBetter: undefined };
const LOWER = { higherIsBetter: false };

export const GROUPS: MeasureGroup[] = [
  {
    title: "Mitglieder",
    measures: [
      count(
        "active_members",
        "Aktive Mitglieder",
        "Wie viele verschiedene Mitglieder in dieser Zeit da waren.",
        { hours: "visit" },
      ),
      count(
        "active",
        "Aktive pro Tag",
        "Wie viele Mitglieder an einem durchschnittlichen Tag da sind.",
        { unit: "average", hours: "visit" },
      ),
      {
        id: "active_time",
        label: "Zeit pro Tag",
        hint: "Wie lange ein Mitglied an einem Tag, an dem es da ist, im Forum bleibt.",
        unit: "duration",
        metrics: ["active"],
        value: (read) => ratio(read("active")?.sum, read("active")?.count),
        higherIsBetter: true,
        hours: "visit",
      },
      count("signup", "Neue Mitglieder", "Neu angelegte Konten.", {
        hours: "signup",
      }),
      count("members", "Mitglieder gesamt", "Konten am Ende des Zeitraums."),
      count("login", "Anmeldungen", "Neue Sitzungen auf einem Gerät.", {
        hours: "login",
      }),
      count(
        "online_peak",
        "Gleichzeitig online",
        "Die meisten Mitglieder, die im selben Moment online waren.",
        { hours: "online_peak" },
      ),
    ],
  },
  {
    title: "Nutzung",
    measures: [
      count(
        "visit",
        "Besuche",
        "Ein Besuch beginnt, wenn jemand nach einer Pause wiederkommt.",
        { hours: "visit" },
      ),
      count("page_view", "Seitenaufrufe", "Geöffnete Seiten.", {
        hours: "page_view",
      }),
      {
        id: "pages_per_visit",
        label: "Seiten pro Besuch",
        hint: "Wie viele Seiten bei einem Besuch geöffnet werden.",
        unit: "average",
        metrics: ["page_view", "visit"],
        value: (read) => ratio(read("page_view")?.count, read("visit")?.count),
        higherIsBetter: true,
        hours: "page_view",
      },
      {
        id: "read_time",
        label: "Zeit pro Seite",
        hint: "Wie lange eine Seite im Schnitt sichtbar offen ist.",
        unit: "duration",
        metrics: ["page_time"],
        value: (read) => {
          const ms = ratio(read("page_time")?.sum, read("page_time")?.count);
          return ms === undefined ? undefined : ms / 1000;
        },
        higherIsBetter: true,
        hours: "page_view",
      },
      count("search", "Suchen", "Abgeschickte und getippte Suchen.", {
        hours: "search",
      }),
      {
        id: "search_miss",
        label: "Suchen ohne Treffer",
        hint: "Anteil der Suchen, die nichts gefunden haben.",
        unit: "percent",
        metrics: ["search_empty", "search"],
        value: (read) =>
          ratio(read("search_empty")?.count, read("search")?.count),
        ...LOWER,
        hours: "search_empty",
      },
      count("file_preview", "Dateivorschauen", "Im Forum angesehene Dateien.", {
        hours: "file_preview",
      }),
      count("file_download", "Downloads", "Heruntergeladene Dateien.", {
        hours: "file_download",
      }),
      count(
        "outbound",
        "Klicks nach außen",
        "Geöffnete Links zu anderen Websites.",
        NEUTRAL,
      ),
      count(
        "not_found",
        "Nicht gefundene Seiten",
        "Aufrufe, die ins Leere liefen.",
        LOWER,
      ),
    ],
  },
  {
    title: "Inhalte",
    measures: [
      {
        id: "posts",
        label: "Neue Beiträge",
        hint: "Themen und Antworten zusammen.",
        unit: "count",
        metrics: ["thread", "reply"],
        value: (read) => add(read("thread")?.count, read("reply")?.count),
        higherIsBetter: true,
        hours: "reply",
      },
      count("thread", "Neue Themen", "Ohne Entwürfe und Gelöschtes.", {
        hours: "thread",
      }),
      count("reply", "Antworten", "Ohne Gelöschtes.", { hours: "reply" }),
      count(
        "contributor",
        "Schreibende pro Tag",
        "Wie viele Mitglieder an einem durchschnittlichen Tag etwas schreiben.",
        { unit: "average" },
      ),
      {
        id: "reactions",
        label: "Likes und Reaktionen",
        hint: "Likes und Emojis zusammen.",
        unit: "count",
        metrics: ["like", "react"],
        value: (read) => add(read("like")?.count, read("react")?.count),
        higherIsBetter: true,
        hours: "like",
      },
      count("upload", "Hochgeladene Dateien", "Neue Dateien.", {
        hours: "upload",
      }),
      {
        id: "upload_size",
        label: "Hochgeladene Menge",
        hint: "Wie viel Speicher die neuen Dateien brauchen.",
        unit: "bytes",
        metrics: ["upload"],
        value: (read) => read("upload")?.sum,
        hours: "upload",
      },
      count("library_page", "Neue Wiki-Seiten", "Neu angelegte Seiten.", {
        hours: "library_page",
      }),
      count("library_edit", "Wiki-Bearbeitungen", "Gespeicherte Fassungen.", {
        hours: "library_edit",
      }),
    ],
  },
  {
    title: "Flohmarkt und Protokolle",
    measures: [
      count("listing", "Neue Inserate", "Eingestellte Artikel.", {
        hours: "listing",
      }),
      count("listing_sold", "Verkauft", "Als verkauft markierte Artikel.", {
        hours: "listing_sold",
      }),
      {
        id: "listing_volume",
        label: "Verkaufswert",
        hint: "Summe der Preise verkaufter Artikel.",
        unit: "euro",
        metrics: ["listing_sold"],
        value: (read) => {
          const cents = read("listing_sold")?.sum;
          return cents === undefined ? undefined : cents / 100;
        },
        higherIsBetter: true,
        hours: "listing_sold",
      },
      count("listing_offer", "Preisvorschläge", "Abgegebene Angebote.", {
        hours: "listing_offer",
      }),
      count("listing_favourite", "Gemerkte Inserate", "Neu gemerkte Artikel.", {
        hours: "listing_favourite",
      }),
      count("exam_protocol", "Gedankenprotokolle", "Eingereichte Protokolle.", {
        hours: "exam_protocol",
      }),
      count("access_request", "Zugangsanfragen", "Neue Anfragen und Zugänge.", {
        ...NEUTRAL,
        hours: "access_request",
      }),
    ],
  },
  {
    title: "Benachrichtigungen",
    measures: [
      count("notification", "Benachrichtigungen", "Im Forum zugestellt.", {
        ...NEUTRAL,
        hours: "notification",
      }),
      count("notification_read", "Davon gelesen", "Als gelesen markiert.", {
        hours: "notification_read",
      }),
      count("push_sent", "Push-Nachrichten", "Auf Geräte zugestellt.", {
        ...NEUTRAL,
        hours: "push_sent",
      }),
      {
        id: "push_rate",
        label: "Push angetippt",
        hint: "Anteil der zugestellten Push-Nachrichten, die geöffnet wurden.",
        unit: "percent",
        metrics: ["push_open", "push_sent"],
        value: (read) =>
          ratio(read("push_open")?.count, read("push_sent")?.count),
        higherIsBetter: true,
        hours: "push_open",
      },
      count(
        "email",
        "E-Mails",
        "Vom Forum verschickt oder in der Warteschlange.",
        {
          ...NEUTRAL,
          hours: "email",
        },
      ),
    ],
  },
  {
    title: "Moderation und Technik",
    measures: [
      count("report", "Meldungen", "Gemeldete Inhalte und Mitglieder.", {
        ...NEUTRAL,
        hours: "report",
      }),
      count("feedback", "Feedback", "Fehlerberichte und Wünsche.", {
        ...NEUTRAL,
        hours: "feedback",
      }),
      count("moderation", "Moderationsaktionen", "Einträge im Audit-Log.", {
        ...NEUTRAL,
        hours: "moderation",
      }),
      count(
        "login_failed",
        "Fehlgeschlagene Anmeldungen",
        "Falsches Passwort oder unbekanntes Konto.",
        { ...LOWER, hours: "login_failed" },
      ),
      count(
        "login_locked",
        "Gesperrte Anmeldungen",
        "Nach zu vielen Fehlversuchen abgewiesen.",
        { ...LOWER, hours: "login_locked" },
      ),
      count("ai", "KI-Anfragen", "Erfolgreich beantwortete Anfragen.", {
        ...NEUTRAL,
        hours: "ai",
      }),
      {
        id: "ai_time",
        label: "KI-Antwortzeit",
        hint: "Wie lange eine Antwort im Schnitt dauert.",
        unit: "duration",
        metrics: ["ai"],
        value: (read) => {
          const ms = ratio(read("ai")?.sum, read("ai")?.count);
          return ms === undefined ? undefined : ms / 1000;
        },
        ...LOWER,
        hours: "ai",
      },
      count("ai_failed", "KI-Fehler", "Anfragen, die gescheitert sind.", {
        ...LOWER,
        hours: "ai_failed",
      }),
    ],
  },
];

function add(a: number | undefined, b: number | undefined): number | undefined {
  return a === undefined && b === undefined ? undefined : (a ?? 0) + (b ?? 0);
}

export const MEASURES = GROUPS.flatMap((g) => g.measures);

function served(id: string, label: string, hint: string, unit: Unit): Measure {
  return {
    id,
    label,
    hint,
    unit,
    metrics: [],
    value: () => undefined,
    ...LOWER,
  };
}

// Only for alerts, since the server load is kept apart from the daily figures.
export const SERVER_GROUP: MeasureGroup = {
  title: "Server",
  measures: [
    served(
      "server_cpu",
      "Prozessorlast",
      "Durchschnitt der Stunde mit der höchsten Last.",
      "percent",
    ),
    served(
      "server_memory",
      "Arbeitsspeicher",
      "Durchschnitt der Stunde mit der höchsten Belegung.",
      "percent",
    ),
    served(
      "server_disk",
      "Belegter Speicherplatz",
      "Der letzte gemessene Stand.",
      "percent",
    ),
    served(
      "server_latency",
      "Antwortzeit des Servers",
      "Durchschnitt über alle Anfragen.",
      "duration",
    ),
    served(
      "server_errors",
      "Serverfehler",
      "Anfragen, die der Server nicht beantworten konnte.",
      "count",
    ),
  ],
};

export const CHANNELS = [
  "active_members",
  "visit",
  "page_view",
  "signup",
  "posts",
  "reactions",
  "file_download",
  "search",
];

export const ALL_METRICS = [...new Set(MEASURES.flatMap((m) => m.metrics))];

export function findMeasure(id: string | null | undefined): Measure {
  return MEASURES.find((m) => m.id === id) ?? MEASURES[0]!;
}

export function findWatched(id: string): Measure {
  return SERVER_GROUP.measures.find((m) => m.id === id) ?? findMeasure(id);
}

export function metricsOf(ids: string[]): string[] {
  return [...new Set(ids.flatMap((id) => findMeasure(id).metrics))];
}

export type Point = {
  date: string;
  hour?: number;
  current?: number;
  previous?: number;
};

export type Reading = {
  measure: Measure;
  current?: number;
  previous?: number;
  points: Point[];
  since?: string;
  // The filter for a group had no effect because this is only known overall.
  everybody: boolean;
  // The filter fits only one half of a ratio, so there is no honest figure.
  mixed: boolean;
};

export function readMeasure(
  measure: Measure,
  metrics: Map<string, StatisticsReportMetric>,
): Reading {
  const parts = measure.metrics.map((m) => metrics.get(m));
  const [first] = parts;
  const everybody = parts.every((p) => p?.segmented === false);
  const mixed = !everybody && parts.some((p) => p?.segmented === false);
  if (mixed) return { measure, points: [], everybody, mixed };

  const value = (
    pick: (m: StatisticsReportMetric) => StatisticsReportValue | undefined,
  ) =>
    measure.value((id) => {
      const metric = metrics.get(id);
      return metric && pick(metric);
    });

  return {
    measure,
    current: value((m) => m.current),
    previous: value((m) => m.previous),
    since: first?.since,
    everybody,
    mixed,
    points: (first?.points ?? []).map((p, i) => ({
      date: p.date,
      hour: p.hour,
      current: value((m) => m.points[i]?.current),
      previous: value((m) => m.points[i]?.previous),
    })),
  };
}

export function readMeasures(
  ids: string[],
  metrics: Map<string, StatisticsReportMetric>,
): Reading[] {
  return ids.map((id) => readMeasure(findMeasure(id), metrics));
}

export function indexMetrics(
  report: StatisticsReport | undefined,
): Map<string, StatisticsReportMetric> {
  return new Map(report?.metrics.map((m) => [m.metric, m]));
}

export type Change =
  | { kind: "none" }
  | { kind: "same" }
  | { kind: "new" }
  | { kind: "up" | "down"; percent: number; good?: boolean };

export function changeOf({ current, previous, measure }: Reading): Change {
  return changeBetween(current, previous, measure.higherIsBetter);
}

export function changeBetween(
  current: number | undefined,
  previous: number | undefined,
  higherIsBetter: boolean | undefined,
): Change {
  if (current === undefined || previous === undefined) return { kind: "none" };
  if (current === previous) return { kind: "same" };
  if (previous === 0) return { kind: "new" };

  const percent = ((current - previous) / previous) * 100;
  if (Math.abs(percent) < 0.5) return { kind: "same" };

  const up = percent > 0;
  return {
    kind: up ? "up" : "down",
    percent: Math.abs(percent),
    good: higherIsBetter === undefined ? undefined : up === higherIsBetter,
  };
}

export function median(values: number[]): number {
  const sorted = [...values].sort((a, b) => a - b);
  const mid = Math.floor(sorted.length / 2);
  return sorted.length % 2
    ? (sorted[mid] ?? 0)
    : ((sorted[mid - 1] ?? 0) + (sorted[mid] ?? 0)) / 2;
}
