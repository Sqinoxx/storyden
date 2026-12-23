import { test } from "uvu";
import * as assert from "uvu/assert";

import { formatAgo, formatRunway } from "./format";
import { parseSubject } from "./useFilters";

test("reads a detail view from the address", () => {
  assert.equal(parseSubject("thread:abc"), { kind: "thread", key: "abc" });
  assert.equal(parseSubject("category:a:b"), { kind: "category", key: "a:b" });
  assert.is(parseSubject("secret:abc"), undefined);
  assert.is(parseSubject("thread:"), undefined);
  assert.is(parseSubject(null), undefined);
});

test("tells how long the disk lasts", () => {
  assert.is(formatRunway(1), "1 Tag");
  assert.is(formatRunway(90), "etwa 3 Monate");
  assert.is(formatRunway(1100), "etwa 3 Jahre");
  assert.is(formatRunway(9999), "mehr als zehn Jahre");
});

test("tells how long ago something was", () => {
  const now = Date.parse("2026-12-22T12:00:00Z");
  assert.is(formatAgo("2026-12-22T11:59:30Z", now), "gerade eben");
  assert.is(formatAgo("2026-12-22T11:55:00Z", now), "vor 5 Minuten");
  assert.is(formatAgo("2026-12-22T12:00:09Z", now), "gerade eben");
});

test.run();
