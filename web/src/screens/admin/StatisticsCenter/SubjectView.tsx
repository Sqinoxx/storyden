"use client";

import { ArrowLeft, ExternalLink } from "lucide-react";
import { useState } from "react";

import { useAdminStatisticsSubject } from "@/api/openapi-client/admin";
import {
  StatisticsSubject,
  StatisticsSubjectLink,
  StatisticsSubjectList,
  StatisticsSubjectRef,
} from "@/api/openapi-schema";
import { getAssetURL, getCleanFilename } from "@/utils/asset";

import styles from "./center.module.css";

import { DataTable } from "./DataTable";
import { FilterBar } from "./FilterBar";
import { LoadState, Panel } from "./Panel";
import { Recorder } from "./Recorder";
import { SubjectName } from "./SubjectName";
import { formatCount, formatDate, formatValue } from "./format";
import { fileTypeLabel, semesterLabel } from "./labels";
import { indexMetrics, readMeasure } from "./measures";
import {
  CREATED_LABEL,
  FACTS,
  KIND_LABEL,
  LAST_LABEL,
  LIST_LABEL,
  SUBJECT_MEASURES,
} from "./subjects";
import { Filters, useSubjectLink } from "./useFilters";

export function linkName(link: StatisticsSubjectLink) {
  return link.kind === "asset" ? getCleanFilename(link.name) : link.name;
}

export function SubjectView({
  subject,
  filters,
}: {
  subject: StatisticsSubjectRef;
  filters: Filters;
}) {
  const { close } = useSubjectLink();
  const { from, to, compare, step } = filters.params;
  const { data, error, isLoading, mutate } = useAdminStatisticsSubject({
    ...subject,
    from,
    to,
    compare,
    step,
  });
  return (
    <div className={styles["body"]}>
      <button type="button" className={styles["back"]} onClick={close}>
        <ArrowLeft size={18} aria-hidden />
        Zurück zur Statistik
      </button>
      <FilterBar
        filters={filters}
        from={data?.report.from}
        busy={isLoading}
        choices={["compare", "step"]}
      />
      {error && !data ? (
        <div className={styles["failed"]} role="alert">
          <p>
            Dazu gibt es keine Statistik. Vielleicht wurde der Inhalt gelöscht
            oder du darfst ihn nicht sehen.
          </p>
          <button
            type="button"
            className={styles["primary"]}
            onClick={() => mutate()}
          >
            Erneut versuchen
          </button>
        </div>
      ) : !data ? (
        <LoadState error={undefined} onRetry={() => mutate()} />
      ) : (
        <Details data={data} onZoom={filters.zoomTo} />
      )}
    </div>
  );
}

function Details({
  data,
  onZoom,
}: {
  data: StatisticsSubject;
  onZoom: Filters["zoomTo"];
}) {
  const { kind } = data.subject;
  const [selectedID, setSelectedID] = useState<string>();
  const metrics = indexMetrics(data.report);
  const readings = SUBJECT_MEASURES[kind].map((m) => readMeasure(m, metrics));
  const selected =
    readings.find((r) => r.measure.id === selectedID) ?? readings[0]!;
  const lists = data.lists.filter((l) => l.items.length > 0);

  return (
    <>
      <header className={styles["subject"]}>
        <p>
          {KIND_LABEL[kind]}
          {data.type && `, ${fileTypeLabel(data.type)}`}
          {data.semester &&
            data.semester !== "unknown" &&
            `, ${semesterLabel(data.semester)}`}
        </p>
        <h2>{linkName(data.subject)}</h2>
        <a
          href={
            kind === "asset"
              ? getAssetURL(data.subject.path)
              : data.subject.path
          }
          target="_blank"
          rel="noreferrer"
        >
          Im Forum öffnen
          <ExternalLink size={14} aria-hidden />
        </a>
      </header>

      <dl className={styles["facts"]}>
        {FACTS[kind].map((f) => (
          <div key={f.id}>
            <dt>{f.label}</dt>
            <dd>{formatValue(data.facts[f.id], f.unit ?? "count")}</dd>
          </div>
        ))}
        <div>
          <dt>{CREATED_LABEL[kind]}</dt>
          <dd>{formatDate(data.created_at)}</dd>
        </div>
        {data.last_at && LAST_LABEL[kind] && (
          <div>
            <dt>{LAST_LABEL[kind]}</dt>
            <dd>{formatDate(data.last_at)}</dd>
          </div>
        )}
        {data.author && (
          <div>
            <dt>Von</dt>
            <dd>{data.author.name}</dd>
          </div>
        )}
        {data.parent && (
          <div>
            <dt>Gehört zu</dt>
            <dd>
              <SubjectName
                kind={data.parent.kind}
                subjectKey={data.parent.key}
                known
              >
                {data.parent.name}
              </SubjectName>
            </dd>
          </div>
        )}
      </dl>

      <Recorder
        report={data.report}
        channels={readings}
        selected={selected}
        onSelect={setSelectedID}
        onZoom={onZoom}
      />

      {lists.length > 0 && (
        <div className={styles["panels"]} data-even>
          {lists.map((list) => (
            <LinkList key={list.name} list={list} />
          ))}
        </div>
      )}
      {kind === "member" && (
        <p className={styles["scope"]}>
          Welche Seiten, Dateien und Suchbegriffe zu diesem Mitglied gehören,
          speichert das Forum nicht.
        </p>
      )}
    </>
  );
}

function LinkList({ list }: { list: StatisticsSubjectList }) {
  const label = LIST_LABEL[list.name] ?? { title: list.name };

  return (
    <Panel title={label.title}>
      <DataTable
        label={label.title}
        rows={list.items}
        rowKey={(i) => `${i.subject.kind} ${i.subject.key}`}
        columns={[
          {
            id: "name",
            label: "Name",
            cell: (i) => (
              <SubjectName
                kind={i.subject.kind}
                subjectKey={i.subject.key}
                known
              >
                {linkName(i.subject)}
              </SubjectName>
            ),
          },
          label.count
            ? {
                id: "count",
                label: label.count,
                cell: (i) => <strong>{formatCount(i.count)}</strong>,
              }
            : {
                id: "kind",
                label: "Art",
                cell: (i) => KIND_LABEL[i.subject.kind],
              },
        ]}
        empty=""
      />
    </Panel>
  );
}
