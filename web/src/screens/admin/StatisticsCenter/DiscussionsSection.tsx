"use client";

import { useState } from "react";

import {
  useAdminStatisticsDiscussions,
  useAdminStatisticsReport,
} from "@/api/openapi-client/admin";
import type {
  StatisticsDiscussionThread,
  StatisticsDiscussions,
  StatisticsTopic,
} from "@/api/openapi-schema";

import styles from "./center.module.css";

import { ChangeMark } from "./ChangeMark";
import { Column, DataTable } from "./DataTable";
import { Facts } from "./Facts";
import { FilterBar } from "./FilterBar";
import { LoadState, Panel, Views } from "./Panel";
import { Recorder } from "./Recorder";
import { SubjectName } from "./SubjectName";
import { formatCount, formatDate, formatShare, formatSpan } from "./format";
import { keyLabel } from "./labels";
import {
  changeBetween,
  indexMetrics,
  metricsOf,
  readMeasures,
} from "./measures";
import type { Filters } from "./useFilters";

const CHANNELS = ["posts", "thread", "reply", "contributor", "reactions"];

export function DiscussionsSection({ filters }: { filters: Filters }) {
  const { from, to, compare, step } = filters.params;
  const [selectedID, setSelectedID] = useState(CHANNELS[0]!);
  const report = useAdminStatisticsReport({
    from,
    to,
    compare,
    step,
    metric: metricsOf(CHANNELS),
  });
  const discussions = useAdminStatisticsDiscussions({ from, to, compare });
  const readings = readMeasures(CHANNELS, indexMetrics(report.data));

  return (
    <>
      <FilterBar
        filters={filters}
        from={discussions.data?.from}
        busy={report.isLoading || discussions.isLoading}
        choices={["compare", "step"]}
      />
      {!report.data || !discussions.data ? (
        <LoadState
          error={report.error ?? discussions.error}
          onRetry={() => {
            void report.mutate();
            void discussions.mutate();
          }}
        />
      ) : (
        <div className={styles["body"]}>
          <Answers discussions={discussions.data} />
          <Recorder
            report={report.data}
            channels={readings}
            selected={readings.find((r) => r.measure.id === selectedID)!}
            onSelect={setSelectedID}
            onZoom={filters.zoomTo}
          />
          <div className={styles["panels"]}>
            <Threads discussions={discussions.data} />
            <Topics discussions={discussions.data} />
          </div>
        </div>
      )}
    </>
  );
}

function Answers({ discussions }: { discussions: StatisticsDiscussions }) {
  const { answers: now, previous_answers: before, authors } = discussions;

  return (
    <Facts
      items={[
        now.threads > 0 && {
          label: "Themen mit Antwort",
          value: formatShare(now.answered, now.threads) || "0 %",
          hint: before?.threads
            ? `vorher ${formatShare(before.answered, before.threads)}`
            : undefined,
        },
        now.median_hours !== undefined && {
          label: "Erste Antwort meist nach",
          value: formatSpan(now.median_hours),
          hint:
            before?.median_hours === undefined
              ? undefined
              : `vorher ${formatSpan(before.median_hours)}`,
        },
        now.threads > 0 && {
          label: "Antwort am selben Tag",
          value: formatShare(now.quick, now.threads),
          hint: before?.threads
            ? `vorher ${formatShare(before.quick, before.threads)}`
            : undefined,
        },
        { label: "Schreibende", value: formatCount(authors.authors) },
        {
          label: "Davon zum ersten Mal",
          value: formatCount(authors.first),
        },
        authors.top_share !== undefined && {
          label: "Vom aktivsten Zehntel",
          value: `${formatShare(authors.top_share, 1)} der Beiträge`,
        },
      ]}
    />
  );
}

const THREAD_VIEWS = {
  unanswered: "Ohne Antwort",
  popular: "Meistgelesen",
};

