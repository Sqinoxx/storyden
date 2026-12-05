import { test } from "uvu";
import * as assert from "uvu/assert";

import { Permission } from "@/api/openapi-schema";
import { de } from "@/lib/i18n/translations/de";
import { en } from "@/lib/i18n/translations/en";

import {
  PermissionGroups,
  PermissionParent,
  expandPermissions,
  permissionChildren,
} from "./hierarchy";

test("every permission belongs to exactly one group", () => {
  const grouped = PermissionGroups.flatMap((g) => g.permissions);

  assert.equal(new Set(grouped).size, grouped.length);
  assert.equal(new Set(grouped), new Set(Object.values(Permission)));
});

test("children are listed in the same group as their parent", () => {
  for (const [child, parent] of Object.entries(PermissionParent)) {
    const group = PermissionGroups.find((g) =>
      g.permissions.includes(parent as Permission),
    );
    assert.ok(group?.permissions.includes(child as Permission), child);
  }
});

test("hierarchy is one level deep", () => {
  for (const parent of Object.values(PermissionParent)) {
    assert.is(PermissionParent[parent as Permission], undefined, parent);
  }
});

test("expandPermissions adds children of held parents only", () => {
  const expanded = expandPermissions([Permission.MANAGE_SETTINGS]);

  for (const child of permissionChildren(Permission.MANAGE_SETTINGS)) {
    assert.ok(expanded.has(child), child);
  }
  assert.not.ok(expanded.has(Permission.MANAGE_ACCESS));
  assert.not.ok(
    expandPermissions([Permission.MANAGE_DRIVE]).has(
      Permission.MANAGE_SETTINGS,
    ),
  );
});

test("every permission and group has German and English text", () => {
  for (const p of Object.values(Permission)) {
    assert.ok(en.permissions.items[p].name, p);
    assert.ok(de.permissions.items[p].name, p);
    assert.ok(de.permissions.items[p].description, p);
  }
  for (const g of PermissionGroups) {
    assert.ok(en.permissions.groups[g.key], g.key);
    assert.ok(de.permissions.groups[g.key], g.key);
  }
});

test.run();
