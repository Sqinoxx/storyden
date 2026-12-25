import { DriveEntry } from "@/api/openapi-schema";

export const DRIVE_SORT_KEYS = ["name", "type", "size", "modified"] as const;

export type DriveSortKey = (typeof DRIVE_SORT_KEYS)[number];
export type DriveSort = { key: DriveSortKey; descending: boolean };

export const DEFAULT_DRIVE_SORT: DriveSort = { key: "name", descending: false };

const DESCENDING_FIRST: DriveSortKey[] = ["size", "modified"];

export function nextDriveSort(
  current: DriveSort,
  key: DriveSortKey,
): DriveSort {
  if (current.key === key) return { key, descending: !current.descending };
  return { key, descending: DESCENDING_FIRST.includes(key) };
}

const collator = new Intl.Collator("de", {
  numeric: true,
  sensitivity: "base",
});

function fold(text: string) {
  return text.normalize("NFKD").replace(/\p{M}/gu, "").toLowerCase();
}

export function filterDriveEntries(entries: DriveEntry[], query: string) {
  const words = fold(query).split(/\s+/).filter(Boolean);
  if (words.length === 0) return entries;

  return entries.filter((entry) => {
    const name = fold(entry.name);
    return words.every((word) => name.includes(word));
  });
}

export function sortDriveEntries(entries: DriveEntry[], sort: DriveSort) {
  const direction = sort.descending ? -1 : 1;

  return entries.toSorted((a, b) => {
    const byName = collator.compare(a.name, b.name);

    switch (sort.key) {
      case "name":
        return direction * byName;
      case "type":
        return direction * collator.compare(a.mime_type, b.mime_type) || byName;
      case "size":
        return compareKnown(a.size, b.size, direction) || byName;
      case "modified":
        return (
          compareKnown(time(a.modified_at), time(b.modified_at), direction) ||
          byName
        );
    }
  });
}

function compareKnown(
  a: number | undefined,
  b: number | undefined,
  direction: number,
) {
  if (a === b) return 0;
  if (a === undefined) return 1;
  if (b === undefined) return -1;
  return direction * (a - b);
}

function time(timestamp: string | undefined) {
  if (!timestamp) return undefined;
  const value = Date.parse(timestamp);
  return Number.isNaN(value) ? undefined : value;
}
