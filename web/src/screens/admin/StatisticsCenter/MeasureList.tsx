import type { StatisticsReportMetric } from "@/api/openapi-schema";

import styles from "./center.module.css";

import { ChangeMark } from "./ChangeMark";
import { Trace } from "./Trace";
import { formatValue } from "./format";
import { GROUPS, changeOf, readMeasure } from "./measures";

export function MeasureList({
  metrics,
  selected,
  onSelect,
}: {
  metrics: Map<string, StatisticsReportMetric>;
  selected: string;
  onSelect: (id: string) => void;
}) {
  return (
    <section className={styles["all"]}>
      <header className={styles["panelHead"]}>
        <h2>Alle Kennzahlen</h2>
        <p>Ein Klick zeigt den Verlauf oben im Diagramm.</p>
      </header>
      <div className={styles["groups"]}>
        {GROUPS.map((group) => (
          <div key={group.title} className={styles["group"]}>
            <h3>{group.title}</h3>
            <ul>
              {group.measures.map((measure) => {
                const reading = readMeasure(measure, metrics);
                return (
                  <li key={measure.id}>
                    <button
                      type="button"
                      aria-pressed={measure.id === selected}
                      onClick={() => onSelect(measure.id)}
                      title={measure.hint}
                    >
                      <span className={styles["rowName"]}>{measure.label}</span>
                      <Trace points={reading.points} />
                      <span className={styles["rowValue"]}>
                        {formatValue(reading.current, measure.unit)}
                      </span>
                      <span className={styles["rowChange"]}>
                        <ChangeMark change={changeOf(reading)} />
                      </span>
                    </button>
                  </li>
                );
              })}
            </ul>
          </div>
        ))}
      </div>
    </section>
  );
}
