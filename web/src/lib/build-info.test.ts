import { test } from "uvu";
import * as assert from "uvu/assert";

import { formatBuildInfo, readBuildInfo } from "./build-info";

test("formats full build info", () => {
  assert.is(
    formatBuildInfo({ number: "3396", commit: "006cb8b", date: "2026-11-11" }),
    "Build 3396 · 006cb8b · 2026-11-11",
  );
});

test("omits missing parts", () => {
  assert.is(formatBuildInfo({ number: "3396" }), "Build 3396");
});

test("returns undefined without build info", () => {
  assert.is(formatBuildInfo(undefined), undefined);
});

test("reads build info from the environment on the server", () => {
  process.env["BUILD_NUMBER"] = "3396";
  process.env["BUILD_COMMIT"] = "006cb8b";
  process.env["BUILD_DATE"] = "";

  assert.equal(readBuildInfo(), {
    number: "3396",
    commit: "006cb8b",
    date: undefined,
  });

  delete process.env["BUILD_NUMBER"];
  assert.is(readBuildInfo(), undefined);
});

test("reads build info from the injected window config in the browser", () => {
  const build = { number: "3396", commit: "006cb8b", date: "2026-11-11" };
  (globalThis as any).window = { __storyden__: { build } };

  assert.equal(readBuildInfo(), build);

  delete (globalThis as any).window;
});

test.run();
