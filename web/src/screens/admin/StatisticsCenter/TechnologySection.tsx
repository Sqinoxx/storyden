"use client";

import Link from "next/link";
import { useState } from "react";

import {
  useAdminStatisticsReport,
  useAdminStatisticsTechnology,
} from "@/api/openapi-client/admin";
import {
  StatisticsOpenError,
  StatisticsReportBreakdown,
  StatisticsRouteSpeed,
  StatisticsServerLoad,
  StatisticsServerPoint,
  StatisticsTechnology,
  StatisticsVital,
} from "@/api/openapi-schema";

import styles from "./center.module.css";

import { Split } from "./Bars";
import { BreakdownPanel, breakdownsOf } from "./Breakdowns";
import { Column, DataTable } from "./DataTable";
import { Facts } from "./Facts";
import { FilterBar } from "./FilterBar";
import { LoadState, Panel, Views } from "./Panel";
import { TrendChart } from "./TrendChart";
import {
  formatAgo,
  formatBytes,
  formatCount,
  formatMillis,
  formatPercent,
  formatShare,
  formatValue,
} from "./format";
import { featureLabel, routeLabel } from "./labels";
import {
  formatDay,
  formatPoint,
  formatPointTick,
  hourInBerlin,
  todayInBerlin,
} from "./range";
import type { Filters } from "./useFilters";

const BREAKDOWNS = [
  "ai:label",
  "ai_failed:label",
  "ai_busy:label",
  "push_sent:label",
  "push_failed:label",
  "email:label",
  ...breakdownsOf("logins"),
];

export function TechnologySection({ filters }: { filters: Filters }) {
  const { from, to } = filters.params;
  const report = useAdminStatisticsReport({ from, to, breakdown: BREAKDOWNS });
  const { data, error, isLoading, mutate } = useAdminStatisticsTechnology({
    from,
    to,
  });

  return (
    <>
      <FilterBar
        filters={filters}
        from={data?.from}
        busy={report.isLoading || isLoading}
        choices={[]}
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
          {data.server && <Server load={data.server} />}
          <div className={styles["panels"]}>
            <div className={styles["stack"]}>
              {data.server && <Errors load={data.server} />}
              <SlowRoutes rows={data.routes} />
              <Assistant breakdowns={report.data.breakdowns} />
            </div>
            <div className={styles["stack"]}>
              <Vitals data={data} from={from} />
              <Delivery breakdowns={report.data.breakdowns} />
              <BreakdownPanel
                name="logins"
                breakdowns={report.data.breakdowns}
              />
            </div>
          </div>
        </div>
      )}
    </>
  );
}

type Gauge = {
  label: string;
  hint: string;
  value: (p: StatisticsServerPoint) => number | undefined;
  peak?: (p: StatisticsServerPoint) => number | undefined;
  format: (value: number) => string;
  top?: number;
};

const GAUGES = {
  cpu: {
    label: "Prozessor",
    hint: "Wie stark der Prozessor ausgelastet war.",
    value: (p) => p.cpu,
    peak: (p) => p.cpu_max,
    format: formatPercent,
    top: 100,
  },
  memory: {
    label: "Arbeitsspeicher",
    hint: "Wie viel vom Arbeitsspeicher belegt war.",
    value: (p) => p.memory,
    peak: (p) => p.memory_max,
    format: formatPercent,
    top: 100,
  },
  temperature: {
    label: "Temperatur",
    hint: "Wie warm der Server wurde.",
    value: (p) => p.temperature,
    peak: (p) => p.temperature_max,
    format: (v) => `${formatCount(Math.round(v))} °C`,
  },
  requests: {
    label: "Anfragen",
    hint: "Wie viele Anfragen der Server beantwortet hat.",
    value: (p) => p.requests,
    format: formatCount,
  },
  latency: {
    label: "Antwortzeit",
    hint: "Wie lange der Server für eine Antwort brauchte.",
    value: (p) => p.latency,
    peak: (p) => p.latency_max,
    format: formatMillis,
  },
  database: {
    label: "Datenbank",
    hint: "Wie groß die Datenbank war.",
    value: (p) => p.db_bytes || undefined,
    format: formatBytes,
  },
} satisfies Record<string, Gauge>;

type GaugeName = keyof typeof GAUGES;

