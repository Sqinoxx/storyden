import { ArrowDown, ArrowUp, Mountain } from "lucide-react";

import type {
  StatisticsReport,
  StatisticsReportCompare,
} from "@/api/openapi-schema";

import styles from "./center.module.css";

import { formatPercent, formatValue } from "./format";
import { Hint, THAN, findHints } from "./hints";
import { formatDay } from "./range";

export function HintList({
  report,
  compare,
  onSelect,
}: {
  report: StatisticsReport;
  compare: StatisticsReportCompare;
  onSelect: (id: string) => void;
}) {
  const hints = findHints(report);
  if (hints.length === 0) return null;

  return (
    <section className={styles["hints"]}>
      <h2>Was auffällt</h2>
      <ul>
        {hints.map((hint) => (
          <li key={`${hint.kind} ${hint.id}`}>
            <button type="button" onClick={() => onSelect(hint.id)}>
              <HintText hint={hint} compare={compare} />
            </button>
          </li>
        ))}
      </ul>
    </section>
  );
}

function HintText({
  hint,
  compare,
}: {
  hint: Hint;
  compare: StatisticsReportCompare;
}) {
  if (hint.kind === "peak") {
    return (
      <>
        <Mountain size={16} aria-hidden />
        <span>
          <strong>{hint.label}</strong> am {formatDay(hint.date)}:{" "}
          {formatValue(hint.factor, "average")}-mal so viel wie an einem
          üblichen Tag
        </span>
      </>
    );
  }

  const Icon = hint.up ? ArrowUp : ArrowDown;
  return (
    <>
      <Icon
        size={16}
        aria-hidden
        data-tone={
          hint.good === undefined ? undefined : hint.good ? "good" : "bad"
        }
      />
      <span>
        <strong>{hint.label}</strong>: {formatPercent(hint.percent)}{" "}
        {hint.up ? "mehr" : "weniger"} {THAN[compare]}
      </span>
    </>
  );
}
