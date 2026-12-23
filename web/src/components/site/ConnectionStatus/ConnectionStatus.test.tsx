import { act, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

async function advance(ms: number) {
  await act(async () => {
    await vi.advanceTimersByTimeAsync(ms);
  });
}

async function setup(...responses: (number | "down")[]) {
  const fetchMock = vi.fn(async () => {
    const next = responses.length > 1 ? responses.shift() : responses[0];
    if (next === "down") throw new TypeError("Failed to fetch");
    return new Response(null, { status: next });
  });
  vi.stubGlobal("fetch", fetchMock);

  vi.resetModules();
  const { reportConnectionProblem } = await import(
    "@/lib/connection/connection"
  );
  const { ConnectionStatus: Fresh } = await import("./ConnectionStatus");
  render(<Fresh />);
  act(() => reportConnectionProblem());
  await advance(1_000);

  return fetchMock;
}

describe("ConnectionStatus", () => {
  beforeEach(() => {
    vi.useFakeTimers();
    vi.spyOn(Math, "random").mockReturnValue(0);
  });

  afterEach(() => {
    vi.useRealTimers();
    vi.unstubAllGlobals();
  });

  it("stays hidden when the server answers the confirming probe", async () => {
    await setup(200);
    expect(screen.queryByRole("status")).toBeNull();
  });

  it("counts down, backs off and disappears after recovery", async () => {
    await setup("down", 502, 200);
    expect(screen.getByText("Neuer Versuch in 5 s")).toBeTruthy();

    await advance(2_000);
    expect(screen.getByText("Neuer Versuch in 3 s")).toBeTruthy();

    await advance(3_000);
    expect(screen.getByText("Neuer Versuch in 10 s")).toBeTruthy();

    await advance(10_000);
    expect(screen.getByText("Wieder verbunden")).toBeTruthy();

    await advance(2_500);
    expect(screen.queryByRole("status")).toBeNull();
  });

  it("retries immediately on request", async () => {
    const fetchMock = await setup("down", 200);
    fireEvent.click(screen.getByText("Jetzt versuchen"));
    await advance(0);
    expect(fetchMock).toHaveBeenCalledTimes(2);
    expect(screen.getByText("Wieder verbunden")).toBeTruthy();
  });
});
