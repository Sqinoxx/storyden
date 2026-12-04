import { test } from "uvu";
import * as assert from "uvu/assert";

import { Backup, backupKey, decideRestore, parseBackup } from "./backup";
import { Draft, isSameDraft } from "./draft";

const server: Draft = {
  examiner: "Dr. Koch",
  answers: { grading: { values: ["Gerecht"] } },
  grade: 2,
};

function backup(draft: Draft, baseRevision: number): Backup {
  return { draft, baseRevision, savedAt: 1000 };
}

test("isSameDraft ignores whitespace, empty answers and key order", () => {
  assert.ok(
    isSameDraft(server, {
      examiner: " Dr. Koch ",
      answers: { questions: { text: "  " }, grading: { values: ["Gerecht"] } },
      grade: 2,
    }),
  );
  assert.not.ok(isSameDraft(server, { ...server, grade: 3 }));
});

test("decideRestore ignores a backup identical to the server", () => {
  assert.equal(decideRestore(backup(server, 3), server, 3), { kind: "none" });
  assert.equal(decideRestore(undefined, server, 3), { kind: "none" });
});

test("decideRestore restores automatically when based on the server revision", () => {
  const local = { ...server, examiner: "Dr. Koch-Meier" };
  assert.equal(decideRestore(backup(local, 3), server, 3), {
    kind: "auto",
    draft: local,
  });
});

test("decideRestore asks when the server changed since the backup", () => {
  const b = backup({ ...server, grade: 1 }, 2);
  assert.equal(decideRestore(b, server, 3), { kind: "prompt", backup: b });
});

test("parseBackup rejects garbage and expired entries", () => {
  const raw = JSON.stringify(backup(server, 1));
  assert.ok(parseBackup(raw, 2000));
  assert.is(parseBackup(raw, 1000 + 1000 * 60 * 60 * 24 * 61), undefined);
  assert.is(parseBackup("{", 2000), undefined);
  assert.is(parseBackup(JSON.stringify({ draft: {} }), 2000), undefined);
  assert.is(parseBackup(null, 2000), undefined);
});

test("backupKey separates accounts, surveys and subjects", () => {
  assert.is.not(backupKey("u1", "s", "a"), backupKey("u2", "s", "a"));
  assert.is.not(backupKey("u1", "s", "a"), backupKey("u1", "s", "b"));
});

test.run();
