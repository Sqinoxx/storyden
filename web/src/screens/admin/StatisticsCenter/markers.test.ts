import { test } from "uvu";
import * as assert from "uvu/assert";

import type { StatisticsMarker } from "@/api/openapi-schema";

import { bucketEnd, describeMarkers, placeMarkers } from "./markers";

const weeks = ["2026-12-03", "2026-12-07", "2026-12-14"].map((date) => ({
  date,
}));
const report = { from: "2026-12-03", to: "2026-12-18", step: "week" } as const;

function marker(
  label: string,
  from: string,
  to = from,
  kind: StatisticsMarker["kind"] = "exams",
): StatisticsMarker {
  return { id: label, kind, label, from, to };
}

test("markers land on the points that cover them", () => {
  const placed = placeMarkers(
    [
      marker("Physikum", "2026-11-20", "2026-12-09"),
      marker("812", "2026-12-16", undefined, "release"),
      marker("Vorbei", "2026-11-01"),
      marker("Kommt noch", "2026-12-19"),
    ],
    report,
    weeks,
  );
  assert.equal(
    placed.map((p) => [p.marker.label, p.start, p.end]),
    [
      ["Physikum", 0, 1],
      ["812", 2, 2],
    ],
  );
  assert.is(describeMarkers(placed)[1], "Release 812: 16. Dezember 2026");
  assert.is(
    placeMarkers(
      [marker("x", "2026-12-04")],
      { ...report, step: "hour" },
      weeks,
    ).length,
    0,
  );
});

test("many releases do not cover the curve", () => {
  const releases = Array.from({ length: 9 }, (_, i) =>
    marker(String(i), "2026-12-08", undefined, "release"),
  );
  assert.is(
    placeMarkers([...releases, marker("x", "2026-12-08")], report, weeks)
      .length,
    1,
  );
});

test("zooming in keeps whole weeks", () => {
  assert.is(bucketEnd(report, weeks, 1), "2026-12-13");
  assert.is(bucketEnd(report, weeks, 2), "2026-12-18");
});

test.run();
