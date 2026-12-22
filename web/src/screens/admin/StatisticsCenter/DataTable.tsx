import { ReactNode, useState } from "react";

import styles from "./center.module.css";

export type Column<T> = {
  id: string;
  label: string;
  cell: (row: T) => ReactNode;
  sort?: (row: T) => number;
  // Left out on a phone, where only the most important columns fit.
  minor?: boolean;
};

const SHORT = 12;

export function DataTable<T>({
  label,
  rows,
  rowKey,
  columns,
  empty,
}: {
  label: string;
  rows: T[];
  rowKey: (row: T) => string;
  columns: Column<T>[];
  empty: string;
}) {
  const [sortID, setSortID] = useState<string>();
  const [expanded, setExpanded] = useState(false);

  if (rows.length === 0) return <p className={styles["empty"]}>{empty}</p>;

  const sort = columns.find((c) => c.id === sortID)?.sort;
  const sorted = sort ? [...rows].sort((a, b) => sort(b) - sort(a)) : rows;
  const visible = expanded ? sorted : sorted.slice(0, SHORT);
  const activeID = sort ? sortID : columns.find((c) => c.sort)?.id;

  return (
    <>
      <table className={styles["list"]} aria-label={label}>
        <thead>
          <tr>
            {columns.map((c) => (
              <th
                key={c.id}
                scope="col"
                data-minor={c.minor || undefined}
                aria-sort={
                  c.sort && c.id === activeID ? "descending" : undefined
                }
              >
                {c.sort ? (
                  <button type="button" onClick={() => setSortID(c.id)}>
                    {c.label}
                  </button>
                ) : (
                  c.label
                )}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {visible.map((row) => (
            <tr key={rowKey(row)}>
              {columns.map((c) => (
                <td key={c.id} data-minor={c.minor || undefined}>
                  {c.cell(row)}
                </td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
      {rows.length > SHORT && (
        <button
          type="button"
          className={styles["more"]}
          onClick={() => setExpanded(!expanded)}
        >
          {expanded ? "Weniger anzeigen" : `Alle ${rows.length} anzeigen`}
        </button>
      )}
    </>
  );
}
