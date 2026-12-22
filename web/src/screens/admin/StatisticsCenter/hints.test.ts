import { test } from "uvu";
import * as assert from "uvu/assert";

import type {
  StatisticsReport,
  StatisticsReportMetric,
} from "@/api/openapi-schema";

import { findHints } from "./hints";
import { addDays } from "./range";

function report(
  metrics: Record<
    string,
    { current: number; previous: number; days?: number[] }
  >,
): StatisticsReport {
  return {
    from: "2026-12-01",
    to: "2026-12-20",
    step: "day",
    segment: "all",
    breakdowns: [],
    heatmap: [],
    metrics: Object.entries(metrics).map(
      ([metric, { current, previous, days = [] }]): StatisticsReportMetric => ({
        metric,
        aggregate: "sum",
        segmented: true,
        current: { count: current, sum: 0 },
        previous: { count: previous, sum: 0 },
        points: days.map((count, i) => ({
          date: addDays("2026-12-01", i),
          current: { count, sum: 0 },
        })),
      }),
    ),
  };
}

test("only changes beyond chance are worth a hint", () => {
  const hints = findHints(
    report({
      visit: { current: 600, previous: 1000 },
      signup: { current: 4, previous: 2 },
      search: { current: 1050, previous: 1000 },
      not_found: { current: 90, previous: 30 },
    }),
  );
  assert.equal(
    hints.map((h) => [
      h.id,
      h.kind === "change" && h.up,
      h.kind === "change" && h.good,
    ]),
    [
      ["visit", false, false],
      ["not_found", true, false],
    ],
  );
});

test("a single outstanding day is named", () => {
  const days = Array.from({ length: 20 }, (_, i) => (i === 9 ? 90 : 30));
  const [hint] = findHints(
    report({ visit: { current: 660, previous: 660, days } }),
  );
  assert.equal(hint, {
    kind: "peak",
    id: "visit",
    label: "Besuche",
    date: "2026-12-10",
    factor: 3,
  });
  assert.is(
    findHints(
      report({
        visit: { current: 660, previous: 660, days: days.slice(5, 15) },
      }),
    ).length,
    0,
  );
});

test.run();
