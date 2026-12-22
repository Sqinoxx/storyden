import { act, renderHook, waitFor } from "@testing-library/react";
import { PropsWithChildren } from "react";
import { SWRConfig } from "swr";
import { beforeEach, describe, expect, it, vi } from "vitest";

import { listingList } from "@/api/openapi-client/listings";
import { ListingListOKResponse, ListingListParams } from "@/api/openapi-schema";

import { useInfiniteListings } from "./useInfiniteListings";

vi.mock("@/api/openapi-client/listings", () => ({
  getListingListKey: (params: ListingListParams) => ["/listings", params],
  listingList: vi.fn(),
}));

const list = vi.mocked(listingList);

function result(page: number, ids: string[], results = 5, totalPages = 3) {
  return {
    current_page: page,
    total_pages: totalPages,
    page_size: 2,
    results,
    listings: ids.map((id) => ({ id })),
    price_min: 0,
    price_max: 0,
    fuzzy: false,
  } as unknown as ListingListOKResponse;
}

const pages: Record<string, string[]> = {
  "1": ["a", "b"],
  "2": ["b", "c"],
  "3": ["d"],
};

function setup(params: ListingListParams = {}, cache = new Map()) {
  const wrapper = ({ children }: PropsWithChildren) => (
    <SWRConfig
      value={{
        provider: () => cache,
        keepPreviousData: true,
        dedupingInterval: 0,
        shouldRetryOnError: false,
      }}
    >
      {children}
    </SWRConfig>
  );
  return renderHook((p: ListingListParams) => useInfiniteListings(p), {
    wrapper,
    initialProps: params,
  });
}

describe("useInfiniteListings", () => {
  beforeEach(() => {
    list.mockImplementation(async (params) => {
      const page = params?.page ?? "1";
      return result(Number(page), pages[page]!);
    });
  });

  it("appends pages without repeating listings until the last one", async () => {
    const { result: hook } = setup();
    expect(hook.current.pending).toBe(true);

    await waitFor(() => expect(hook.current.canLoadMore).toBe(true));
    expect(hook.current.pending).toBe(false);
    expect(hook.current.remaining).toBe(3);

    act(() => void hook.current.loadMore());
    expect(hook.current.canLoadMore).toBe(false);
    await waitFor(() =>
      expect(hook.current.listings.map((l) => l.id)).toEqual(["a", "b", "c"]),
    );

    act(() => void hook.current.loadMore());
    await waitFor(() => expect(hook.current.hasMore).toBe(false));
    expect(hook.current.listings.map((l) => l.id)).toEqual([
      "a",
      "b",
      "c",
      "d",
    ]);
  });

  it("keeps the loaded listings when the next page fails and retries", async () => {
    const { result: hook } = setup();
    await waitFor(() => expect(hook.current.canLoadMore).toBe(true));

    list.mockRejectedValue(new Error("offline"));
    act(() => void hook.current.loadMore().catch(() => {}));
    await waitFor(() => expect(hook.current.moreFailed).toBe(true));
    expect(hook.current.failed).toBe(false);
    expect(hook.current.listings).toHaveLength(2);

    list.mockImplementation(async (params) => {
      const page = params?.page ?? "1";
      return result(Number(page), pages[page]!);
    });
    act(() => void hook.current.loadMore());
    await waitFor(() => expect(hook.current.listings).toHaveLength(3));
    expect(hook.current.moreFailed).toBe(false);
  });

  it("shows the skeleton when a filter change takes longer", async () => {
    const { result: hook, rerender } = setup();
    await waitFor(() => expect(hook.current.canLoadMore).toBe(true));

    let finish = (_: ListingListOKResponse) => {};
    list.mockImplementation(() => new Promise((resolve) => (finish = resolve)));
    rerender({ category: "books" });

    expect(hook.current.outdated).toBe(true);
    expect(hook.current.pending).toBe(false);
    await waitFor(() => expect(hook.current.pending).toBe(true));

    await act(async () => finish(result(1, ["x"], 1, 1)));
    await waitFor(() => expect(hook.current.pending).toBe(false));
    expect(hook.current.listings.map((l) => l.id)).toEqual(["x"]);
  });

  it("restores all loaded pages when coming back", async () => {
    const cache = new Map();
    const first = setup({}, cache);
    await waitFor(() => expect(first.result.current.canLoadMore).toBe(true));
    act(() => void first.result.current.loadMore());
    await waitFor(() => expect(first.result.current.listings).toHaveLength(3));
    first.unmount();

    const second = setup({}, cache);
    expect(second.result.current.pending).toBe(false);
    expect(second.result.current.listings).toHaveLength(3);
  });
});
