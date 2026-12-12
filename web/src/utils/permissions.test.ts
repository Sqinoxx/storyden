import { test } from "uvu";
import * as assert from "uvu/assert";

import type { Account } from "@/api/openapi-schema";
import { Permission } from "@/api/openapi-schema";

import {
  canAccessAdminArea,
  hasPermission,
  hasPermissionOr,
  isModeratorOrAdmin,
} from "./permissions";

function accountWithPermissions(...permissions: string[]): Account {
  return {
    id: "acc_1",
    roles: [
      {
        id: "role_1",
        permissions,
      },
    ],
  } as unknown as Account;
}

test("hasPermission returns false without account", () => {
  assert.not.ok(hasPermission(undefined, Permission.MANAGE_POSTS));
});

test("hasPermission checks permissions across roles", () => {
  const account = {
    id: "acc_1",
    roles: [
      { id: "role_1", permissions: [Permission.READ_PROFILE] },
      { id: "role_2", permissions: [Permission.MANAGE_POSTS] },
    ],
  } as unknown as Account;

  assert.ok(hasPermission(account, Permission.MANAGE_POSTS));
  assert.not.ok(hasPermission(account, Permission.MANAGE_SETTINGS));
});

test("hasPermission grants all when account has ADMINISTRATOR", () => {
  const account = accountWithPermissions(Permission.ADMINISTRATOR);
  assert.ok(hasPermission(account, Permission.MANAGE_SETTINGS));
  assert.ok(hasPermission(account, Permission.MANAGE_POSTS));
});

test("hasPermissionOr returns true from fallback when no permission", () => {
  const account = accountWithPermissions(Permission.READ_PROFILE);
  const result = hasPermissionOr(account, () => true, Permission.MANAGE_POSTS);
  assert.ok(result);
});

test("hasPermissionOr returns false without account even if fallback true", () => {
  assert.not.ok(
    hasPermissionOr(undefined, () => true, Permission.MANAGE_POSTS),
  );
});

test("isModeratorOrAdmin checks for admin or moderator permissions", () => {
  const user = accountWithPermissions(
    Permission.READ_PROFILE,
    Permission.CREATE_POST,
  );
  const mod = accountWithPermissions(Permission.MANAGE_POSTS);
  const admin = accountWithPermissions(Permission.ADMINISTRATOR);

  assert.not.ok(isModeratorOrAdmin(undefined));
  assert.not.ok(isModeratorOrAdmin(user));
  assert.ok(isModeratorOrAdmin(mod));
  assert.ok(isModeratorOrAdmin(admin));
});

test("hasPermission grants narrower permissions through their parent", () => {
  const settings = accountWithPermissions(Permission.MANAGE_SETTINGS);

  assert.ok(hasPermission(settings, Permission.MANAGE_DRIVE));
  assert.ok(hasPermission(settings, Permission.MANAGE_MARKET_SETTINGS));
  assert.ok(hasPermission(settings, Permission.MANAGE_ANNOUNCEMENTS));
  assert.not.ok(hasPermission(settings, Permission.VIEW_AUDIT_LOG));

  const access = accountWithPermissions(Permission.MANAGE_ACCESS);
  assert.ok(hasPermission(access, Permission.MANAGE_ACCESS_MEMBERS));
});

test("hasPermission does not grant a parent through its child", () => {
  const market = accountWithPermissions(Permission.MANAGE_MARKET_SETTINGS);

  assert.ok(hasPermission(market, Permission.MANAGE_MARKET_SETTINGS));
  assert.not.ok(hasPermission(market, Permission.MANAGE_SETTINGS));
  assert.not.ok(hasPermission(market, Permission.MANAGE_DRIVE));
});

test("canAccessAdminArea accepts any admin area permission", () => {
  assert.not.ok(canAccessAdminArea(undefined));
  assert.not.ok(
    canAccessAdminArea(accountWithPermissions(Permission.MANAGE_POSTS)),
  );
  assert.ok(
    canAccessAdminArea(accountWithPermissions(Permission.MANAGE_EXAM_SETTINGS)),
  );
  assert.ok(
    canAccessAdminArea(accountWithPermissions(Permission.VIEW_AUDIT_LOG)),
  );
  assert.ok(
    canAccessAdminArea(accountWithPermissions(Permission.MANAGE_FEEDBACK)),
  );
  assert.ok(
    canAccessAdminArea(accountWithPermissions(Permission.ADMINISTRATOR)),
  );
});

test.run();
