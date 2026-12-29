import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import { downloadAsset } from "./asset";
import {
  cancelDownload,
  deliverDownload,
  finishDownload,
  getDownloads,
  readDownload,
  saveBlob,
  shareDownload,
  startDownload,
  subscribeDownloads,
} from "./downloads";

vi.mock("@/lib/usage/usage", () => ({ trackUsage: vi.fn() }));

function response(chunks: string[], headers: Record<string, string> = {}) {
  const body = new ReadableStream<Uint8Array>({
    start(controller) {
      chunks.forEach((c) => controller.enqueue(new TextEncoder().encode(c)));
      controller.close();
    },
  });
  return new Response(body, { headers });
}

async function percentagesWhile(run: () => Promise<unknown>) {
  const seen = vi.fn();
  const unsubscribe = subscribeDownloads(() =>
    seen(getDownloads()[0]?.percent),
  );
  await run();
  unsubscribe();
  return seen.mock.calls.map(([percent]) => percent);
}

describe("downloads", () => {
  beforeEach(() => {
    vi.useFakeTimers({ toFake: ["setTimeout"] });
  });

  afterEach(() => {
    vi.runAllTimers();
    vi.useRealTimers();
    vi.unstubAllGlobals();
    expect(getDownloads()).toEqual([]);
  });

  it("refuses a second download of a running url", () => {
    const first = startDownload("/a", "a.pdf")!;
    expect(startDownload("/a", "a.pdf")).toBeUndefined();
    finishDownload(first.id, false);
  });

  it("keeps a finished download briefly and allows starting it again", () => {
    const first = startDownload("/b", "b.pdf")!;
    finishDownload(first.id, true);
    expect(getDownloads()).toMatchObject([{ url: "/b", done: true }]);
    const second = startDownload("/b", "b.pdf")!;
    finishDownload(second.id, false);
  });

  it("aborts a cancelled download", () => {
    const download = startDownload("/c", "c.zip")!;
    cancelDownload(download.id);
    expect(download.signal.aborted).toBe(true);
    expect(getDownloads()).toMatchObject([{ cancelled: true }]);
    finishDownload(download.id, true);
    expect(getDownloads()).toMatchObject([{ cancelled: true }]);
  });

  it("does not fall back to a direct download after cancelling", async () => {
    const click = vi
      .spyOn(HTMLAnchorElement.prototype, "click")
      .mockImplementation(() => {});
    vi.stubGlobal(
      "fetch",
      (_url: string, init: RequestInit) =>
        new Promise((_resolve, reject) => {
          init.signal!.addEventListener("abort", () => reject(new Error()));
        }),
    );

    const pending = downloadAsset("/d", "d.zip");
    cancelDownload(getDownloads()[0]!.id);
    await pending;

    expect(click).not.toHaveBeenCalled();
  });

  it("reports progress from Content-Length without reaching 100", async () => {
    const { id } = startDownload("/e", "e.zip")!;
    const percentages = await percentagesWhile(() =>
      readDownload(response(["12", "34"], { "Content-Length": "4" }), id),
    );
    expect(percentages).toEqual([50, 99]);
    finishDownload(id, false);
  });

  it("falls back to the expected size", async () => {
    const { id } = startDownload("/f", "f.zip")!;
    const percentages = await percentagesWhile(() =>
      readDownload(response(["1", "234"]), id, 4),
    );
    expect(percentages).toEqual([25, 99]);
    finishDownload(id, false);
  });

  it("stays indeterminate without any size", async () => {
    const { id } = startDownload("/g", "g.zip")!;
    const percentages = await percentagesWhile(() =>
      readDownload(response(["1234"]), id),
    );
    expect(percentages).toEqual([]);
    finishDownload(id, false);
  });
});

function stubDevice(userAgent: string, platform: string, touchPoints = 0) {
  vi.stubGlobal("navigator", {
    userAgent,
    platform,
    maxTouchPoints: touchPoints,
  });
}

