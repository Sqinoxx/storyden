"use client";

import { ArrowLeft, SlidersHorizontal } from "lucide-react";
import Link from "next/link";
import { useRef } from "react";

import {
  useAdminStatisticsCollectionGet,
  useAdminStatisticsReport,
} from "@/api/openapi-client/admin";
import { Permission } from "@/api/openapi-schema";
import { useSession } from "@/auth";
import { usePresence } from "@/lib/presence/usePresence";
import { hasPermission } from "@/utils/permissions";

import styles from "./center.module.css";

import { BREAKDOWNS, BreakdownPanel } from "./Breakdowns";
import { FilterBar } from "./FilterBar";
import { MeasureList } from "./MeasureList";
import { Recorder } from "./Recorder";
import { WeekMap } from "./WeekMap";
import { formatCount } from "./format";
import {
  ALL_METRICS,
  CHANNELS,
  findMeasure,
  indexMetrics,
  readMeasure,
} from "./measures";
import { useFilters } from "./useFilters";

const REFRESH = 60_000;
const FALLBACK_HOURS = "visit";

const HOURS_LABEL: Record<string, string> = {
  visit: "Besuche",
  reply: "Antworten",
  like: "Likes",
  search_empty: "Suchen ohne Treffer",
  push_open: "Angetippte Push-Nachrichten",
};

export function StatisticsCenterScreen() {
  const session = useSession();
  const filters = useFilters();
  const recorder = useRef<HTMLDivElement>(null);
  const live = filters.range.to === filters.today;
  const measure = findMeasure(filters.selected);
  const hours = measure.hours ?? FALLBACK_HOURS;

  const refreshInterval = live ? REFRESH : 0;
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
  const { data: collection } = useAdminStatisticsCollectionGet();

  const breakdowns = details?.breakdowns ?? [];
  const metrics = indexMetrics(data);
  const settings = collection?.settings;
  const filtered = filters.segment !== "all";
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
    <main className={`${styles["ink"]} ${styles["page"]}`}>
      <header className={styles["top"]}>
        <Link
          href="/admin?tab=statistics"
          className={styles["back"]}
          aria-label="Zur Administration"
        >
          <ArrowLeft size={18} aria-hidden />
          Administration
        </Link>
        <h1>Statistik</h1>
        <Online />
        {hasPermission(session, Permission.MANAGE_SETTINGS) && (
          <Link
            href="/admin?tab=statistics#erfassung"
            className={styles["settings"]}
            aria-label="Erfassung einstellen"
          >
            <SlidersHorizontal size={16} aria-hidden />
            <span>Erfassung einstellen</span>
          </Link>
        )}
      </header>

      <FilterBar
        filters={filters}
        from={data?.from}
        busy={isLoading || (stale && isValidating)}
      />

      {settings?.enabled === false && (
        <p className={styles["notice"]}>
          Die Erfassung ist ausgeschaltet. Es kommen keine neuen Zahlen dazu.
        </p>
      )}
      {filters.segment === "team" && settings?.include_team === false && (
        <p className={styles["notice"]}>
          Besuche, Seitenaufrufe, Suchen und Dateien von Admins werden nicht
          gezählt. Das lässt sich unter „Erfassung einstellen“ ändern.
        </p>
      )}

      {error && !data ? (
        <div className={styles["failed"]} role="alert">
          <p>Die Statistik konnte nicht geladen werden.</p>
          <button
            type="button"
            className={styles["primary"]}
            onClick={() => mutate()}
          >
            Erneut versuchen
          </button>
        </div>
      ) : !data ? (
        <div className={styles["loading"]} role="status">
          <span className={styles["srOnly"]}>Statistik wird geladen</span>
        </div>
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
            />
          </div>

          {filtered && (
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
              <BreakdownPanel name="reading" breakdowns={breakdowns} />
              <BreakdownPanel name="writing" breakdowns={breakdowns} />
            </div>
            <div className={styles["stack"]}>
              <BreakdownPanel name="devices" breakdowns={breakdowns} />
              <BreakdownPanel name="sources" breakdowns={breakdowns} />
              <BreakdownPanel name="semesters" breakdowns={breakdowns} />
            </div>
          </div>

          <MeasureList
            metrics={metrics}
            selected={measure.id}
            onSelect={handleSelect}
          />

          <footer className={styles["foot"]}>
            Besuche und Seitenaufrufe erscheinen nach wenigen Sekunden, Beiträge
            und Mitglieder nach bis zu 15 Minuten. Tage beginnen um Mitternacht
            deutscher Zeit.
          </footer>
        </div>
      )}
    </main>
  );
}

function Online() {
  const presence = usePresence();
  if (!presence) return null;

  return (
    <p className={styles["online"]}>
      <i aria-hidden />
      {formatCount(presence.online)} gerade online
    </p>
  );
}
