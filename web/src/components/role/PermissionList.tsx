import { PermissionList } from "@/api/openapi-schema";
import * as Popover from "@/components/ui/popover";
import { useTranslation } from "@/lib/i18n";
import { Box, LStack } from "@/styled-system/jsx";

import { Button } from "../ui/button";

import { PermissionBadge } from "./PermissionBadge";

type Props = {
  permissions: PermissionList;
};

export function PermissionSummary({ permissions }: Props) {
  const t = useTranslation();
  const permissionCount = permissions.length;

  const permissionLabel = (
    permissionCount === 1
      ? t.roles.permissionCountOne
      : t.roles.permissionCountOther
  ).replace("{count}", String(permissionCount));

  return (
    <Popover.Root
      positioning={{
        slide: true,
        shift: 16,
      }}
    >
      <Popover.Trigger asChild>
        <Button size="xs" variant="link">
          {permissionLabel}
        </Button>
      </Popover.Trigger>
      <Popover.Positioner>
        <Popover.Content p="2" borderRadius="2xl">
          <Popover.Arrow>
            <Popover.ArrowTip />
          </Popover.Arrow>
          <Popover.Description>
            <LStack overflowY="scroll">
              {permissions.length > 0 ? (
                permissions.map((p) => (
                  <PermissionBadge key={p} permission={p} />
                ))
              ) : (
                <Box pl="4">
                  <p>{t.roles.noPermissions}</p>
                </Box>
              )}
            </LStack>
          </Popover.Description>
        </Popover.Content>
      </Popover.Positioner>
    </Popover.Root>
  );
}
