import { test } from "uvu";
import * as assert from "uvu/assert";

import { trashDaysLeft } from "./trash";

const now = Date.parse("2026-01-01T00:00:00Z");

test("rounds a started day up", () => {
  assert.is(trashDaysLeft("2026-01-31T00:00:00Z", now), 30);
  assert.is(trashDaysLeft("2026-01-02T01:00:00Z", now), 2);
  assert.is(trashDaysLeft("2026-01-01T00:00:01Z", now), 1);
});

test("never goes negative", () => {
  assert.is(trashDaysLeft("2025-12-31T00:00:00Z", now), 0);
});

test.run();
