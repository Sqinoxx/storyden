import { ArrowDown, ArrowUp } from "lucide-react";

import styles from "./center.module.css";

import { formatPercent } from "./format";
import { Change } from "./measures";

export function ChangeMark({ change }: { change: Change }) {
  switch (change.kind) {
    case "none":
      return null;
    case "same":
      return <span className={styles["change"]}>unverändert</span>;
    case "new":
      return <span className={styles["change"]}>vorher 0</span>;
    default: {
      const Icon = change.kind === "up" ? ArrowUp : ArrowDown;
      return (
        <span
          className={styles["change"]}
          data-tone={
            change.good === undefined ? undefined : change.good ? "good" : "bad"
          }
        >
          <Icon size={12} strokeWidth={2.5} aria-hidden />
          <span className={styles["srOnly"]}>
            {change.kind === "up" ? "gestiegen um" : "gesunken um"}
          </span>
          {formatPercent(change.percent)}
        </span>
      );
    }
  }
}
