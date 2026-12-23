"use client";

import { useRef } from "react";

import { useAdminStatisticsReport } from "@/api/openapi-client/admin";
import type { StatisticsServiceSettings } from "@/api/openapi-schema";

import styles from "./center.module.css";

import { BreakdownPanel, breakdownsOf } from "./Breakdowns";
import { FilterBar } from "./FilterBar";
import { HintList } from "./HintList";
import { MeasureList } from "./MeasureList";
import { LoadState } from "./Panel";
import { Recorder } from "./Recorder";
import { WeekMap } from "./WeekMap";
import {
  ALL_METRICS,
  CHANNELS,
  findMeasure,
  indexMetrics,
  readMeasure,
} from "./measures";
import type { Filters } from "./useFilters";

const REFRESH = 60_000;
const FALLBACK_HOURS = "visit";
const BREAKDOWNS = breakdownsOf("reading", "writing", "semesters");

const HOURS_LABEL: Record<string, string> = {
  visit: "Besuche",
  reply: "Antworten",
  like: "Likes",
  search_empty: "Suchen ohne Treffer",
  push_open: "Angetippte Push-Nachrichten",
};

export function OverviewSection({
  filters,
  settings,
}: {
  filters: Filters;
  settings: StatisticsServiceSettings | undefined;
}) {
  const recorder = useRef<HTMLDivElement>(null);
  const measure = findMeasure(filters.selected);
  const hours = measure.hours ?? FALLBACK_HOURS;

  const refreshInterval = filters.range.to === filters.today ? REFRESH : 0;
  const { data, error, isLoading, isValidating, mutate } =
    useAdminStatisticsReport(
      { ...filters.params, metric: ALL_METRICS },
      { swr: { refreshInterval } },
    );
  const { data: details } = useAdminStatisticsReport(
    {
      from: filters.params.from,
      to: filters.params.to,
      breakdown: BREAKDOWNS,
      heatmap: hours,
    },
    { swr: { refreshInterval } },
  );

  const breakdowns = details?.breakdowns ?? [];
  const metrics = indexMetrics(data);
  const stale =
    !!data &&
    (data.to !== filters.range.to ||
      (!!filters.range.from && data.from !== filters.range.from) ||
      data.segment !== filters.segment);

  function handleSelect(id: string) {
    filters.select(id);
    const top = recorder.current?.getBoundingClientRect().top ?? 0;
    if (top < 0) {
      recorder.current?.scrollIntoView({
        behavior: window.matchMedia("(prefers-reduced-motion: reduce)").matches
          ? "auto"
          : "smooth",
      });
    }
  }

  return (
    <>
      <FilterBar
        filters={filters}
        from={data?.from}
        busy={isLoading || (stale && isValidating)}
      />
      {filters.segment === "team" && settings?.include_team === false && (
        <p className={styles["notice"]}>
          Besuche, Seitenaufrufe, Suchen und Dateien von Admins werden nicht
          gezählt. Das lässt sich unter „Erfassung einstellen“ ändern.
        </p>
      )}

      {!data ? (
        <LoadState error={error} onRetry={() => mutate()} />
      ) : (
        <div className={styles["body"]} data-stale={stale || undefined}>
          <div ref={recorder} className={styles["anchor"]}>
            <Recorder
              report={data}
              channels={CHANNELS.map((id) =>
                readMeasure(findMeasure(id), metrics),
              )}
              selected={readMeasure(measure, metrics)}
              onSelect={handleSelect}
              onZoom={filters.zoomTo}
            />
          </div>

          <HintList
            report={data}
            compare={filters.compare}
            onSelect={handleSelect}
          />

          {filters.segment !== "all" && (
            <p className={styles["scope"]}>
              Die folgenden Aufschlüsselungen gelten immer für alle.
            </p>
          )}
          <div className={styles["panels"]}>
            <div className={styles["stack"]}>
              <WeekMap
                label={HOURS_LABEL[hours] ?? findMeasure(hours).label}
                cells={details?.heatmap ?? []}
              />
              <BreakdownPanel name="writing" breakdowns={breakdowns} />
            </div>
            <div className={styles["stack"]}>
              <BreakdownPanel name="reading" breakdowns={breakdowns} />
              <BreakdownPanel name="semesters" breakdowns={breakdowns} />
            </div>
          </div>

          <MeasureList
            metrics={metrics}
            selected={measure.id}
            onSelect={handleSelect}
          />
        </div>
      )}
    </>
  );
}