function Server({ load }: { load: StatisticsServerLoad }) {
  const [name, setName] = useState<GaugeName>("cpu");
  const { points, total, step } = load;
  const names = (Object.keys(GAUGES) as GaugeName[]).filter((id) =>
    points.some((p) => GAUGES[id].value(p) !== undefined),
  );
  const shown = names.includes(name) ? name : "cpu";
  const gauge: Gauge = GAUGES[shown];

  if (!total) {
    return (
      <Panel title="Server">
        <p className={styles["empty"]}>
          Für diesen Zeitraum gibt es keine Messwerte vom Server. Sie sammeln
          sich, seit die Erfassung läuft.
        </p>
      </Panel>
    );
  }

  const day = (at: string) => todayInBerlin(new Date(at));
  const hour = (at: string) =>
    step === "hour" ? hourInBerlin(new Date(at)) : undefined;

  return (
    <>
      <Facts
        items={[
          { label: "Anfragen", value: formatCount(total.requests) },
          {
            label: "Davon fehlgeschlagen",
            value: formatShare(total.errors, total.requests) || "0 %",
          },
          { label: "Antwortzeit", value: formatMillis(total.latency) },
          { label: "Höchste Last", value: formatPercent(total.cpu_max) },
          total.db_bytes > 0 && {
            label: "Datenbank",
            value: formatBytes(total.db_bytes),
          },
          !!load.db_growth_bytes &&
            load.db_growth_bytes > 0 && {
              label: "Gewachsen um",
              value: formatBytes(load.db_growth_bytes),
            },
        ]}
      />
      <section className={styles["plot"]}>
        <header className={styles["plotHead"]} data-wrap>
          <div>
            <h2>{gauge.label}</h2>
            <p>{gauge.hint}</p>
          </div>
          <Views
            options={
              Object.fromEntries(
                names.map((id) => [id, GAUGES[id].label]),
              ) as Record<GaugeName, string>
            }
            value={shown}
            onChange={setName}
          />
        </header>
        <TrendChart
          points={points.map((p) => ({
            id: p.at,
            value: gauge.value(p),
            peak: gauge.peak?.(p),
          }))}
          format={gauge.format}
          formatTick={(at) => formatPointTick(step, day(at), hour(at))}
          formatPoint={(at) => formatPoint(step, day(at), hour(at))}
          labels={
            gauge.peak ? { value: "Im Schnitt", peak: "Höchstwert" } : undefined
          }
          top={gauge.top}
        />
      </section>
    </>
  );
}

const ERROR_COLUMNS: Column<StatisticsOpenError>[] = [
  {
    id: "route",
    label: "Stelle",
    cell: (e) => `${e.method} ${e.route}`,
  },
  {
    id: "count",
    label: "Wie oft",
    cell: (e) => <strong>{formatCount(e.count)}</strong>,
    sort: (e) => e.count,
  },
  {
    id: "kind",
    label: "Art",
    cell: (e) => (e.panic ? "Absturz" : e.status),
    minor: true,
  },
  {
    id: "last",
    label: "Zuletzt",
    cell: (e) => formatAgo(e.last_seen_at, Date.now()),
    sort: (e) => Date.parse(e.last_seen_at),
  },
];

function Errors({ load }: { load: StatisticsServerLoad }) {
  return (
    <Panel
      title="Offene Serverfehler"
      action={
        load.error_count > 0 && (
          <Link className={styles["more"]} href="/admin?tab=errors">
            Fehler bearbeiten
          </Link>
        )
      }
    >
      <DataTable
        label="Offene Serverfehler"
        rows={load.errors}
        rowKey={(e) => e.id}
        columns={ERROR_COLUMNS}
        empty="Es gibt keine offenen Fehler."
      />
    </Panel>
  );
}

const ROUTE_COLUMNS: Column<StatisticsRouteSpeed>[] = [
  { id: "route", label: "Bereich", cell: (r) => routeLabel(r.route) },
  {
    id: "slow",
    label: "Langsam geladen",
    cell: (r) => <strong>{formatCount(r.loads - r.fast)}</strong>,
    sort: (r) => r.loads - r.fast,
  },
  {
    id: "fast",
    label: "Schnell",
    cell: (r) => formatShare(r.fast, r.loads) || "0 %",
    sort: (r) => -r.fast / r.loads,
  },
  {
    id: "loads",
    label: "Gemessen",
    cell: (r) => formatCount(r.loads),
    sort: (r) => r.loads,
    minor: true,
  },
];

function SlowRoutes({ rows }: { rows: StatisticsRouteSpeed[] }) {
  return (
    <Panel title="Wo hakt es?">
      <DataTable
        label="Ladezeit nach Bereich"
        rows={rows}
        rowKey={(r) => r.route}
        columns={ROUTE_COLUMNS}
        empty="In diesem Zeitraum wurden noch zu wenige Seiten gemessen."
      />
      {rows.length > 0 && (
        <p className={styles["note"]}>
          Schnell heißt: Der größte Teil der Seite war nach höchstens 2,5
          Sekunden zu sehen.
        </p>
      )}
    </Panel>
  );
}

const VITALS: Record<string, { label: string; format: (v: number) => string }> =
  {
    LCP: { label: "Inhalt ist zu sehen", format: formatMillis },
    INP: { label: "Reaktion auf Tippen", format: formatMillis },
    CLS: {
      label: "Verrutschen beim Laden",
      format: (v) => v.toLocaleString("de-DE", { maximumFractionDigits: 2 }),
    },
    FCP: { label: "Erstes Lebenszeichen", format: formatMillis },
    TTFB: { label: "Erste Antwort vom Server", format: formatMillis },
  };

