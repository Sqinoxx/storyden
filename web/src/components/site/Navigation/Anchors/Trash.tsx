"use client";

import { DeleteIcon } from "@/components/ui/icons/Delete";
import { useTranslation } from "@/lib/i18n";

import { MenuItem } from "./Anchor";

export const TrashID = "trash";
export const TrashRoute = "/trash";

export function TrashMenuItem() {
  const t = useTranslation();
  return (
    <MenuItem
      id={TrashID}
      route={TrashRoute}
      label={t.nav.trash}
      icon={<DeleteIcon />}
    />
  );
}
