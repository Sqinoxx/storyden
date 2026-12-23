"use client";

import { useState } from "react";

import {
  useAdminStatisticsMembers,
  useAdminStatisticsReport,
} from "@/api/openapi-client/admin";
import type {
  StatisticsMembers,
  StatisticsMissedMember,
  StatisticsSemesterActivity,
} from "@/api/openapi-schema";

import styles from "./center.module.css";

import { Bars } from "./Bars";
import { CohortMap } from "./CohortMap";
import { Column, DataTable } from "./DataTable";
import { FilterBar } from "./FilterBar";
import { LoadState, Panel } from "./Panel";
import { Recorder } from "./Recorder";
import { SubjectName } from "./SubjectName";
import { formatCount, formatDate, formatShare, formatSpan } from "./format";
import { semesterLabel, semesterOrder } from "./labels";
import { indexMetrics, metricsOf, readMeasures } from "./measures";
import { formatDay } from "./range";
import type { Filters } from "./useFilters";

const CHANNELS = [
  "active_members",
  "active",
  "active_time",
  "signup",
  "contributor",
  "members",
];

export function MembersSection({ filters }: { filters: Filters }) {
  const { from, to, compare, step } = filters.params;
  const [selectedID, setSelectedID] = useState(CHANNELS[0]!);
  const report = useAdminStatisticsReport({
    from,
    to,
    compare,
    step,
    metric: metricsOf(CHANNELS),
  });
  const members = useAdminStatisticsMembers({ from, to });
  const readings = readMeasures(CHANNELS, indexMetrics(report.data));

  return (
    <>
      <FilterBar
        filters={filters}
        from={members.data?.from}
        busy={report.isLoading || members.isLoading}
        choices={["compare", "step"]}
      />
      {!report.data || !members.data ? (
        <LoadState
          error={report.error ?? members.error}
          onRetry={() => {
            void report.mutate();
            void members.mutate();
          }}
        />
      ) : (
        <div className={styles["body"]}>
          <Recorder
            report={report.data}
            channels={readings}
            selected={readings.find((r) => r.measure.id === selectedID)!}
            onSelect={setSelectedID}
            onZoom={filters.zoomTo}
          />
          <div className={styles["panels"]}>
            <div className={styles["stack"]}>
              <CohortMap cohorts={members.data.cohorts} />
              {members.data.missed && <Missed rows={members.data.missed} />}
            </div>
            <div className={styles["stack"]}>
              <Arrival members={members.data} />
              <LastSigns members={members.data} />
              <Semesters rows={members.data.semesters} />
            </div>
          </div>
        </div>
      )}
    </>
  );
}

function Arrival({ members }: { members: StatisticsMembers }) {
  const { joined, returned, wrote, regular, median_hours } = members.path;

  return (
    <Panel title="Wie kommen Neue an?">
      {joined === 0 ? (
        <p className={styles["empty"]}>
          In diesem Zeitraum ist niemand beigetreten.
        </p>
      ) : (
        <>
          <Bars
            label="Was aus neuen Mitgliedern wurde"
            total={joined}
            items={[
              { id: "joined", name: "Beigetreten", value: joined },
              ...(returned === undefined
                ? []
                : [
                    {
                      id: "returned",
                      name: "An einem späteren Tag wieder da",
                      value: returned,
                    },
                  ]),
              { id: "wrote", name: "Etwas geschrieben", value: wrote },
              {
                id: "regular",
                name: "Mindestens fünf Beiträge",
                value: regular,
              },
            ]}
          />
          <p className={styles["note"]}>
            {median_hours !== undefined &&
              `Die Hälfte derer, die schreiben, tut das innerhalb von ${formatSpan(median_hours)}. `}
            Zählt nur Mitglieder aus diesem Zeitraum. Wer gerade erst
            dazugekommen ist, hatte noch wenig Gelegenheit.
          </p>
        </>
      )}
    </Panel>
  );
}

function LastSigns({ members }: { members: StatisticsMembers }) {
  const { week, month, quarter, longer, unknown } = members.last_signs;

  return (
    <Panel title="Wann zuletzt da?">
      <Bars
        label="Mitglieder nach letztem Lebenszeichen"
        total={week + month + quarter + longer + unknown}
        items={[
          { id: "week", name: "In den letzten 7 Tagen", value: week },
          { id: "month", name: "Vor 1 bis 4 Wochen", value: month },
          { id: "quarter", name: "Vor 1 bis 3 Monaten", value: quarter },
          { id: "longer", name: "Länger her", value: longer },
          { id: "unknown", name: "Nicht bekannt", value: unknown },
        ]}
      />
      <p className={styles["note"]}>
        Stand heute, unabhängig vom Zeitraum.{" "}
        {members.since
          ? `Vor dem ${formatDay(members.since)} zählen nur Anmeldungen und Beiträge.`
          : "Bisher zählen nur Anmeldungen und Beiträge."}
      </p>
    </Panel>
  );
}

const MISSED_COLUMNS: Column<StatisticsMissedMember>[] = [
  {
    id: "name",
    label: "Mitglied",
    cell: (m) => (
      <SubjectName kind="member" subjectKey={m.key} known>
        {m.name}
      </SubjectName>
    ),
  },
  {
    id: "posts",
    label: "Beiträge",
    cell: (m) => <strong>{formatCount(m.posts)}</strong>,
    sort: (m) => m.posts,
  },
  {
    id: "last",
    label: "Zuletzt da",
    cell: (m) => formatDate(m.last_at),
    sort: (m) => Date.parse(m.last_at),
  },
];

function Missed({ rows }: { rows: StatisticsMissedMember[] }) {
  return (
    <Panel
      title="Wer fehlt?"
      description="Mindestens drei Beiträge, aber seit 30 Tagen nicht mehr da"
    >
      <DataTable
        label="Mitglieder, die nicht mehr kommen"
        rows={rows}
        rowKey={(m) => m.key}
        columns={MISSED_COLUMNS}
        empty="Alle, die öfter schreiben, waren in den letzten 30 Tagen da."
      />
    </Panel>
  );
}

function share(part: number | undefined, total: number) {
  return part === undefined ? "–" : formatShare(part, total);
}

const SEMESTER_COLUMNS: Column<StatisticsSemesterActivity>[] = [
  { id: "name", label: "Semester", cell: (s) => semesterLabel(s.semester) },
  {
    id: "members",
    label: "Mitglieder",
    cell: (s) => <strong>{formatCount(s.members)}</strong>,
  },
  {
    id: "active",
    label: "Waren da",
    cell: (s) => share(s.active, s.members),
  },
  {
    id: "writers",
    label: "Schrieben",
    cell: (s) => share(s.writers, s.members),
  },
];

function Semesters({ rows }: { rows: StatisticsSemesterActivity[] }) {
  return (
    <Panel title="Welches Semester macht mit?">
      <DataTable
        label="Beteiligung nach Studiensemester"
        rows={[...rows].sort(
          (a, b) => semesterOrder(a.semester) - semesterOrder(b.semester),
        )}
        rowKey={(s) => s.semester}
        columns={SEMESTER_COLUMNS}
        empty="Es gibt noch keine Mitglieder."
      />
    </Panel>
  );
}
