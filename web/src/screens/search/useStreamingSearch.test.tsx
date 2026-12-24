import { act, renderHook, waitFor } from "@testing-library/react";
import { PropsWithChildren } from "react";
import { SWRConfig } from "swr";
import { beforeEach, describe, expect, it, vi } from "vitest";

import { useStreamingSearch } from "./useStreamingSearch";

const encoder = new TextEncoder();

function controlledResponse() {
  let controller!: ReadableStreamDefaultController<Uint8Array>;
  const body = new ReadableStream<Uint8Array>({
    start: (c) => {
      controller = c;
    },
  });
  return {
    response: new Response(body, {
      headers: { "content-type": "text/event-stream" },
    }),
    push: (text: string) => controller.enqueue(encoder.encode(text)),
    close: () => controller.close(),
  };
}

function results(...ids: string[]) {
  return `event: results\ndata: ${JSON.stringify({
    items: ids.map((id) => ({ ref: { id } })),
  })}\n\n`;
}

function wrapper({ children }: PropsWithChildren) {
  return (
    <SWRConfig value={{ provider: () => new Map(), shouldRetryOnError: false }}>
      {children}
    </SWRConfig>
  );
}

function ids(r: ReturnType<typeof useStreamingSearch>) {
  return r.results?.items.map((i) => i.ref.id);
}

describe("useStreamingSearch", () => {
  let stream: ReturnType<typeof controlledResponse>;

  beforeEach(() => {
    stream = controlledResponse();
    vi.stubGlobal(
      "fetch",
      vi.fn(async () => stream.response),
    );
  });

  it("shows results before the search is finished", async () => {
    const { result } = renderHook(
      () => useStreamingSearch({ q: "nerven" }, true),
      { wrapper },
    );
    expect(result.current.isSearching).toBe(true);
    expect(result.current.results).toBeUndefined();

    const first = results("a");
    await act(async () => {
      stream.push(first.slice(0, 20));
      stream.push(first.slice(20));
    });
    await waitFor(() => expect(ids(result.current)).toEqual(["a"]));
    expect(result.current.isSearching).toBe(true);

    await act(async () => stream.push(results("a", "b")));
    await waitFor(() => expect(ids(result.current)).toEqual(["a", "b"]));

    await act(async () => stream.push("event: done\ndata: {}\n\n"));
    await waitFor(() => expect(result.current.isSearching).toBe(false));
    expect(ids(result.current)).toEqual(["a", "b"]);
  });

  it("keeps what arrived when the connection breaks", async () => {
    const { result } = renderHook(
      () => useStreamingSearch({ q: "nerven" }, true),
      { wrapper },
    );

    await act(async () => stream.push(results("a")));
    await act(async () => stream.close());

    await waitFor(() => expect(result.current.isSearching).toBe(false));
    expect(ids(result.current)).toEqual(["a"]);
    expect(result.current.error).toBeUndefined();
  });

  it("reports an error when nothing arrived", async () => {
    const { result } = renderHook(
      () => useStreamingSearch({ q: "nerven" }, true),
      { wrapper },
    );

    await act(async () => stream.push("event: error\ndata: {}\n\n"));
    await waitFor(() => expect(result.current.error).toBeDefined());
    expect(result.current.isSearching).toBe(false);
  });

  it("drops results of the previous query", async () => {
    const { result, rerender } = renderHook(
      ({ q }) => useStreamingSearch({ q }, true),
      { wrapper, initialProps: { q: "nerven" } },
    );
    await act(async () => stream.push(results("a")));
    await waitFor(() => expect(ids(result.current)).toEqual(["a"]));

    const previous = stream;
    stream = controlledResponse();
    rerender({ q: "muskeln" });
    expect(result.current.results).toBeUndefined();

    await act(async () => stream.push(results("m")));
    await waitFor(() => expect(ids(result.current)).toEqual(["m"]));

    await act(async () => previous.push(results("a", "b")));
    expect(ids(result.current)).not.toEqual(["a", "b"]);
  });
});
