import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import { listingList } from "@/api/openapi-client/listings";
import { ListingListOKResponse } from "@/api/openapi-schema";

import { prefetchFirstPage, takePrefetchedListings } from "./prefetch";

vi.mock("@/api/openapi-client/listings", () => ({ listingList: vi.fn() }));

const list = vi.mocked(listingList);
const response = { listings: [] } as unknown as ListingListOKResponse;

describe("prefetched listings", () => {
  beforeEach(() => {
    vi.useFakeTimers();
    list.mockReset().mockResolvedValue(response);
    takePrefetchedListings({});
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  it("hands out the first page once", async () => {
    prefetchFirstPage();
    prefetchFirstPage();
    expect(list).toHaveBeenCalledTimes(1);
    expect(await takePrefetchedListings({ q: undefined })).toBe(response);
    expect(takePrefetchedListings({})).toBeUndefined();
  });

  it("ignores filtered requests and outdated results", () => {
    prefetchFirstPage();
    expect(takePrefetchedListings({ q: "NSK" })).toBeUndefined();
    vi.advanceTimersByTime(10_000);
    expect(takePrefetchedListings({})).toBeUndefined();
  });

  it("falls back to a normal request when prefetching failed", async () => {
    list.mockRejectedValue(new Error("offline"));
    prefetchFirstPage();
    expect(await takePrefetchedListings({})).toBeUndefined();
  });
});
