import { Badge } from "@/components/ui/badge";
import { useRoleDisplayName } from "@/lib/role/display-name";

import { badgeColourCSS } from "../colours";

type RoleRef = {
  id?: string;
  name: string;
  colour: string;
};

export type Props = {
  role: RoleRef;
};

export function RoleBadge({ role }: Props) {
  const cssVars = badgeColourCSS(role.colour);
  const name = useRoleDisplayName(role);

  return (
    <Badge
      size="sm"
      style={cssVars}
      bgColor="colorPalette.bg"
      borderColor="colorPalette.border"
      color="colorPalette.fg"
    >
      {name}
    </Badge>
  );
}
