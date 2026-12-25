"use client";

import { KeyRound, Lock, Users } from "lucide-react";
import { ComponentType, PropsWithChildren } from "react";

import { DriveEntry, DriveFolder } from "@/api/openapi-schema";
import { useTranslation } from "@/lib/i18n";
import { styled } from "@/styled-system/jsx";

import { DriveFolderTile } from "./DriveFolderTile";
import { getDriveFolderHref } from "./url";

export function DriveFolderGrid({ folders }: { folders: DriveFolder[] }) {
  return (
    <styled.ul
      display="grid"
      gridTemplateColumns="[repeat(auto-fill, minmax(min(100%, token(sizes.64)), 1fr))]"
      gap="4"
      w="full"
    >
      {folders.map((folder) => (
        <li key={folder.id}>
          <DriveFolderTile
            href={getDriveFolderHref(folder.id)}
            name={folder.name}
            locked={folder.access?.locked}
          >
            {folder.description && (
              <styled.span color="fg.muted" fontSize="sm" lineClamp="2">
                {folder.description}
              </styled.span>
            )}
            <FolderAudience folder={folder} />
          </DriveFolderTile>
        </li>
      ))}
    </styled.ul>
  );
}

export function DriveSubfolderGrid({
  folderID,
  folders,
}: {
  folderID: string;
  folders: DriveEntry[];
}) {
  const t = useTranslation();

  return (
    <styled.ul
      display="grid"
      gridTemplateColumns="[repeat(auto-fill, minmax(token(sizes.36), 1fr))]"
      gap="3"
      w="full"
      aria-label={t.drive.folders}
    >
      {folders.map((folder) => (
        <li key={folder.id}>
          <DriveFolderTile
            href={getDriveFolderHref(folderID, folder.id)}
            name={folder.name}
          />
        </li>
      ))}
    </styled.ul>
  );
}

function FolderAudience({ folder }: { folder: DriveFolder }) {
  const t = useTranslation();

  if (folder.access?.locked) {
    const passes = (folder.access.passes ?? []).map((p) => p.name).join(", ");
    return (
      <Hint icon={KeyRound} testID="drive-folder-locked-icon">
        {t.access.lockedPreview.replace("{pass}", passes)}
      </Hint>
    );
  }

  if (folder.visibility === "admin") {
    return <Hint icon={Lock}>{t.drive.adminsOnly}</Hint>;
  }

  if (folder.visibility === "member") {
    return <Hint icon={Users}>{t.drive.membersOnly}</Hint>;
  }

  return null;
}

function Hint({
  icon: Icon,
  testID,
  children,
}: PropsWithChildren<{
  icon: ComponentType<{ size?: number }>;
  testID?: string;
}>) {
  return (
    <styled.span
      display="flex"
      gap="1.5"
      mt="auto"
      pt="1"
      color="fg.muted"
      fontSize="xs"
    >
      <styled.span flexShrink="0" pt="0.5" data-testid={testID}>
        <Icon size={13} />
      </styled.span>
      <span>{children}</span>
    </styled.span>
  );
}
