"use client";

import { Permission } from "@/api/openapi-schema";
import { useSession } from "@/auth";
import { useOpenRequests } from "@/components/access/manage/RequestsTab";
import { AccessIcon } from "@/components/ui/icons/Access";
import { Badge } from "@/components/ui/badge";
import { LinkButtonStyleProps } from "@/components/ui/link-button";
import { useAccessPasses } from "@/lib/access/useAccess";
import { useTranslation } from "@/lib/i18n";
import { hasPermission } from "@/utils/permissions";

import { Anchor, AnchorProps } from "./Anchor";

export const AccessID = "access";
export const AccessRoute = "/access";

export function useHasAccessPasses() {
  const session = useSession();
  const { passes } = useAccessPasses();
  return (
    passes.length > 0 ||
    hasPermission(
      session,
      Permission.MANAGE_ACCESS,
      Permission.CREATE_ACCESS_PASS,
    )
  );
}

// Managers see the number of members waiting for their payment to be
// confirmed, so open requests do not sit unnoticed.
export function AccessAnchor(props: AnchorProps & LinkButtonStyleProps) {
  const t = useTranslation();
  const session = useSession();
  const canManage = hasPermission(session, Permission.MANAGE_ACCESS);
  const { data } = useOpenRequests(canManage);
  const open = data?.grants.length ?? 0;

  return (
    <Anchor
      id={AccessID}
      route={AccessRoute}
      label={t.nav.access}
      icon={<AccessIcon />}
      {...props}
    >
      {open > 0 && (
        <Badge
          size="sm"
          variant="solid"
          aria-label={`${open} ${t.access.manage.tabRequests}`}
        >
          {open}
        </Badge>
      )}
    </Anchor>
  );
}
