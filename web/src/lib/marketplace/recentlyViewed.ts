"use client";

import { useCallback, useEffect, useRef, useState } from "react";

import { Listing } from "@/api/openapi-schema";

export type RecentListing = Pick<
  Listing,
  | "id"
  | "slug"
  | "title"
  | "price"
  | "price_type"
  | "status"
  | "is_expired"
  | "condition"
> & {
  cover?: string;
  viewedAt: string;
};

const STORAGE_KEY = "storyden:marketplace:recently-viewed";
const CHANGE_EVENT = "storyden:marketplace:recently-viewed";
const LIMIT = 12;

function read(): RecentListing[] {
  try {
    const raw = window.localStorage.getItem(STORAGE_KEY);
    const parsed = raw ? JSON.parse(raw) : [];
    return Array.isArray(parsed) ? parsed : [];
  } catch {
    return [];
  }
}

function write(items: RecentListing[]) {
  try {
    window.localStorage.setItem(STORAGE_KEY, JSON.stringify(items));
  } catch {}
  window.dispatchEvent(new Event(CHANGE_EVENT));
}

export function rememberListing(listing: Listing) {
  const entry: RecentListing = {
    id: listing.id,
    slug: listing.slug,
    title: listing.title,
    price: listing.price,
    price_type: listing.price_type,
    status: listing.status,
    is_expired: listing.is_expired,
    condition: listing.condition,
    cover: listing.assets[0]?.path,
    viewedAt: new Date().toISOString(),
  };
  write([entry, ...read().filter((l) => l.id !== listing.id)].slice(0, LIMIT));
}

export function clearRecentListings() {
  write([]);
}

export function useRecentListings(paused = false) {
  const [items, setItems] = useState<RecentListing[]>([]);
  const loaded = useRef(false);

  useEffect(() => {
    const sync = () => setItems(read());
    if (!paused || !loaded.current) sync();
    loaded.current = true;
    if (paused) return;
    window.addEventListener(CHANGE_EVENT, sync);
    window.addEventListener("storage", sync);
    return () => {
      window.removeEventListener(CHANGE_EVENT, sync);
      window.removeEventListener("storage", sync);
    };
  }, [paused]);

  const clear = useCallback(() => {
    clearRecentListings();
    setItems([]);
  }, []);

  return { items, clear };
}
