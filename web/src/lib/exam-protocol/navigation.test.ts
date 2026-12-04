import { test } from "uvu";
import * as assert from "uvu/assert";

import { ExamSubjectStatus } from "@/api/openapi-schema";

import { nextPendingSubject } from "./navigation";

const subjects = [
  { id: "a", name: "A" },
  { id: "b", name: "B" },
  { id: "c", name: "C" },
  { id: "d", name: "D" },
];

function statuses(entries: Record<string, ExamSubjectStatus>) {
  return new Map(Object.entries(entries));
}

test("nextPendingSubject picks the following open or draft subject", () => {
  const s = statuses({ a: "submitted", b: "submitted", c: "draft", d: "open" });
  assert.is(nextPendingSubject(subjects, s, "a")?.id, "c");
});

test("nextPendingSubject wraps around and skips exempt subjects", () => {
  const s = statuses({
    a: "exempt",
    b: "open",
    c: "submitted",
    d: "submitted",
  });
  assert.is(nextPendingSubject(subjects, s, "c")?.id, "b");
});

test("nextPendingSubject treats unknown statuses as open", () => {
  assert.is(nextPendingSubject(subjects, new Map(), "d")?.id, "a");
});

test("nextPendingSubject returns nothing when everything else is done", () => {
  const s = statuses({
    a: "submitted",
    b: "exempt",
    c: "draft",
    d: "submitted",
  });
  assert.is(nextPendingSubject(subjects, s, "c"), undefined);
});

test.run();