function Vitals({
  data,
  from,
}: {
  data: StatisticsTechnology;
  from: string | undefined;
}) {
  return (
    <Panel title="Wie schnell ist das Forum?">
      {data.vitals.length === 0 ? (
        <p className={styles["empty"]}>
          In diesem Zeitraum wurden keine Ladezeiten gemessen.
        </p>
      ) : (
        <ul className={styles["vitals"]}>
          {data.vitals.map((v) => (
            <VitalRow key={v.name} vital={v} />
          ))}
        </ul>
      )}
      {data.since && (!from || from < data.since) && (
        <p className={styles["note"]}>
          Gemessen wird seit {formatDay(data.since)} auf den Geräten der
          Besucher.
        </p>
      )}
    </Panel>
  );
}

function VitalRow({ vital: v }: { vital: StatisticsVital }) {
  const { label, format } = VITALS[v.name] ?? {
    label: v.name,
    format: formatMillis,
  };
  return (
    <li>
      <p>
        <span>{label}</span>
        <strong>{format(v.average)}</strong>
      </p>
      <Split
        parts={[
          { tone: "good", label: "Gut", value: v.good },
          { tone: "medium", label: "Mittel", value: v.medium },
          { tone: "poor", label: "Schlecht", value: v.poor },
        ]}
      />
    </li>
  );
}

function pick(breakdowns: StatisticsReportBreakdown[], metric: string) {
  return breakdowns.find((b) => b.metric === metric && b.dimension === "label");
}

type Feature = {
  key: string;
  count: number;
  seconds: number;
  failed: number;
};

const FEATURE_COLUMNS: Column<Feature>[] = [
  { id: "name", label: "Funktion", cell: (f) => featureLabel(f.key) },
  {
    id: "count",
    label: "Beantwortet",
    cell: (f) => <strong>{formatCount(f.count)}</strong>,
    sort: (f) => f.count,
  },
  {
    id: "time",
    label: "Dauer",
    cell: (f) => (f.count ? formatValue(f.seconds, "duration") : "–"),
    sort: (f) => f.seconds,
  },
  {
    id: "failed",
    label: "Gescheitert",
    cell: (f) => formatCount(f.failed),
    sort: (f) => f.failed,
    minor: true,
  },
];

function Assistant({
  breakdowns,
}: {
  breakdowns: StatisticsReportBreakdown[];
}) {
  const rows = new Map<string, Feature>();
  const row = (key: string) => {
    const known = rows.get(key) ?? { key, count: 0, seconds: 0, failed: 0 };
    rows.set(key, known);
    return known;
  };
  for (const i of pick(breakdowns, "ai")?.items ?? []) {
    row(i.key).count = i.count;
    row(i.key).seconds = i.count ? i.sum / i.count / 1000 : 0;
  }
  for (const metric of ["ai_failed", "ai_busy"]) {
    for (const i of pick(breakdowns, metric)?.items ?? []) {
      row(i.key).failed += i.count;
    }
  }

  return (
    <Panel title="Künstliche Intelligenz">
      <DataTable
        label="KI nach Funktion"
        rows={[...rows.values()].sort((a, b) => b.count - a.count)}
        rowKey={(f) => f.key}
        columns={FEATURE_COLUMNS}
        empty="In diesem Zeitraum wurde die KI nicht benutzt."
      />
    </Panel>
  );
}

function Delivery({ breakdowns }: { breakdowns: StatisticsReportBreakdown[] }) {
  const pushSent = pick(breakdowns, "push_sent")?.total ?? 0;
  const pushFailed = pick(breakdowns, "push_failed")?.total ?? 0;
  const emails = pick(breakdowns, "email");
  const email = (key: string) =>
    emails?.items.find((i) => i.key === key)?.count ?? 0;
  const waiting = email("pending") + email("processing");

  const rows = [
    { label: "Push-Nachrichten", good: pushSent, medium: 0, poor: pushFailed },
    {
      label: "E-Mails",
      good: email("sent"),
      medium: waiting,
      poor: email("failed"),
    },
  ].filter((r) => r.good + r.medium + r.poor > 0);

  return (
    <Panel title="Kommt alles an?">
      {rows.length === 0 ? (
        <p className={styles["empty"]}>
          In diesem Zeitraum wurde nichts verschickt.
        </p>
      ) : (
        <ul className={styles["vitals"]}>
          {rows.map((r) => (
            <li key={r.label}>
              <p>
                <span>{r.label}</span>
                <strong>{formatCount(r.good + r.medium + r.poor)}</strong>
              </p>
              <Split
                parts={[
                  { tone: "good", label: "Zugestellt", value: r.good },
                  ...(r.medium > 0
                    ? [
                        {
                          tone: "medium" as const,
                          label: "Wartet",
                          value: r.medium,
                        },
                      ]
                    : []),
                  { tone: "poor", label: "Gescheitert", value: r.poor },
                ]}
              />
            </li>
          ))}
        </ul>
      )}
    </Panel>
  );
}
