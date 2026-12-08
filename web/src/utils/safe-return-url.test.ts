import { test } from "uvu";
import * as assert from "uvu/assert";

import { safeReturnURL } from "./safe-return-url";

test("keeps same-origin relative path", () => {
  assert.is(safeReturnURL("/d/thread?x=1#a"), "/d/thread?x=1#a");
});

test("rejects javascript scheme", () => {
  assert.is(safeReturnURL("javascript:alert(1)"), "/");
});

test("rejects protocol-relative URL", () => {
  assert.is(safeReturnURL("//evil.com"), "/");
});

test("rejects backslash protocol-relative URL", () => {
  assert.is(safeReturnURL("/\\evil.com"), "/");
});

test("rejects whitespace-obfuscated protocol-relative URL", () => {
  assert.is(safeReturnURL("/\t/evil.com"), "/");
});

test("rejects absolute URL", () => {
  assert.is(safeReturnURL("https://evil.com"), "/");
});

test("rejects empty and missing values", () => {
  assert.is(safeReturnURL(""), "/");
  assert.is(safeReturnURL(null), "/");
  assert.is(safeReturnURL(undefined), "/");
});

test.run();
