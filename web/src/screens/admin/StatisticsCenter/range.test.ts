import { test } from "uvu";
import * as assert from "uvu/assert";

import {
  addDays,
  customRange,
  daysBetween,
  presetRange,
  shiftRange,
  todayInBerlin,
} from "./range";

test("the day follows Berlin, not UTC", () => {
  assert.is(todayInBerlin(new Date("2026-12-22T23:30:00Z")), "2026-12-23");
  assert.is(todayInBerlin(new Date("2026-07-01T22:30:00Z")), "2026-07-02");
});

test("presets include today", () => {
  assert.equal(presetRange("7", "2026-12-22"), {
    from: "2026-12-16",
    to: "2026-12-22",
  });
  assert.equal(presetRange("alles", "2026-12-22"), { to: "2026-12-22" });
});

test("terms run from April and October", () => {
  assert.is(presetRange("semester", "2026-12-22").from, "2026-10-01");
  assert.is(presetRange("semester", "2027-02-01").from, "2026-10-01");
  assert.equal(presetRange("vorsemester", "2026-12-22"), {
    from: "2026-04-01",
    to: "2026-09-30",
  });
  assert.equal(presetRange("vorsemester", "2026-05-02"), {
    from: "2025-10-01",
    to: "2026-03-31",
  });
});

test("shifting keeps the length and stops at today", () => {
  const range = { from: "2026-12-16", to: "2026-12-22" };
  assert.equal(shiftRange(range, -1, "2026-12-22"), {
    from: "2026-12-09",
    to: "2026-12-15",
  });
  assert.is(shiftRange(range, 1, "2026-12-22"), undefined);
  assert.is(shiftRange({ to: "2026-12-22" }, -1, "2026-12-22"), undefined);
});

test("days survive the clock change", () => {
  assert.is(addDays("2026-03-28", 2), "2026-03-30");
  assert.is(daysBetween("2026-10-24", "2026-10-26"), 2);
});

test("a custom range has to make sense", () => {
  assert.is(customRange("2026-12-10", "2026-12-01", "2026-12-22"), undefined);
  assert.is(customRange("quatsch", "2026-12-01", "2026-12-22"), undefined);
  assert.equal(customRange("2026-12-10", "2027-01-01", "2026-12-22"), {
    from: "2026-12-10",
    to: "2026-12-22",
  });
});

test.run();
