import { test } from "uvu";
import * as assert from "uvu/assert";

import { DefaultFrontendConfig, FrontendConfigurationSchema } from "./settings";
import {
  DefaultSpotlightConfig,
  spotlightConfig,
  spotlightStorageId,
} from "./spotlights";

test("first round keeps the original storage id", () => {
  assert.is(spotlightStorageId("marketplace", 1), "marketplace-2026-12");
});

test("later rounds get their own storage id", () => {
  assert.is(spotlightStorageId("marketplace", 3), "marketplace-2026-12:v3");
});

test("unconfigured targets fall back to defaults", () => {
  assert.equal(spotlightConfig({}, "marketplace"), DefaultSpotlightConfig);
  assert.equal(spotlightConfig(undefined, "marketplace"), DefaultSpotlightConfig);
});

test("metadata without spotlights parses to an empty map", () => {
  const { spotlights: _, ...withoutSpotlights } = DefaultFrontendConfig;
  const parsed = FrontendConfigurationSchema.parse(withoutSpotlights);
  assert.equal(parsed.spotlights, {});
});

test("partial spotlight config gets defaults", () => {
  const parsed = FrontendConfigurationSchema.parse({
    ...DefaultFrontendConfig,
    spotlights: { marketplace: { title: "Hallo" } },
  });
  assert.equal(parsed.spotlights["marketplace"], {
    ...DefaultSpotlightConfig,
    title: "Hallo",
  });
});

test.run();
