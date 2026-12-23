import { test } from "uvu";
import * as assert from "uvu/assert";

import type { StatisticsReportMetric } from "@/api/openapi-schema";

import {
  CHANNELS,
  MEASURES,
  changeOf,
  findMeasure,
  readMeasure,
} from "./measures";

function metric(
  name: string,
  current: [number, number] | undefined,
  previous?: [number, number],
  segmented = true,
): [string, StatisticsReportMetric] {
  const value = (v?: [number, number]) => v && { count: v[0], sum: v[1] };
  return [
    name,
    {
      metric: name,
      aggregate: "sum",
      segmented,
      current: value(current),
      previous: value(previous),
      points: [{ date: "2026-12-01", current: value(current) }],
    },
  ];
}

test("every measure and channel has its own name", () => {
  const ids = MEASURES.map((m) => m.id);
  assert.is(new Set(ids).size, ids.length);
  assert.ok(CHANNELS.every((c) => ids.includes(c)));
});

test("ratios are worked out from the sums, also per point", () => {
  const reading = readMeasure(
    findMeasure("pages_per_visit"),
    new Map([
      metric("page_view", [30, 0], [10, 0]),
      metric("visit", [10, 0], [5, 0]),
    ]),
  );
  assert.is(reading.current, 3);
  assert.is(reading.previous, 2);
  assert.is(reading.points[0]?.current, 3);
});

test("no visits is no figure instead of infinity", () => {
  const reading = readMeasure(
    findMeasure("pages_per_visit"),
    new Map([metric("page_view", [0, 0]), metric("visit", [0, 0])]),
  );
  assert.is(reading.current, undefined);
});

test("a ratio of a group and everybody is not shown", () => {
  const reading = readMeasure(
    findMeasure("search_miss"),
    new Map([
      metric("search_empty", [2, 0], undefined, false),
      metric("search", [4, 0]),
    ]),
  );
  assert.ok(reading.mixed);
  assert.is(reading.current, undefined);
});

test("less can be good news", () => {
  const change = (id: string, now: number, before: number) =>
    changeOf(
      readMeasure(
        findMeasure(id),
        new Map([metric(id, [now, 0], [before, 0])]),
      ),
    );

  assert.equal(change("not_found", 5, 10), {
    kind: "down",
    percent: 50,
    good: true,
  });
  assert.equal(change("signup", 5, 10), {
    kind: "down",
    percent: 50,
    good: false,
  });
  assert.equal(change("report", 20, 10), {
    kind: "up",
    percent: 100,
    good: undefined,
  });
  assert.equal(change("signup", 5, 0), { kind: "new" });
  assert.equal(change("signup", 0, 0), { kind: "same" });
});

test.run();
