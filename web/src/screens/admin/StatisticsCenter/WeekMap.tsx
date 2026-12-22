"use client";

import { Fragment, ReactNode, useState } from "react";

import type { StatisticsReportHour } from "@/api/openapi-schema";

import styles from "./center.module.css";

import { formatCount } from "./format";

const DAYS = ["Mo", "Di", "Mi", "Do", "Fr", "Sa", "So"];
const DAY_NAMES = [
  "Montag",
  "Dienstag",
  "Mittwoch",
  "Donnerstag",
  "Freitag",
  "Samstag",
  "Sonntag",
];
const HOURS = Array.from({ length: 24 }, (_, i) => i);

export function WeekMap({
  label,
  cells,
  action,
}: {
  label: string;
  action?: ReactNode;
  cells: StatisticsReportHour[];
}) {
  const [active, setActive] = useState<StatisticsReportHour>();
  const top = cells.reduce<StatisticsReportHour | undefined>(
    (best, c) => (c.count > (best?.count ?? 0) ? c : best),
    undefined,
  );
  const shown = active ?? top;

  return (
    <section className={styles["panel"]}>
      <header className={styles["panelHead"]}>
        <h2>Wann ist was los?</h2>
        {action ?? <p>{label} nach Wochentag und Uhrzeit</p>}
      </header>

      {!top ? (
        <p className={styles["empty"]}>
          Für diesen Zeitraum gibt es keine Uhrzeiten.
        </p>
      ) : (
        <>
          <p className={styles["readout"]} aria-live="polite">
            <strong>{formatCount(shown!.count)}</strong>{" "}
            {DAY_NAMES[shown!.weekday - 1]}, {shown!.hour} bis {shown!.hour + 1}{" "}
            Uhr
            {!active && ", die stärkste Stunde"}
          </p>
          <div
            className={styles["week"]}
            role="img"
            aria-label={`${label} nach Wochentag und Uhrzeit. Am meisten ist ${DAY_NAMES[top.weekday - 1]} zwischen ${top.hour} und ${top.hour + 1} Uhr los.`}
            onPointerLeave={() => setActive(undefined)}
          >
            {DAYS.map((day, d) => (
              <Fragment key={day}>
                <span>{day}</span>
                {HOURS.map((h) => {
                  const cell = cells[d * 24 + h];
                  return (
                    <i
                      key={h}
                      data-active={(shown === cell && !!cell) || undefined}
                      style={{
                        ["--heat" as string]: cell
                          ? Math.sqrt(cell.count / top.count)
                          : 0,
                      }}
                      onPointerEnter={() => setActive(cell)}
                      onPointerDown={() => setActive(cell)}
                    />
                  );
                })}
              </Fragment>
            ))}
            <span />
            {HOURS.map((h) => (
              <small key={h}>{h % 6 === 0 ? h : ""}</small>
            ))}
          </div>
        </>
      )}
    </section>
  );
}
