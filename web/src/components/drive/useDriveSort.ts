import { useSyncExternalStore } from "react";

import {
  DEFAULT_DRIVE_SORT,
  DRIVE_SORT_KEYS,
  DriveSort,
  DriveSortKey,
} from "./arrange";

const STORAGE_KEY = "storyden-drive-sort";
const DEFAULT = serialise(DEFAULT_DRIVE_SORT);

const listeners = new Set<() => void>();
let chosen: string | undefined;

function serialise(sort: DriveSort) {
  return `${sort.key}:${sort.descending ? "desc" : "asc"}`;
}

function parse(value: string): DriveSort {
  const [key, direction] = value.split(":");
  if (!DRIVE_SORT_KEYS.includes(key as DriveSortKey)) return DEFAULT_DRIVE_SORT;
  return { key: key as DriveSortKey, descending: direction === "desc" };
}

function read() {
  if (chosen === undefined) {
    try {
      chosen = localStorage.getItem(STORAGE_KEY) ?? DEFAULT;
    } catch {
      chosen = DEFAULT;
    }
  }
  return chosen;
}

function subscribe(listener: () => void) {
  listeners.add(listener);
  return () => listeners.delete(listener);
}

function setSort(sort: DriveSort) {
  chosen = serialise(sort);
  try {
    localStorage.setItem(STORAGE_KEY, chosen);
  } catch {}
  listeners.forEach((listener) => listener());
}

export function useDriveSort() {
  const value = useSyncExternalStore(subscribe, read, () => DEFAULT);
  return [parse(value), setSort] as const;
}
