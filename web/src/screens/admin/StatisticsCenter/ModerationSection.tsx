"use client";

import Link from "next/link";
import { useState } from "react";

import {
  useAdminStatisticsModeration,
  useAdminStatisticsReport,
} from "@/api/openapi-client/admin";
import {
  StatisticsFeedback,
  StatisticsHelper,
  StatisticsModeration,
  StatisticsPass,
  StatisticsQueueItem,
} from "@/api/openapi-schema";

import styles from "./center.module.css";

import { Bars } from "./Bars";
import { BreakdownPanel, breakdownsOf } from "./Breakdowns";
import { Column, DataTable } from "./DataTable";
import { FilterBar } from "./FilterBar";
import { LoadState, Panel } from "./Panel";
import { Recorder } from "./Recorder";
import { SubjectName } from "./SubjectName";
import { formatAgo, formatCount, formatSpan } from "./format";
import { reportedLabel } from "./labels";
import { indexMetrics, metricsOf, readMeasures } from "./measures";
import type { Filters } from "./useFilters";

const CHANNELS = ["report", "moderation", "access_request", "feedback"];
const REFRESH = 60_000;

export function ModerationSection({ filters }: { filters: Filters }) {
  const { from, to, compare, step } = filters.params;
  const [selectedID, setSelectedID] = useState(CHANNELS[0]!);
  const report = useAdminStatisticsReport({
    from,
    to,
    compare,
    step,
    metric: metricsOf(CHANNELS),
    breakdown: breakdownsOf("actions"),
  });
  const { data, error, isLoading, mutate } = useAdminStatisticsModeration(
    { from, to },
    { swr: { refreshInterval: REFRESH } },
  );

  const readings = readMeasures(CHANNELS, indexMetrics(report.data));

  return (
    <>
      <FilterBar
        filters={filters}
        from={data?.from}
        busy={report.isLoading || isLoading}
        choices={["compare", "step"]}
      />
      {!report.data || !data ? (
        <LoadState
          error={report.error ?? error}
          onRetry={() => {
            void report.mutate();
            void mutate();
          }}
        />
      ) : (
        <div className={styles["body"]}>
          <Queue items={data.queue} />
          <Recorder
            report={report.data}
            channels={readings}
            selected={readings.find((r) => r.measure.id === selectedID)!}
            onSelect={setSelectedID}
            onZoom={filters.zoomTo}
          />
          <div className={styles["panels"]}>
            <div className={styles["stack"]}>
              <Passes passes={data.passes} />
              {data.team && <Team team={data.team} />}
              <Feedback rows={data.feedback} />
            </div>
            <div className={styles["stack"]}>
              <Reports data={data} />
              <BreakdownPanel
                name="actions"
                breakdowns={report.data.breakdowns}
              />
            </div>
          </div>
        </div>
      )}
    </>
  );
}

const QUEUE: Record<string, { label: string; href: string }> = {
  report: { label: "Meldungen", href: "/reports" },
  access_request: { label: "Zugangsanfragen", href: "/access?tab=requests" },
  post: { label: "Beiträge zu prüfen", href: "/queue" },
  library_page: { label: "Wiki-Seiten zu prüfen", href: "/queue" },
  feedback: { label: "Offenes Feedback", href: "/admin?tab=bug_reports" },
};

function Queue({ items }: { items: StatisticsQueueItem[] }) {
  return (
    <section className={styles["queue"]} aria-label="Das wartet gerade">
      {items.map((i) => {
        const { label, href } = QUEUE[i.kind] ?? { label: i.kind, href: "" };
        return (
          <Link
            key={i.kind}
            href={href}
            data-waiting={i.count > 0 || undefined}
          >
            <span>{label}</span>
            <strong>{formatCount(i.count)}</strong>
            <small>
              {i.oldest_at
                ? `${i.count === 1 ? "Seit" : "Älteste"} ${formatAgo(i.oldest_at, Date.now())}`
                : "Alles erledigt"}
            </small>
          </Link>
        );
      })}
    </section>
  );
}

