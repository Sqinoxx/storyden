import { describe, expect, it } from "vitest";

import { DriveEntry } from "@/api/openapi-schema";

import {
  filterDriveEntries,
  nextDriveSort,
  sortDriveEntries,
} from "./arrange";

function entry(name: string, props: Partial<DriveEntry> = {}): DriveEntry {
  return {
    id: name,
    name,
    mime_type: "application/pdf",
    is_folder: false,
    previewable: true,
    ...props,
  };
}

const names = (entries: DriveEntry[]) => entries.map((e) => e.name);

describe("sortDriveEntries", () => {
  it("orders numbered files the way people count", () => {
    const entries = [entry("VL 10.pdf"), entry("VL 2.pdf"), entry("VL 1.pdf")];

    expect(
      names(sortDriveEntries(entries, { key: "name", descending: false })),
    ).toEqual(["VL 1.pdf", "VL 2.pdf", "VL 10.pdf"]);
  });

  it("keeps entries without a size last in both directions", () => {
    const entries = [
      entry("doc"),
      entry("small", { size: 1 }),
      entry("big", { size: 9 }),
    ];

    expect(
      names(sortDriveEntries(entries, { key: "size", descending: true })),
    ).toEqual(["big", "small", "doc"]);
    expect(
      names(sortDriveEntries(entries, { key: "size", descending: false })),
    ).toEqual(["small", "big", "doc"]);
  });

  it("puts the most recent change first when sorting by date", () => {
    const entries = [
      entry("old", { modified_at: "2024-01-01T00:00:00Z" }),
      entry("new", { modified_at: "2026-01-01T00:00:00Z" }),
    ];
    const sort = nextDriveSort({ key: "name", descending: false }, "modified");

    expect(names(sortDriveEntries(entries, sort))).toEqual(["new", "old"]);
  });
});

describe("filterDriveEntries", () => {
  it("matches every word in any order, ignoring case and accents", () => {
    const entries = [
      entry("Altklausur Zähne 2024.pdf"),
      entry("Prothetik 2024.pdf"),
      entry("Za\u0308hne putzen.pdf"),
    ];

    expect(names(filterDriveEntries(entries, "2024 zahne"))).toEqual([
      "Altklausur Zähne 2024.pdf",
    ]);
    expect(filterDriveEntries(entries, "ZÄHNE")).toHaveLength(2);
    expect(filterDriveEntries(entries, "  ")).toHaveLength(3);
  });
});