const TITLE: Column<StatisticsDiscussionThread> = {
  id: "title",
  label: "Thema",
  cell: (t) => (
    <SubjectName kind="thread" subjectKey={t.key} known path={t.path}>
      {t.title}
    </SubjectName>
  ),
};
const READ: Column<StatisticsDiscussionThread> = {
  id: "views",
  label: "Aufrufe",
  cell: (t) => <strong>{formatCount(t.views)}</strong>,
  sort: (t) => t.views,
};
const CREATED: Column<StatisticsDiscussionThread> = {
  id: "created",
  label: "Erstellt",
  cell: (t) => formatDate(t.created_at),
  sort: (t) => Date.parse(t.created_at),
};

const THREAD_COLUMNS: Record<
  keyof typeof THREAD_VIEWS,
  Column<StatisticsDiscussionThread>[]
> = {
  unanswered: [TITLE, READ, CREATED],
  popular: [
    TITLE,
    READ,
    {
      id: "replies",
      label: "Antworten",
      cell: (t) => formatCount(t.replies),
      sort: (t) => t.replies,
    },
    {
      id: "answer",
      label: "Erste nach",
      cell: (t) =>
        t.answer_hours === undefined ? "–" : formatSpan(t.answer_hours),
      sort: (t) => t.answer_hours ?? -1,
      minor: true,
    },
    { ...CREATED, minor: true },
  ],
};

function Threads({ discussions }: { discussions: StatisticsDiscussions }) {
  const [view, setView] = useState<keyof typeof THREAD_VIEWS>("unanswered");
  const { unanswered_count: open, views_since } = discussions;

  return (
    <Panel
      title="Themen"
      action={<Views options={THREAD_VIEWS} value={view} onChange={setView} />}
    >
      {view === "unanswered" && open > 0 && (
        <p className={styles["lead"]}>
          {open === 1
            ? "Auf ein neues Thema hat"
            : `Auf ${formatCount(open)} neue Themen hat`}{" "}
          noch niemand anderes geantwortet. Oben steht, was am meisten gelesen
          wird.
        </p>
      )}
      <DataTable
        key={view}
        label={THREAD_VIEWS[view]}
        rows={discussions[view]}
        rowKey={(t) => t.key}
        columns={THREAD_COLUMNS[view]}
        empty={
          view === "unanswered"
            ? "Jedes neue Thema hat eine Antwort bekommen."
            : views_since
              ? "In diesem Zeitraum wurde kein Thema geöffnet."
              : "Aufrufe werden erst seit Kurzem gezählt, noch gibt es keine."
        }
      />
    </Panel>
  );
}

const TOPIC_VIEWS = { categories: "Kategorien", tags: "Tags" };

const TOPIC_COLUMNS: Column<StatisticsTopic>[] = [
  {
    id: "posts",
    label: "Beiträge",
    cell: (t) => <strong>{formatCount(t.threads + t.replies)}</strong>,
    sort: (t) => t.threads + t.replies,
  },
  {
    id: "change",
    label: "Veränderung",
    cell: (t) => (
      <ChangeMark
        change={changeBetween(t.threads + t.replies, t.previous_posts, true)}
      />
    ),
    sort: (t) => t.threads + t.replies - (t.previous_posts ?? 0),
  },
  {
    id: "authors",
    label: "Schreibende",
    cell: (t) => formatCount(t.authors),
    sort: (t) => t.authors,
    minor: true,
  },
];

function Topics({ discussions }: { discussions: StatisticsDiscussions }) {
  const [view, setView] = useState<keyof typeof TOPIC_VIEWS>("categories");
  const isTag = view === "tags";

  return (
    <Panel
      title="Was ist gefragt?"
      action={<Views options={TOPIC_VIEWS} value={view} onChange={setView} />}
    >
      <DataTable
        key={view}
        label={TOPIC_VIEWS[view]}
        rows={discussions[view]}
        rowKey={(t) => t.key}
        columns={[
          {
            id: "name",
            label: isTag ? "Tag" : "Kategorie",
            cell: (t) => (
              <SubjectName
                kind={isTag ? undefined : "category"}
                subjectKey={t.key}
                known={!!t.label}
                path={isTag ? `/tags/${encodeURIComponent(t.key)}` : t.path}
              >
                {t.label ?? keyLabel("category", t.key)}
              </SubjectName>
            ),
          },
          ...TOPIC_COLUMNS,
        ]}
        empty="In diesem Zeitraum wurde nichts geschrieben."
      />
    </Panel>
  );
}