function Reports({ data }: { data: StatisticsModeration }) {
  const { total, resolved, automatic, median_hours, kinds } = data.reports;

  return (
    <Panel title="Was wird gemeldet?">
      {total === 0 ? (
        <p className={styles["empty"]}>
          In diesem Zeitraum wurde nichts gemeldet.
        </p>
      ) : (
        <>
          <p className={styles["lead"]}>
            {formatCount(resolved)} von {formatCount(total)} sind erledigt
            {median_hours !== undefined &&
              `, die Hälfte davon in höchstens ${formatSpan(median_hours)}`}
            .
            {automatic > 0 &&
              ` ${formatCount(automatic)} hat das Forum selbst gemeldet.`}
          </p>
          <Bars
            label="Gemeldete Inhalte"
            total={total}
            items={kinds.map((k) => ({
              id: k.name,
              name: reportedLabel(k.name),
              value: k.count,
            }))}
          />
        </>
      )}
      {data.warnings > 0 && (
        <p className={styles["note"]}>
          {data.warnings === 1
            ? "Eine Verwarnung wurde ausgesprochen."
            : `${formatCount(data.warnings)} Verwarnungen wurden ausgesprochen.`}
        </p>
      )}
    </Panel>
  );
}

const PASS_COLUMNS: Column<StatisticsPass>[] = [
  { id: "name", label: "Zugang", cell: (p) => p.name },
  {
    id: "active",
    label: "Freigeschaltet",
    cell: (p) => <strong>{formatCount(p.active)}</strong>,
    sort: (p) => p.active,
  },
  {
    id: "waiting",
    label: "Wartet",
    cell: (p) => formatCount(p.waiting),
    sort: (p) => p.waiting,
  },
  {
    id: "approved",
    label: "Angenommen",
    cell: (p) => formatCount(p.approved),
    sort: (p) => p.approved,
    minor: true,
  },
  {
    id: "rejected",
    label: "Abgelehnt",
    cell: (p) => formatCount(p.rejected),
    sort: (p) => p.rejected,
    minor: true,
  },
  {
    id: "hours",
    label: "Antwort nach",
    cell: (p) =>
      p.median_hours === undefined ? "–" : formatSpan(p.median_hours),
    sort: (p) => p.median_hours ?? -1,
    minor: true,
  },
];

function Passes({ passes }: { passes: StatisticsPass[] }) {
  return (
    <Panel title="Zugänge">
      <DataTable
        label="Zugänge"
        rows={passes}
        rowKey={(p) => p.name}
        columns={PASS_COLUMNS}
        empty="Es gibt keine Zugänge."
      />
      {passes.length > 0 && (
        <p className={styles["note"]}>
          Freigeschaltet und wartend zeigen den Stand von jetzt, der Rest den
          Zeitraum.
        </p>
      )}
    </Panel>
  );
}

const TEAM_COLUMNS: Column<StatisticsHelper>[] = [
  {
    id: "name",
    label: "Name",
    cell: (h) => (
      <SubjectName kind="member" subjectKey={h.key} known={!!h.name}>
        {h.name || "Gelöschtes Konto"}
      </SubjectName>
    ),
  },
  {
    id: "actions",
    label: "Aktionen",
    cell: (h) => <strong>{formatCount(h.actions)}</strong>,
    sort: (h) => h.actions,
  },
  {
    id: "reports",
    label: "Meldungen erledigt",
    cell: (h) => formatCount(h.reports),
    sort: (h) => h.reports,
  },
];

function Team({ team }: { team: StatisticsHelper[] }) {
  return (
    <Panel title="Wer kümmert sich?">
      <DataTable
        label="Moderation nach Person"
        rows={team}
        rowKey={(h) => h.key}
        columns={TEAM_COLUMNS}
        empty="In diesem Zeitraum musste niemand eingreifen."
      />
    </Panel>
  );
}

const FEEDBACK: Record<string, string> = {
  bug: "Fehler",
  suggestion: "Wünsche",
  other: "Sonstiges",
};

function status(id: string, label: string): Column<StatisticsFeedback> {
  return {
    id,
    label,
    cell: (f) => formatCount(f.statuses[id] ?? 0),
    sort: (f) => f.statuses[id] ?? 0,
    minor: id === "planned" || id === "declined",
  };
}

const FEEDBACK_COLUMNS: Column<StatisticsFeedback>[] = [
  {
    id: "category",
    label: "Art",
    cell: (f) => FEEDBACK[f.category] ?? f.category,
  },
  {
    id: "total",
    label: "Eingegangen",
    cell: (f) => <strong>{formatCount(f.total)}</strong>,
    sort: (f) => f.total,
  },
  status("open", "Offen"),
  status("planned", "Geplant"),
  status("resolved", "Erledigt"),
  status("declined", "Abgelehnt"),
];

function Feedback({ rows }: { rows: StatisticsFeedback[] }) {
  return (
    <Panel title="Feedback">
      <DataTable
        label="Feedback"
        rows={rows}
        rowKey={(f) => f.category}
        columns={FEEDBACK_COLUMNS}
        empty="In diesem Zeitraum kam kein Feedback."
      />
    </Panel>
  );
}
