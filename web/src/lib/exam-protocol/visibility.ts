import { Account, Permission } from "@/api/openapi-schema";
import { hasPermission } from "@/utils/permissions";

export function canManageExamProtocols(session: Account | undefined) {
  return hasPermission(session, Permission.MANAGE_EXAM_PROTOCOLS);
}

export function canSeeExamProtocols(
  enabled: boolean | undefined,
  session: Account | undefined,
) {
  return (!!session && enabled === true) || canManageExamProtocols(session);
}
