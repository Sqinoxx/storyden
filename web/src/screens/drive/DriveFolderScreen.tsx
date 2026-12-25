"use client";

import { Folder } from "lucide-react";

import { DriveHeader } from "@/components/drive/DriveHeader";
import { DriveListing } from "@/components/drive/DriveListing";
import { EmptyState } from "@/components/site/EmptyState";
import { Unready } from "@/components/site/Unready";
import { useTranslation } from "@/lib/i18n";
import { HStack, LStack } from "@/styled-system/jsx";

import { Props, useDriveFolderScreen } from "./useDriveFolderScreen";

export function DriveFolderScreen(props: Props) {
  const t = useTranslation();
  const { ready, data, error } = useDriveFolderScreen(props);

  if (!ready) return <Unready error={error} />;

  const folderCount = data.entries.filter((entry) => entry.is_folder).length;
  const fileCount = data.entries.length - folderCount;

  return (
    <LStack gap="5">
      <DriveHeader
        folder={data.folder}
        breadcrumbs={data.breadcrumbs}
        summary={
          data.entries.length > 0 && (
            <HStack gap="4">
              {folderCount > 0 && (
                <span>
                  {count(t.drive.folderCountOne, t.drive.folderCount, folderCount)}
                </span>
              )}
              {fileCount > 0 && (
                <span>
                  {count(t.drive.fileCountOne, t.drive.fileCount, fileCount)}
                </span>
              )}
            </HStack>
          )
        }
      />

      {data.entries.length === 0 ? (
        <EmptyState icon={<Folder />} hideContributionLabel w="full">
          <p>{t.drive.emptyFolder}</p>
        </EmptyState>
      ) : (
        <DriveListing
          key={props.childID ?? props.folderID}
          folderID={data.folder.id}
          entries={data.entries}
        />
      )}
    </LStack>
  );
}

function count(one: string, many: string, value: number) {
  return value === 1 ? one : many.replace("{count}", String(value));
}
