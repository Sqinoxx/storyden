import { test } from "uvu";
import * as assert from "uvu/assert";

import type { Account } from "@/api/openapi-schema";

import { canSeeExamProtocols } from "./visibility";

const withPerms = (...permissions: string[]) =>
  ({ roles: [{ permissions }] }) as unknown as Account;

test("beta is limited to admins and exam protocol managers", () => {
  assert.is(canSeeExamProtocols(false, undefined), false);
  assert.is(canSeeExamProtocols(false, withPerms("CREATE_POST")), false);
  assert.is(canSeeExamProtocols(undefined, withPerms("CREATE_POST")), false);
  assert.is(canSeeExamProtocols(false, withPerms("ADMINISTRATOR")), true);
  assert.is(
    canSeeExamProtocols(false, withPerms("MANAGE_EXAM_PROTOCOLS")),
    true,
  );
});

test("enabled opens it to signed-in members", () => {
  assert.is(canSeeExamProtocols(true, withPerms("CREATE_POST")), true);
  assert.is(canSeeExamProtocols(true, undefined), false);
});

test.run();
