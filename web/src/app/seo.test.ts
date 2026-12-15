import { test } from "uvu";
import * as assert from "uvu/assert";

import robots from "./robots";
import sitemap from "./sitemap";

process.env["NEXT_PUBLIC_WEB_ADDRESS"] = "https://unidentists.de";

test("sitemap lists public pages on the configured web address", () => {
  const urls = sitemap().map((e) => e.url);
  assert.equal(urls, [
    "https://unidentists.de/",
    "https://unidentists.de/impressum",
  ]);
});

test("robots points crawlers to the sitemap", () => {
  assert.is(robots().sitemap, "https://unidentists.de/sitemap.xml");
});

test.run();
