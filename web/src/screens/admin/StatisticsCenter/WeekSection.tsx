"use client";

import { ChevronLeft, ChevronRight } from "lucide-react";
import { ReactNode } from "react";

import { useAdminStatisticsWeek } from "@/api/openapi-client/admin";
import type {
  StatisticsWeek,
  StatisticsWeekFigure,
} from "@/api/openapi-schema";

import styles from "./center.module.css";

import { AlertStatus } from "./AlertPanel";
import { Bars } from "./Bars";
import { ChangeMark } from "./ChangeMark";
import { DataTable } from "./DataTable";
import { GoalStatus } from "./GoalPanel";
import { LoadState, Panel } from "./Panel";
import { SubjectName } from "./SubjectName";
import { Trace } from "./Trace";
import { formatPercent, formatValue } from "./format";
import { findMeasure } from "./measures";
import { addDays, formatRange } from "./range";
import type { Filters } from "./useFilters";
import { movers, weekChange } from "./watch";

export function WeekSection({ filters }: { filters: Filters }) {
  const { today, week: day } = filters;
  const { data, error, mutate, isValidating } = useAdminStatisticsWeek(
    { day },
    { swr: { keepPreviousData: true } },
  );
  if (!data) return <LoadState error={error} onRetry={() => mutate()} />;

  const stale = isValidating && !!day && data.from !== day;
  const next = addDays(data.from, 7);

  return (
    <>
      <div className={styles["filters"]} aria-busy={stale}>
        <div className={styles["period"]}>
          <button
            type="button"
            className={styles["arrow"]}
            onClick={() => filters.setWeek(addDays(data.from, -7))}
            aria-label="Eine Woche zurück"
          >
            <ChevronLeft size={18} />
          </button>
          <p className={styles["weekName"]} aria-live="polite">
            <strong>{formatRange(data.from, data.to)}</strong>
            {!data.finished && <span>läuft noch</span>}
          </p>
          <button
            type="button"
            className={styles["arrow"]}
            disabled={next > today}
            onClick={() => filters.setWeek(next)}
            aria-label="Eine Woche weiter"
          >
            <ChevronRight size={18} />
          </button>
        </div>
      </div>
      <div className={styles["body"]} data-stale={stale || undefined}>
        <Report week={data} filters={filters} />
      </div>
    </>
  );
}

function Report({ week, filters }: { week: StatisticsWeek; filters: Filters }) {
  if (week.figures.length === 0) {
    return (
      <p className={styles["empty"]}>
        Aus dieser Woche sind keine Zahlen bekannt.
      </p>
    );
  }

  const range = { from: week.from, to: week.to };

  return (
    <div className={styles["panels"]}>
      <div className={styles["stack"]}>
        <Panel title="Zahlen der Woche">
          <Summary week={week} />
          <DataTable
            label="Zahlen der Woche"
            rows={week.figures}
            rowKey={(f) => f.measure}
            empty=""
            columns={[
              {
                id: "name",
                label: "Kennzahl",
                cell: (f) => (
                  <button
                    type="button"
                    className={styles["subjectName"]}
                    title="Verlauf in der Übersicht zeigen"
                    onClick={() => filters.openMeasure(f.measure, range)}
                  >
                    {findMeasure(f.measure).label}
                  </button>
                ),
              },
              {
                id: "best",
                label: "",
                minor: true,
                cell: (f) =>
                  f.best && (
                    <span className={styles["record"]}>
                      Höchststand seit{" "}
                      {f.points.filter((p) => p.value !== undefined).length}{" "}
                      Wochen
                    </span>
                  ),
              },
              {
                id: "trace",
                label: "Verlauf",
                minor: true,
                cell: (f) => (
                  <Trace
                    points={f.points.map((p) => ({
                      date: p.date,
                      current: p.value,
                    }))}
                  />
                ),
              },
              {
                id: "value",
                label: "Diese Woche",
                cell: (f) => (
                  <strong>
                    {formatValue(f.value, findMeasure(f.measure).unit)}
                  </strong>
                ),
              },
              ...(week.finished
                ? [
                    {
                      id: "change",
                      label: "Zur Vorwoche",
                      cell: (f: StatisticsWeekFigure) => (
                        <ChangeMark change={weekChange(f)} />
                      ),
                    },
                  ]
                : []),
            ]}
          />
        </Panel>
        {week.goals.length > 0 && (
          <Panel
            title="Ziele"
            description={week.finished ? "Stand am Ende der Woche" : undefined}
          >
            <ul className={styles["goals"]}>
              {week.goals.map((g) => (
                <li key={g.id}>
                  <GoalStatus goal={g} />
                </li>
              ))}
            </ul>
          </Panel>
        )}
      </div>
      <div className={styles["stack"]}>
        {week.alerts.length > 0 && (
          <Panel title="Warnungen in dieser Woche">
            <ul className={styles["alerts"]}>
              {week.alerts.map((a) => (
                <li key={a.id}>
                  <AlertStatus alert={a} />
                </li>
              ))}
            </ul>
          </Panel>
        )}
        <Panel title="Meistgelesen">
          {week.read.length === 0 ? (
            <p className={styles["empty"]}>
              Für diese Woche ist nicht bekannt, welche Themen gelesen wurden.
            </p>
          ) : (
            <Bars
              label="Meistgelesene Themen nach Aufrufen"
              items={week.read.map((r) => ({
                id: r.key,
                value: r.count,
                name: (
                  <SubjectName
                    kind="thread"
                    subjectKey={r.key}
                    known
                    path={r.path}
                  >
                    {r.label ?? r.key}
                  </SubjectName>
                ),
              }))}
            />
          )}
        </Panel>
        <Panel title="Gesucht und nichts gefunden">
          {week.unfound.length === 0 ? (
            <p className={styles["empty"]}>
              Alle bekannten Suchen haben etwas gefunden.
            </p>
          ) : (
            <Bars
              label="Suchbegriffe ohne Treffer"
              items={week.unfound.map((t) => ({
                id: t.term,
                name: t.term,
                value: t.empty,
              }))}
            />
          )}
        </Panel>
      </div>
    </div>
  );
}

function Summary({ week }: { week: StatisticsWeek }) {
  if (!week.finished) {
    return (
      <p className={styles["lead"]}>
        Die Woche läuft noch. Der Vergleich mit der Woche davor kommt, wenn sie
        vorbei ist.
      </p>
    );
  }

  const { up, down } = movers(week.figures);
  const list = (items: typeof up): ReactNode =>
    items.map((m) => `${m.label} (${formatPercent(m.percent)})`).join(" und ");

  return (
    <p className={styles["lead"]}>
      {up.length === 0 && down.length === 0 && "Eine Woche wie die davor."}
      {up.length > 0 && <>Deutlich mehr als davor: {list(up)}. </>}
      {down.length > 0 && <>Deutlich weniger: {list(down)}.</>}
    </p>
  );
}
