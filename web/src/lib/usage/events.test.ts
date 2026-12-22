import { test } from "uvu";
import * as assert from "uvu/assert";

import { VisibleTimer, classifyLink, externalReferrer } from "./events";

const PAGE = "https://forum.example/t/1";
const API = "https://api.example";

test("only counts the time a page is visible", () => {
  const timer = new VisibleTimer();
  timer.start(0);
  timer.pause(3_000);
  timer.start(10_000);
  assert.is(timer.take(12_000), 5_000);
  assert.is(timer.take(13_000), 1_000);
  timer.pause(14_000);
  assert.is(timer.take(99_000), 1_000);
  assert.is(timer.take(100_000), 0);
});

test("tells apart outbound links, files and own pages", () => {
  const link = (href: string, download = false) =>
    classifyLink(href, download, PAGE, API);

  assert.equal(link("https://www.amboss.com/de?token=x"), {
    t: "outbound",
    u: "www.amboss.com",
  });
  assert.equal(link(`${API}/api/assets/abc-skript.pdf?filename=x`), {
    t: "file_preview",
    u: "/api/assets/abc-skript.pdf",
  });
  assert.equal(link("/api/drive/folders/a/files/b", true), {
    t: "file_download",
    u: "/api/drive/folders/a/files/b",
  });
  assert.is(link("/tags"), undefined);
  assert.is(link("mailto:a@example.org"), undefined);
});

test("keeps only the host of other sites as referrer", () => {
  assert.is(
    externalReferrer("https://www.google.com/search?q=geheim", PAGE),
    "www.google.com",
  );
  assert.is(externalReferrer("https://forum.example/", PAGE), undefined);
  assert.is(externalReferrer("", PAGE), undefined);
});

test.run();
