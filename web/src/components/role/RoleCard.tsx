import { ReactNode } from "react";

import { Role } from "@/api/openapi-schema";
import { Heading } from "@/components/ui/heading";
import { useTranslation } from "@/lib/i18n";
import { isDefaultRole, isStoredDefaultRole } from "@/lib/role/defaults";
import { useRoleDisplayName } from "@/lib/role/display-name";
import { css } from "@/styled-system/css";
import { CardBox, HStack, WStack } from "@/styled-system/jsx";

import { Badge } from "../ui/badge";

import { PermissionSummary } from "./PermissionList";
import { RoleEditModalTrigger } from "./RoleEdit/RoleEditModal";
import { badgeColourCSS } from "./colours";

type Props = {
  role: Role;
  editable?: boolean;
  dragHandle?: ReactNode;
};

export function RoleCard({ role, editable, dragHandle }: Props) {
  const t = useTranslation();
  const cssVars = badgeColourCSS(role.colour);
  const name = useRoleDisplayName(role);

  const isDefault = isDefaultRole(role);
  const isCustomDefault = isStoredDefaultRole(role);

  return (
    <CardBox
      className={css({
        borderColor: "colorPalette.fg",
        display: "flex",
        gap: "2",
      })}
      style={{
        ...cssVars,
        borderLeftWidth: "thick",
        borderLeftStyle: "solid",
      }}
    >
      <WStack alignItems="flex-start">
        <Heading>{name}</Heading>

        <HStack>
          {isDefault && (
            <>
              {isCustomDefault ? (
                <Badge size="sm">{t.roles.defaultCustom}</Badge>
              ) : (
                <Badge size="sm">{t.roles.default}</Badge>
              )}
            </>
          )}

          {dragHandle}
        </HStack>
      </WStack>

      <WStack alignItems="flex-end">
        <PermissionSummary permissions={role.permissions} />

        {editable && <RoleEditModalTrigger role={role} />}
      </WStack>
    </CardBox>
  );
}
