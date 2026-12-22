"use client";

import { useState } from "react";

import {
  useAdminStatisticsPages,
  useAdminStatisticsReport,
  useAdminStatisticsSearches,
} from "@/api/openapi-client/admin";
import {
  StatisticsPage,
  StatisticsPageKind,
  StatisticsSearchTerm,
} from "@/api/openapi-schema";

import styles from "./center.module.css";

import { BreakdownPanel, breakdownsOf } from "./Breakdowns";
import { ChangeMark } from "./ChangeMark";
import { Column, DataTable } from "./DataTable";
import { FilterBar } from "./FilterBar";
import { LoadState, Panel, Views } from "./Panel";
import { SubjectName } from "./SubjectName";
import { WeekMap } from "./WeekMap";
import { formatCount, formatDuration, formatValue } from "./format";
import { keyLabel } from "./labels";
import { changeBetween } from "./measures";
import { formatDay } from "./range";
import type { Filters } from "./useFilters";

const HOURS = {
  page_view: "Seitenaufrufe",
  visit: "Besuche",
  search: "Suchen",
  file_preview: "Dateivorschauen",
};

export function UsageSection({ filters }: { filters: Filters }) {
  const [hours, setHours] = useState<keyof typeof HOURS>("page_view");
  const { from, to } = filters.params;
  const { data, error, isLoading, mutate } = useAdminStatisticsReport({
    from,
    to,
    breakdown: breakdownsOf("devices", "sources", "paths"),
    heatmap: hours,
  });

  return (
    <>
      <FilterBar
        filters={filters}
        from={data?.from}
        busy={isLoading}
        choices={["compare"]}
      />
      {!data ? (
        <LoadState error={error} onRetry={() => mutate()} />
      ) : (
        <div className={styles["body"]}>
          <PagesPanel filters={filters} />
          <div className={styles["panels"]}>
            <div className={styles["stack"]}>
              <SearchPanel from={from} to={to} />
              <WeekMap
                label={HOURS[hours]}
                cells={data.heatmap}
                action={
                  <Views options={HOURS} value={hours} onChange={setHours} />
                }
              />
            </div>
            <div className={styles["stack"]}>
              <BreakdownPanel name="devices" breakdowns={data.breakdowns} />
              <BreakdownPanel name="sources" breakdowns={data.breakdowns} />
              <BreakdownPanel name="paths" breakdowns={data.breakdowns} />
            </div>
          </div>
        </div>
      )}
    </>
  );
}

const PAGE_KINDS: Record<StatisticsPageKind, string> = {
  route: "Bereiche",
  thread: "Themen",
  node: "Wiki",
  category: "Kategorien",
  tag: "Tags",
  listing: "Inserate",
};

function PagesPanel({ filters }: { filters: Filters }) {
  const [kind, setKind] = useState<StatisticsPageKind>("route");
  const { from, to, compare } = filters.params;
  const { data, error } = useAdminStatisticsPages({ kind, from, to, compare });
  const shown = data?.kind ?? kind;
  const compared = data?.pages.some((p) => p.previous_views !== undefined);

  const columns: Column<StatisticsPage>[] = [
    {
      id: "name",
      label: "Seite",
      cell: (p) => (
        <SubjectName
          kind={shown}
          subjectKey={p.key}
          known={!!p.label}
          path={p.path}
        >
          {p.label ?? keyLabel(shown, p.key)}
        </SubjectName>
      ),
    },
    {
      id: "views",
      label: "Aufrufe",
      cell: (p) => <strong>{formatCount(p.views)}</strong>,
      sort: (p) => p.views,
    },
    ...(compared
      ? [
          {
            id: "change",
            label: "Veränderung",
            cell: (p: StatisticsPage) => (
              <ChangeMark
                change={changeBetween(p.views, p.previous_views, true)}
              />
            ),
            minor: true,
          },
        ]
      : []),
    ...(shown === "route"
      ? [
          {
            id: "exits",
            label: "Hier gegangen",
            cell: (p: StatisticsPage) => formatCount(p.exits),
            sort: (p: StatisticsPage) => p.exits,
            minor: true,
          },
        ]
      : [
          {
            id: "readers",
            label: "Lesende",
            cell: (p: StatisticsPage) => formatCount(p.readers),
            sort: (p: StatisticsPage) => p.readers,
            minor: true,
          },
        ]),
    {
      id: "time",
      label: "Zeit pro Aufruf",
      cell: (p) => (p.seconds > 0 ? formatDuration(p.seconds) : "–"),
      sort: (p) => p.seconds,
    },
  ];

  return (
    <Panel
      title="Beliebte Seiten"
      action={<Views options={PAGE_KINDS} value={kind} onChange={setKind} />}
    >
      {error && !data ? (
        <p className={styles["empty"]} role="alert">
          Die Seiten konnten nicht geladen werden.
        </p>
      ) : (
        <DataTable
          key={shown}
          label={PAGE_KINDS[shown]}
          rows={data?.pages ?? []}
          rowKey={(p) => p.key}
          columns={columns}
          empty={
            data ? "In diesem Zeitraum wurde davon nichts geöffnet." : "Lädt …"
          }
        />
      )}
      {shown !== "route" && (data?.pages.length ?? 0) > 0 && (
        <p className={styles["note"]}>
          Lesende sind angemeldete Mitglieder, jedes zählt einmal pro Tag.
        </p>
      )}
    </Panel>
  );
}

