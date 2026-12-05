import { Identifier } from "@/api/openapi-schema";
import { useTranslation } from "@/lib/i18n";

import { isAdminRole, isGuestRole, isMemberRole } from "./defaults";

const codeDefaultNames = {
  member: "Member",
  guest: "Guest",
  admin: "Admin",
} as const;

type RoleLike = { id?: Identifier; name: string };

function defaultKey(role: RoleLike): keyof typeof codeDefaultNames | undefined {
  if (!role.id) return undefined;
  const ref = { id: role.id };
  if (isMemberRole(ref)) return "member";
  if (isGuestRole(ref)) return "guest";
  if (isAdminRole(ref)) return "admin";
  return undefined;
}

export function useRoleDisplayName(role: RoleLike): string {
  const t = useTranslation();
  const key = defaultKey(role);
  if (key && role.name === codeDefaultNames[key]) {
    return t.roles.defaults[key];
  }
  return role.name;
}
