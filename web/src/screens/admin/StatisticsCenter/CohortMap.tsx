"use client";

import { useState } from "react";

import type {
  StatisticsCohort,
  StatisticsCohortMonth,
} from "@/api/openapi-schema";

import styles from "./center.module.css";

import { Panel, Views } from "./Panel";
import { formatCount, formatShare } from "./format";
import { formatPoint } from "./range";

const VIEWS = { present: "War da", wrote: "Hat geschrieben" };
type View = keyof typeof VIEWS;

export function CohortMap({ cohorts }: { cohorts: StatisticsCohort[] }) {
  const cells = cohorts.flatMap((c) => c.months);
  const [view, setView] = useState<View>(() =>
    cells.some((c) => c.present !== undefined && !c.partial)
      ? "present"
      : "wrote",
  );
  const share = (cohort: StatisticsCohort, cell: StatisticsCohortMonth) =>
    cell[view] === undefined ? undefined : cell[view] / cohort.size;

  const columns = Math.max(0, ...cohorts.map((c) => c.months.length));
  const top = Math.max(
    0,
    ...cohorts.flatMap((c) => c.months.map((m) => share(c, m) ?? 0)),
  );
  const partial = cells.some((c) => c.partial && c[view] !== undefined);

  return (
    <Panel
      title="Wer bleibt dabei?"
      action={<Views options={VIEWS} value={view} onChange={setView} />}
    >
      {columns === 0 ? (
        <p className={styles["empty"]}>
          Dafür braucht es Mitglieder, die schon mindestens einen Monat dabei
          sind.
        </p>
      ) : (
        <>
          <p className={styles["lead"]}>
            Von allen, die im selben Monat beigetreten sind:{" "}
            {view === "present"
              ? "wie viele später im jeweiligen Monat da waren."
              : "wie viele später im jeweiligen Monat etwas geschrieben haben."}
          </p>
          <div className={styles["cohortScroll"]} tabIndex={0}>
            <table className={styles["cohorts"]}>
              <thead>
                <tr>
                  <th scope="col">Beigetreten</th>
                  <th scope="col">Neue</th>
                  {Array.from({ length: columns }, (_, i) => (
                    <th key={i} scope="col">
                      {i === 0 ? "1 Monat" : i + 1}
                    </th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {cohorts.map((cohort) => (
                  <tr key={cohort.month}>
                    <th scope="row">
                      {formatPoint("month", `${cohort.month}-01`)}
                    </th>
                    <td>{formatCount(cohort.size)}</td>
                    {cohort.months.map((cell) => {
                      const value = share(cohort, cell);
                      if (value === undefined) {
                        return <td key={cell.month}>–</td>;
                      }
                      return (
                        <td
                          key={cell.month}
                          data-heat
                          data-partial={cell.partial || undefined}
                          title={`${formatPoint("month", `${cell.month}-01`)}: ${cell[view]} von ${cohort.size}`}
                          style={{
                            ["--heat" as string]: top ? value / top : 0,
                          }}
                        >
                          {formatShare(cell[view]!, cohort.size)}
                        </td>
                      );
                    })}
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          {partial && (
            <p className={styles["note"]}>
              Blasse Felder sind Monate, die noch laufen oder erst ab der Mitte
              gezählt wurden.
            </p>
          )}
        </>
      )}
    </Panel>
  );
}
