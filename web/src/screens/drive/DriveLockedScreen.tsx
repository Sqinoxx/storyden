"use client";

import { DriveFolder } from "@/api/openapi-schema";
import { LockedContentNotice } from "@/components/access/AccessPassCard";
import { DriveHeader } from "@/components/drive/DriveHeader";
import { LStack } from "@/styled-system/jsx";

type Props = {
  folder: DriveFolder;
};

export function DriveLockedScreen({ folder }: Props) {
  const passes = folder.access?.passes ?? [];

  return (
    <LStack gap="5">
      <DriveHeader folder={folder} />
      <LockedContentNotice
        passIDs={passes.map((p) => p.id)}
        fallbackNames={passes.map((p) => p.name)}
      />
    </LStack>
  );
}
