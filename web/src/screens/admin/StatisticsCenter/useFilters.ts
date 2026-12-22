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
  presetRange,
  todayInBerlin,
} from "./range";

const COMPARES = ["previous", "year", "none"] as const;
const STEPS = ["auto", "day", "week", "month"] as const;
export const SECTIONS = [
  "uebersicht",
  "live",
  "nutzung",
  "dateien",
  "flohmarkt",
  "protokolle",
  "moderation",
  "technik",
] as const;

const PARSERS = {
  zeitraum: parseAsStringLiteral(PRESETS).withDefault("30"),
  von: parseAsString,
  bis: parseAsString,
  vergleich: parseAsStringLiteral(COMPARES).withDefault("previous"),
  wer: parseAsString.withDefault("all"),
  schritt: parseAsStringLiteral(STEPS).withDefault("auto"),
  wert: parseAsString,
  bereich: parseAsStringLiteral(SECTIONS).withDefault("uebersicht"),
  detail: parseAsString,
};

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
    params,
    setPreset: (zeitraum: Preset) =>
      setState({ zeitraum, von: null, bis: null }),
    setRange: ({ from, to }: Range) =>
      setState({ zeitraum: null, von: from ?? null, bis: to }),
    setCompare: (vergleich: Compare) => setState({ vergleich }),
    setSegment: (wer: string) => setState({ wer }),
    setStep: (schritt: StepChoice) => setState({ schritt }),
    select: (wert: string) => setState({ wert }),
    openSection: (bereich: Section) =>
      setState({ bereich, detail: null }, { history: "push" }),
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
