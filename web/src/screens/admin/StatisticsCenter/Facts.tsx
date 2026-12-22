import { ReactNode } from "react";

import styles from "./center.module.css";

export type Fact = {
  label: string;
  value: ReactNode;
  hint?: string;
};

export function Facts({ items }: { items: (Fact | false | undefined)[] }) {
  return (
    <dl className={styles["facts"]}>
      {items.map(
        (f) =>
          f && (
            <div key={f.label}>
              <dt>{f.label}</dt>
              <dd>{f.value}</dd>
              {f.hint && <dd data-hint>{f.hint}</dd>}
            </div>
          ),
      )}
    </dl>
  );
}
