"use client";

import {
  useAdminStatisticsExams,
  useAdminStatisticsReport,
} from "@/api/openapi-client/admin";
import {
  StatisticsExamSurvey,
  StatisticsExams,
  StatisticsNamedCount,
} from "@/api/openapi-schema";

import styles from "./center.module.css";

import { Bars } from "./Bars";
import { Column, DataTable } from "./DataTable";
import { Facts } from "./Facts";
import { FilterBar } from "./FilterBar";
import { LoadState, Panel } from "./Panel";
import { Plot } from "./Recorder";
import { SubjectName } from "./SubjectName";
import {
  formatCount,
  formatDate,
  formatShare,
  formatSpan,
  formatValue,
} from "./format";
import { indexMetrics, readMeasures } from "./measures";
import type { Filters } from "./useFilters";

const METRIC = "exam_protocol";

export function ExamsSection({ filters }: { filters: Filters }) {
  const { from, to, compare, step } = filters.params;
  const report = useAdminStatisticsReport({
    from,
    to,
    compare,
    step,
    metric: [METRIC],
  });
  const { data, error, isLoading, mutate } = useAdminStatisticsExams({
    from,
    to,
  });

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
          <Overview exams={data} />
          <Plot
            report={report.data}
            reading={readMeasures([METRIC], indexMetrics(report.data))[0]!}
            attached={false}
          />
          <div className={styles["panels"]}>
            <div className={styles["stack"]}>
              <Surveys surveys={data.surveys} />
              <Answers exams={data} />
            </div>
            <div className={styles["stack"]}>
              {data.grades.length > 0 && (
                <Panel title="Noten">
                  <Bars
                    label="Noten"
                    total={sum(data.grades)}
                    items={bars(data.grades, (name) => `Note ${name}`)}
                  />
                </Panel>
              )}
              <Subjects exams={data} />
              {data.evaluated && (
                <Panel title="Was wird ausgefüllt?">
                  <Bars
                    label="Ausgefüllte Felder"
                    total={data.submitted}
                    items={bars(data.filled, trimLabel)}
                  />
                </Panel>
              )}
            </div>
          </div>
        </div>
      )}
    </>
  );
}

function sum(items: StatisticsNamedCount[]) {
  return items.reduce((total, i) => total + i.count, 0);
}

function trimLabel(label: string) {
  return label.replace(/:$/, "");
}

function bars(
  items: StatisticsNamedCount[],
  name: (name: string) => string = (n) => n,
) {
  return items.map((i) => ({
    id: i.name,
    name: name(i.name),
    value: i.count,
  }));
}

function Overview({ exams }: { exams: StatisticsExams }) {
  const open = exams.surveys.filter((s) => !s.closed_at);
  const participants = open.reduce((n, s) => n + s.participants, 0);
  const complete = open.reduce((n, s) => n + s.complete, 0);

  return (
    <Facts
      items={[
        { label: "Laufende Umfragen", value: formatCount(open.length) },
        participants > 0 && {
          label: "Davon alles abgegeben",
          value: `${formatCount(complete)} von ${formatCount(participants)}`,
        },
        exams.median_days !== undefined && {
          label: "Abgegeben nach",
          value: formatSpan(exams.median_days * 24),
        },
        exams.average_grade !== undefined && {
          label: "Durchschnittsnote",
          value: formatValue(exams.average_grade, "average"),
        },
      ]}
    />
  );
}

const SURVEY_COLUMNS: Column<StatisticsExamSurvey>[] = [
  {
    id: "title",
    label: "Umfrage",
    cell: (s) => (
      <SubjectName
        kind={undefined}
        subjectKey={s.id}
        known
        path={`/gedankenprotokolle/${s.id}`}
      >
        {s.title}
      </SubjectName>
    ),
  },
  {
    id: "complete",
    label: "Alles abgegeben",
    cell: (s) => (
      <strong>
        {formatCount(s.complete)} von {formatCount(s.participants)}
      </strong>
    ),
    sort: (s) => s.complete,
  },
  {
    id: "share",
    label: "Anteil",
    cell: (s) => formatShare(s.complete, s.participants) || "–",
    sort: (s) => (s.participants ? s.complete / s.participants : -1),
    minor: true,
  },
  {
    id: "created",
    label: "Gestartet",
    cell: (s) => formatDate(s.created_at),
    sort: (s) => Date.parse(s.created_at),
    minor: true,
  },
  {
    id: "state",
    label: "Stand",
    cell: (s) => (s.closed_at ? "Geschlossen" : "Läuft"),
    minor: true,
  },
];

function Surveys({ surveys }: { surveys: StatisticsExamSurvey[] }) {
  return (
    <Panel title="Umfragen">
      <DataTable
        label="Umfragen"
        rows={surveys}
        rowKey={(s) => s.id}
        columns={SURVEY_COLUMNS}
        empty="Es gibt noch keine Umfrage, die du sehen darfst."
      />
    </Panel>
  );
}

function Subjects({ exams }: { exams: StatisticsExams }) {
  return (
    <Panel title="Zu welchen Fächern?">
      {exams.subjects.length === 0 ? (
        <p className={styles["empty"]}>
          In diesem Zeitraum wurde nichts eingereicht.
        </p>
      ) : (
        <Bars
          label="Protokolle pro Fach"
          total={exams.submitted}
          items={bars(exams.subjects, (n) => n || "Entferntes Fach")}
        />
      )}
    </Panel>
  );
}

function Answers({ exams }: { exams: StatisticsExams }) {
  return (
    <Panel title="Wie waren die Prüfungen?">
      {!exams.evaluated || exams.questions.length === 0 ? (
        <p className={styles["empty"]}>
          Die Antworten erscheinen ab fünf Protokollen im Zeitraum. So lässt
          sich nicht erkennen, wer was geschrieben hat.
        </p>
      ) : (
        <>
          <div className={styles["questions"]}>
            {exams.questions.map((q) => (
              <section key={q.id}>
                <h3>{trimLabel(q.label)}</h3>
                <Bars
                  label={trimLabel(q.label)}
                  total={q.answered}
                  items={bars(q.options)}
                />
              </section>
            ))}
          </div>
          <p className={styles["note"]}>
            Mehrere Antworten sind möglich, deshalb können es zusammen mehr als
            100 % sein.
          </p>
        </>
      )}
    </Panel>
  );
}
