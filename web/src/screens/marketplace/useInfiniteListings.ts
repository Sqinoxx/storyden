import { useEffect, useMemo } from "react";
import useSWRInfinite from "swr/infinite";

import { getListingListKey, listingList } from "@/api/openapi-client/listings";
import { ListingListOKResponse, ListingListParams } from "@/api/openapi-schema";
import { takePrefetchedListings } from "@/lib/marketplace/prefetch";
import { useSustained } from "@/utils/useSustained";

const STALE_GRACE_MS = 200;

type Page = ListingListOKResponse & { signature: string };

function signatureOf(params: ListingListParams) {
  return JSON.stringify({ ...params, page: undefined });
}

async function fetchPage([, params = {}]: ReturnType<
  typeof getListingListKey
>): Promise<Page> {
  const result =
    (await takePrefetchedListings(params)) ?? (await listingList(params));
  return { ...result, signature: signatureOf(params) };
}

export function useInfiniteListings(params: ListingListParams) {
  const signature = signatureOf(params);

  const {
    data: pages,
    error,
    size,
    setSize,
    mutate,
  } = useSWRInfinite<Page>(
    (index: number) =>
      getListingListKey({
        ...params,
        page: index > 0 ? String(index + 1) : undefined,
      }),
    fetchPage,
    { parallel: true },
  );

  const first = pages?.[0];
  const last = pages?.[pages.length - 1];
  const loadedPages = pages?.length ?? 0;

  const outdated = first !== undefined && first.signature !== signature;
  const outdatedTooLong = useSustained(outdated, STALE_GRACE_MS);

  const listings = useMemo(() => {
    const unique = new Map(
      pages?.flatMap((p) => p.listings).map((l) => [l.id, l]),
    );
    return Array.from(unique.values());
  }, [pages]);

  useEffect(() => {
    if (loadedPages > 1) mutate();
  }, []);

  const shifted = !outdated && first?.results !== last?.results;
  useEffect(() => {
    if (shifted) mutate();
  }, [shifted, first?.results, last?.results]);

  const failed = Boolean(error) && (!first || outdated);
  const hasMore =
    !outdated && last !== undefined && last.current_page < last.total_pages;

  return {
    summary: first,
    listings,
    error,
    failed,
    pending: !failed && (!first || outdatedTooLong),
    outdated,
    hasMore,
    moreFailed: hasMore && Boolean(error),
    remaining: hasMore ? Math.max(0, last.results - listings.length) : 0,
    canLoadMore: hasMore && !error && size <= loadedPages,
    loadMore: () => setSize(loadedPages + 1),
    refresh: () => mutate(),
  };
}
