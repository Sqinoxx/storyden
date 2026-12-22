import { test } from "uvu";
import * as assert from "uvu/assert";

import type { StatisticsAlert, StatisticsGoal } from "@/api/openapi-schema";

import { SERVER_GROUP, findWatched } from "./measures";
import { periodBefore } from "./range";
import { viewQuery } from "./useFilters";
import {
  alertRule,
  alertStanding,
  fromInput,
  goalOutlook,
  goalStanding,
  movers,
  toInput,
} from "./watch";

const ALERT: StatisticsAlert = {
  id: "1",
  measure: "server_disk",
  condition: "above",
  threshold: 0.9,
  window: "day",
  enabled: true,
};

const GOAL: StatisticsGoal = {
  id: "1",
  measure: "posts",
  period: "month",
  target: 500,
  lower: false,
  from: "2026-12-01",
  to: "2026-12-31",
  elapsed: 0.7,
  value: 300,
  forecast: 428,
  state: "behind",
  earlier: [],
};

test("a saved view only keeps what differs from the start page", () => {
  assert.is(viewQuery({ zeitraum: "30", vergleich: "previous" }), "");
  assert.is(
    viewQuery({ bereich: "nutzung", zeitraum: "7", von: null, wer: "all" }),
    "bereich=nutzung&zeitraum=7",
  );
});

test("finds the last whole period", () => {
  const before = (period: Parameters<typeof periodBefore>[0], today: string) =>
    Object.values(periodBefore(period, today));
  assert.equal(before("week", "2026-12-20"), ["2026-12-07", "2026-12-13"]);
  assert.equal(before("week", "2026-12-21"), ["2026-12-14", "2026-12-20"]);
  assert.equal(before("month", "2026-03-31"), ["2026-02-01", "2026-02-28"]);
  assert.equal(before("semester", "2026-05-01"), ["2025-10-01", "2026-03-31"]);
  assert.equal(before("year", "2026-05-01"), ["2025-01-01", "2025-12-31"]);
});

test("limits are typed in the unit people see", () => {
  assert.is(toInput(0.07, "percent"), "7");
  assert.is(fromInput("7", "percent"), 0.07);
  assert.is(fromInput("2,5", "bytes"), 2_500_000_000);
  assert.is(toInput(2_500_000_000, "bytes"), "2,5");
  assert.is(fromInput("1.200", "count"), 1200);
  assert.is(fromInput("1.200.000,5", "euro"), 1_200_000.5);
  assert.is(fromInput("0.125", "count"), 0.125);
  assert.is(fromInput("", "count"), undefined);
  assert.is(fromInput("viel", "count"), undefined);
  assert.is(fromInput("-1", "count"), undefined);
});

test("server measures have names", () => {
  for (const m of SERVER_GROUP.measures) {
    assert.is(findWatched(m.id).label, m.label);
  }
});

test("explains an alert", () => {
  assert.is(alertRule(ALERT).replace(/\s/g, " "), "Mehr als 90 % an einem Tag");
  assert.is(
    alertRule({
      ...ALERT,
      measure: "visit",
      condition: "drop",
      threshold: 0.3,
      window: "week",
    }).replace(/\s/g, " "),
    "In sieben Tagen mindestens 30 % weniger als eine Woche davor",
  );
  assert.is(alertStanding(ALERT).text, "Noch keine Zahlen");
  assert.is(alertStanding({ ...ALERT, enabled: false }).tone, "idle");
  assert.is(
    alertStanding({
      ...ALERT,
      checked_at: "2026-12-22T10:00:00Z",
      triggered_at: "2026-12-21T10:00:00Z",
    }).text,
    "Trifft zu seit 21. Dezember 2026",
  );
});

test("tells where a goal is heading", () => {
  assert.is(goalStanding(GOAL).text, "Reicht so nicht");
  assert.is(
    goalStanding({ ...GOAL, lower: true }).text,
    "Wird so überschritten",
  );
  assert.is(
    goalOutlook(GOAL, "2026-12-22"),
    "Noch 9 Tage. Geht es so weiter, werden es 428.",
  );
  assert.is(
    goalOutlook({ ...GOAL, state: "reached" }, "2026-12-31"),
    "Heute ist der letzte Tag.",
  );
});

test("names what moved in a week, but not small figures", () => {
  const figure = (measure: string, value: number, previous?: number) => ({
    measure,
    value,
    previous,
    best: false,
    points: [],
  });
  const { up, down } = movers([
    figure("visit", 130, 100),
    figure("posts", 105, 100),
    figure("reactions", 300, 100),
    figure("signup", 4, 1),
    figure("search", 40, 100),
    figure("listing", 20),
  ]);
  assert.equal(
    up.map((m) => m.label),
    ["Likes und Reaktionen", "Besuche"],
  );
  assert.equal(
    down.map((m) => m.label),
    ["Suchen"],
  );
});

test.run();
