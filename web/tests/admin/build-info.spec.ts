import { expect, test } from "@playwright/test";

import { createAdmin } from "../access_key_admin_assignment";
import { PASSWORD, login, unique } from "../helpers";

test("admin sees the runtime build info in the account menu", async ({
  page,
}) => {
  const handle = unique("build-admin");

  await createAdmin(page.context(), handle, PASSWORD);
  await login(page, handle);

  await page.getByRole("button", { name: "Account menu" }).click();
  await expect(page.getByTestId("build-info").first()).toHaveText(
    "Build 4242 · e2e1234 · 2026-12-24",
  );
});
