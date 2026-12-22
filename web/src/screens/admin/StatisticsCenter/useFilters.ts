import {
  parseAsString,
  parseAsStringLiteral,
  useQueryState,
  useQueryStates,
} from "nuqs";

import {
  AdminStatisticsReportParams,
  StatisticsSubjectKind,
  StatisticsSubjectRef,
} from "@/api/openapi-schema";

import {
  PRESETS,
  Preset,
  Range,
  customRange,
  daysBetween,
  isDay,
  presetRange,
  todayInBerlin,
} from "./range";

const COMPARES = ["previous", "semester", "year", "none"] as const;
const STEPS = ["auto", "day", "week", "month"] as const;
export const SECTIONS = [
  "uebersicht",
  "live",
  "bericht",
  "ziele",
  "mitglieder",
  "inhalte",
  "nutzung",
  "dateien",
  "flohmarkt",
  "protokolle",
  "moderation",
  "technik",
] as const;

const DEFAULTS = {
  zeitraum: "30",
  vergleich: "previous",
  wer: "all",
  schritt: "auto",
  bereich: "uebersicht",
} as const;

const PARSERS = {
  zeitraum: parseAsStringLiteral(PRESETS).withDefault(DEFAULTS.zeitraum),
  von: parseAsString,
  bis: parseAsString,
  vergleich: parseAsStringLiteral(COMPARES).withDefault(DEFAULTS.vergleich),
  wer: parseAsString.withDefault(DEFAULTS.wer),
  schritt: parseAsStringLiteral(STEPS).withDefault(DEFAULTS.schritt),
  wert: parseAsString,
  bereich: parseAsStringLiteral(SECTIONS).withDefault(DEFAULTS.bereich),
  detail: parseAsString,
  woche: parseAsString,
};

// What a saved view remembers. A report about one week is not worth keeping.
const VIEW_KEYS = [
  "bereich",
  "detail",
  "zeitraum",
  "von",
  "bis",
  "vergleich",
  "wer",
  "schritt",
  "wert",
] as const;

export function viewQuery(
  state: Partial<Record<(typeof VIEW_KEYS)[number], string | null>>,
): string {
  const defaults: Record<string, string | undefined> = DEFAULTS;
  const query = new URLSearchParams();
  for (const key of VIEW_KEYS) {
    const value = state[key];
    if (value && value !== defaults[key]) query.set(key, value);
  }
  return query.toString();
}

export type Compare = (typeof COMPARES)[number];
export type Section = (typeof SECTIONS)[number];
export type StepChoice = (typeof STEPS)[number];

export function useFilters() {
  const [state, setState] = useQueryStates(PARSERS, { history: "replace" });

  const today = todayInBerlin();
  const custom = customRange(state.von, state.bis, today);
  const range: Range = custom ?? presetRange(state.zeitraum, today);
  const days = range.from ? daysBetween(range.from, range.to) + 1 : undefined;

  const params = {
    from: range.from,
    to: range.to,
    compare: range.from ? state.vergleich : "none",
    segment: state.wer === "all" ? undefined : state.wer,
    step: state.schritt === "auto" ? undefined : state.schritt,
  } satisfies AdminStatisticsReportParams;

  return {
    today,
    range,
    days,
    preset: custom ? undefined : state.zeitraum,
    compare: state.vergleich,
    segment: state.wer,
    step: state.schritt,
    selected: state.wert,
    section: state.bereich,
    subject: parseSubject(state.detail),
    week: isDay(state.woche) ? state.woche : undefined,
    query: viewQuery(state),
    params,
    setPreset: (zeitraum: Preset) =>
      setState({ zeitraum, von: null, bis: null }),
    setRange: ({ from, to }: Range) =>
      setState({ zeitraum: null, von: from ?? null, bis: to }),
    zoomTo: ({ from, to }: Range) =>
      setState(
        { zeitraum: null, von: from ?? null, bis: to },
        { history: "push" },
      ),
    setCompare: (vergleich: Compare) => setState({ vergleich }),
    setSegment: (wer: string) => setState({ wer }),
    setStep: (schritt: StepChoice) => setState({ schritt }),
    select: (wert: string) => setState({ wert }),
    setWeek: (woche: string) => setState({ woche }),
    openSection: (bereich: Section) =>
      setState({ bereich, detail: null, woche: null }, { history: "push" }),
    openMeasure: (wert: string, { from, to }: Range) =>
      setState(
        {
          bereich: null,
          detail: null,
          woche: null,
          zeitraum: null,
          von: from ?? null,
          bis: to,
          wert,
        },
        { history: "push" },
      ),
  };
}

export function parseSubject(
  raw: string | null,
): StatisticsSubjectRef | undefined {
  const [kind = "", ...rest] = (raw ?? "").split(":");
  const key = rest.join(":");
  return key && kind in StatisticsSubjectKind
    ? { kind: kind as StatisticsSubjectKind, key }
    : undefined;
}

export function useSubjectLink() {
  const [, setDetail] = useQueryState("detail", parseAsString);
  return {
    open: ({ kind, key }: StatisticsSubjectRef) => {
      void setDetail(`${kind}:${key}`, { history: "push" });
      window.scrollTo({ top: 0 });
    },
    close: () => void setDetail(null, { history: "push" }),
  };
}

export type Filters = ReturnType<typeof useFilters>;