const SEARCH_VIEWS = {
  terms: "Häufig gesucht",
  unanswered: "Ohne Treffer",
  missing: "Tote Adressen",
};

const TERM_COLUMN: Column<StatisticsSearchTerm> = {
  id: "term",
  label: "Suchbegriff",
  cell: (t) => t.term,
};

const SEARCH_COLUMNS: Column<StatisticsSearchTerm>[] = [
  TERM_COLUMN,
  {
    id: "count",
    label: "Suchen",
    cell: (t) => <strong>{formatCount(t.count)}</strong>,
    sort: (t) => t.count,
  },
  {
    id: "results",
    label: "Treffer im Schnitt",
    cell: (t) => formatValue(t.results, "average"),
    sort: (t) => t.results,
  },
];

const UNANSWERED_COLUMNS: Column<StatisticsSearchTerm>[] = [
  TERM_COLUMN,
  {
    id: "empty",
    label: "Ohne Treffer",
    cell: (t) => <strong>{formatCount(t.empty)}</strong>,
    sort: (t) => t.empty,
  },
  {
    id: "last",
    label: "Zuletzt",
    cell: (t) => formatDay(t.last_day),
  },
];

function SearchPanel({ from, to }: { from?: string; to?: string }) {
  const [view, setView] = useState<keyof typeof SEARCH_VIEWS>("terms");
  const { data, error } = useAdminStatisticsSearches({ from, to });

  return (
    <Panel
      title="Was wird gesucht?"
      action={<Views options={SEARCH_VIEWS} value={view} onChange={setView} />}
    >
      {!data ? (
        <p className={styles["empty"]} role={error ? "alert" : "status"}>
          {error ? "Die Suchen konnten nicht geladen werden." : "Lädt …"}
        </p>
      ) : view === "missing" ? (
        <DataTable
          key={view}
          label={SEARCH_VIEWS[view]}
          rows={data.missing_pages}
          rowKey={(p) => p.path}
          columns={[
            { id: "path", label: "Adresse", cell: (p) => p.path },
            {
              id: "count",
              label: "Aufrufe",
              cell: (p) => <strong>{formatCount(p.count)}</strong>,
            },
            {
              id: "last",
              label: "Zuletzt",
              cell: (p) => formatDay(p.last_day),
            },
          ]}
          empty="In diesem Zeitraum ist niemand auf einer fehlenden Seite gelandet."
        />
      ) : (
        <DataTable
          key={view}
          label={SEARCH_VIEWS[view]}
          rows={data[view]}
          rowKey={(t) => t.term}
          columns={view === "terms" ? SEARCH_COLUMNS : UNANSWERED_COLUMNS}
          empty={
            view === "terms"
              ? "In diesem Zeitraum wurde nichts gesucht."
              : "In diesem Zeitraum hat jede Suche etwas gefunden."
          }
        />
      )}
      {data?.since && (!from || from < data.since) && (
        <p className={styles["note"]}>
          Einzelne Suchbegriffe sind ab {formatDay(data.since)} gespeichert.
        </p>
      )}
    </Panel>
  );
}
