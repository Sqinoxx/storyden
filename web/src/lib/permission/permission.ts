import { useMemo } from "react";
import { z } from "zod";

import { Permission } from "@/api/openapi-schema";
import { Translations, useTranslation } from "@/lib/i18n";

export const PermissionSchema = z.nativeEnum(Permission);

export type PermissionDetail = {
  value: Permission;
  name: string;
  description: string;
};

const allPermissions = Object.values(Permission);
const permissionSet = new Set<string>(allPermissions);

export function isPermission(value: string): value is Permission {
  return permissionSet.has(value);
}

export function getPermissionDetail(
  t: Translations,
  permission: Permission,
): PermissionDetail {
  const text = t.permissions.items[permission];
  return { value: permission, name: text.name, description: text.description };
}

export function buildPermissionList(
  t: Translations,
  ...permissions: Permission[]
): PermissionDetail[] {
  return permissions.map((p) => getPermissionDetail(t, p));
}

export function usePermissionDetail(permission: Permission): PermissionDetail {
  const t = useTranslation();
  return getPermissionDetail(t, permission);
}

export function usePermissionList(): PermissionDetail[] {
  const t = useTranslation();
  return useMemo(() => buildPermissionList(t, ...allPermissions), [t]);
}
