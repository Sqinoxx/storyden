import { ReactNode } from "react";

import styles from "./center.module.css";

import { formatCount, formatShare } from "./format";

export type Bar = {
  id: string;
  name: ReactNode;
  value: number;
  text?: string;
};

export function Bars({
  label,
  items,
  total,
  format = formatCount,
}: {
  label: string;
  items: Bar[];
  // What a share refers to. Without it the longest bar sets the scale.
  total?: number;
  format?: (value: number) => string;
}) {
  const scale = total || Math.max(1, ...items.map((i) => i.value));

  return (
    <ol
      className={styles["bars"]}
      aria-label={label}
      data-plain={total === undefined || undefined}
    >
      {items.map((i) => (
        <li key={i.id}>
          <span className={styles["barName"]}>{i.name}</span>
          <span className={styles["barValue"]}>{format(i.value)}</span>
          {total !== undefined && (
            <span className={styles["barShare"]}>
              {formatShare(i.value, total)}
            </span>
          )}
          <span className={styles["bar"]} aria-hidden>
            {i.value > 0 && (
              <i style={{ width: `${(i.value / scale) * 100}%` }} />
            )}
          </span>
        </li>
      ))}
    </ol>
  );
}

export type Part = {
  tone: "good" | "medium" | "poor";
  label: string;
  value: number;
};

export function Split({ parts }: { parts: Part[] }) {
  const total = parts.reduce((sum, p) => sum + p.value, 0);

  return (
    <div className={styles["split"]}>
      <div aria-hidden>
        {parts
          .filter((p) => p.value > 0)
          .map((p) => (
            <i key={p.tone} data-tone={p.tone} style={{ flexGrow: p.value }} />
          ))}
      </div>
      <ul>
        {parts.map((p) => (
          <li key={p.tone} data-tone={p.tone}>
            {p.label} {formatShare(p.value, total) || "0 %"}
          </li>
        ))}
      </ul>
    </div>
  );
}