describe("saveBlob", () => {
  const created = vi.fn((_blob: Blob) => "blob:saved");
  const revoked = vi.fn();
  const clicked: string[] = [];

  beforeEach(() => {
    vi.useFakeTimers({ toFake: ["setTimeout"] });
    URL.createObjectURL = created;
    URL.revokeObjectURL = revoked;
    vi.spyOn(HTMLAnchorElement.prototype, "click").mockImplementation(function (
      this: HTMLAnchorElement,
    ) {
      clicked.push(this.download);
    });
  });

  afterEach(() => {
    vi.useRealTimers();
    vi.unstubAllGlobals();
    vi.restoreAllMocks();
    created.mockClear();
    revoked.mockClear();
    clicked.length = 0;
  });

  const pdf = () => new Blob(["x"], { type: "application/pdf" });

  it.each([
    ["iPhone", "Mozilla/5.0 (iPhone)", "iPhone", 5],
    ["iPadOS", "Mozilla/5.0 (Macintosh)", "MacIntel", 5],
  ])("hides the type from %s so it is saved", (_, ua, platform, touch) => {
    stubDevice(ua, platform, touch);
    saveBlob(pdf(), "a.pdf");
    expect(created.mock.calls[0]![0].type).toBe("application/octet-stream");
    expect(clicked).toEqual(["a.pdf"]);
  });

  it("keeps the type elsewhere and revokes late", () => {
    stubDevice("Mozilla/5.0 (Windows NT 10.0)", "Win32");
    saveBlob(pdf(), "a.pdf");
    expect(created.mock.calls[0]![0].type).toBe("application/pdf");
    vi.advanceTimersByTime(1000);
    expect(revoked).not.toHaveBeenCalled();
    vi.runAllTimers();
    expect(revoked).toHaveBeenCalledWith("blob:saved");
  });
});

describe("home screen web app", () => {
  const share = vi.fn((_data: ShareData) => Promise.resolve());
  const clicked = vi.fn();

  beforeEach(() => {
    vi.useFakeTimers({ toFake: ["setTimeout"] });
    vi.stubGlobal("navigator", {
      userAgent: "Mozilla/5.0 (iPhone)",
      platform: "iPhone",
      maxTouchPoints: 5,
      standalone: true,
      canShare: () => true,
      share,
    });
    vi.spyOn(HTMLAnchorElement.prototype, "click").mockImplementation(clicked);
  });

  afterEach(() => {
    vi.runAllTimers();
    vi.useRealTimers();
    vi.unstubAllGlobals();
    vi.restoreAllMocks();
    share.mockClear();
    clicked.mockClear();
    expect(getDownloads()).toEqual([]);
  });

  const pdf = () => new Blob(["x"], { type: "application/pdf" });
  const failure = (name: string) => Object.assign(new Error(), { name });

  it("opens the share sheet with the real file", async () => {
    const { id } = startDownload("/s", "a.pdf")!;
    await deliverDownload(id, pdf(), "a.pdf");

    const [file] = share.mock.calls[0]![0].files!;
    expect([file!.name, file!.type]).toEqual(["a.pdf", "application/pdf"]);
    expect(clicked).not.toHaveBeenCalled();
    expect(getDownloads()).toMatchObject([{ done: true }]);
  });

  it("waits for another tap when the first one has expired", async () => {
    share.mockRejectedValueOnce(failure("NotAllowedError"));
    const { id } = startDownload("/t", "a.pdf")!;
    await deliverDownload(id, pdf(), "a.pdf");

    const [waiting] = getDownloads();
    expect(waiting!.file?.name).toBe("a.pdf");

    await shareDownload(id, waiting!.file!);
    expect(getDownloads()).toMatchObject([{ done: true }]);
  });

  it("drops the download when the share sheet is closed", async () => {
    share.mockRejectedValueOnce(failure("AbortError"));
    const { id } = startDownload("/u", "a.pdf")!;
    await deliverDownload(id, pdf(), "a.pdf");

    expect(getDownloads()).toEqual([]);
    expect(clicked).not.toHaveBeenCalled();
  });

  it("starts over when a waiting file is requested again", async () => {
    share.mockRejectedValueOnce(failure("NotAllowedError"));
    const { id } = startDownload("/v", "a.pdf")!;
    await deliverDownload(id, pdf(), "a.pdf");

    const second = startDownload("/v", "a.pdf")!;
    expect(getDownloads()).toMatchObject([{ id: second.id }]);
    finishDownload(second.id, false);
  });
});
