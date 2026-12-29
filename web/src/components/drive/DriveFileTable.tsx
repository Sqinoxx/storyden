"use client";

import { Download } from "lucide-react";
import { DragEvent, MouseEvent, useState } from "react";

import { DriveEntry } from "@/api/openapi-schema";
import { NativeSelect } from "@/components/marketplace/NativeSelect";
import { FilePreviewModal } from "@/components/post/FilePreviewModal";
import { FileTypeIcon } from "@/components/ui/FileTypeIcon/FileTypeIcon";
import { IconButton } from "@/components/ui/icon-button";
import { ArrowDownIcon, ArrowUpIcon } from "@/components/ui/icons/Arrow";
import * as Table from "@/components/ui/table";
import { useLanguage, useTranslation } from "@/lib/i18n";
import { Box, HStack, styled } from "@/styled-system/jsx";
import { downloadAsset } from "@/utils/asset";

import {
  DRIVE_SORT_KEYS,
  DriveSort,
  DriveSortKey,
  nextDriveSort,
} from "./arrange";
import { driveFileSize, driveKindLabel, driveModifiedAt } from "./format";
import { getDriveFileURL } from "./url";

type Props = {
  folderID: string;
  files: DriveEntry[];
  sort: DriveSort;
  onSort: (sort: DriveSort) => void;
};

export function DriveFileTable({ folderID, files, sort, onSort }: Props) {
  const t = useTranslation();
  const { language } = useLanguage();
  const [previewingID, setPreviewingID] = useState<string | undefined>();

  const previewable = files.filter((file) => file.previewable);
  const position = previewable.findIndex((file) => file.id === previewingID);
  const previewing = previewable[position];
  const previous = previewable[position - 1];
  const next = previewable[position + 1];

  async function handleDownload(file: DriveEntry) {
    await downloadAsset(
      getDriveFileURL(folderID, file.id, "attachment"),
      file.name,
      file.size,
    );
  }

  function handleOpen(file: DriveEntry) {
    if (file.previewable) {
      setPreviewingID(file.id);
    } else {
      handleDownload(file);
    }
  }

  function handleRowClick(
    e: MouseEvent<HTMLTableRowElement>,
    file: DriveEntry,
  ) {
    if ((e.target as Element).closest("button")) return;
    handleOpen(file);
  }

  function handleDragStart(
    e: DragEvent<HTMLTableRowElement>,
    file: DriveEntry,
  ) {
    const url = new URL(
      getDriveFileURL(folderID, file.id, "inline"),
      window.location.href,
    ).toString();

    e.dataTransfer.effectAllowed = "copy";
    e.dataTransfer.setData("text/uri-list", url);
    e.dataTransfer.setData("text/plain", url);
  }

  const header = { sort, onSort };

  return (
    <>
      <Table.Root size="sm" variant="plain" tableLayout="fixed">
        <Table.Head hideFrom="md">
          <Table.Row borderColor="border.subtle" _hover={{ bg: "transparent" }}>
            <Table.Header>
              <CompactSort {...header} />
            </Table.Header>
            <Table.Header w="14" />
          </Table.Row>
        </Table.Head>
        <Table.Head hideBelow="md">
          <Table.Row borderColor="border.subtle" _hover={{ bg: "transparent" }}>
            <SortHeader {...header} column="name" label={t.drive.name} />
            <SortHeader
              {...header}
              column="type"
              label={t.drive.type}
              w="32"
              hideBelow="lg"
            />
            <SortHeader
              {...header}
              column="size"
              label={t.drive.size}
              w="24"
            />
            <SortHeader
              {...header}
              column="modified"
              label={t.drive.modified}
              w="32"
            />
            <Table.Header w="14" />
          </Table.Row>
        </Table.Head>

        <Table.Body>
          {files.map((file) => {
            const size = driveFileSize(file.size, language);
            const modified = driveModifiedAt(file.modified_at, language);

            return (
              <Table.Row
                key={file.id}
                draggable
                cursor="pointer"
                borderColor="border.subtle"
                onClick={(e) => handleRowClick(e, file)}
                onDragStart={(e) => handleDragStart(e, file)}
              >
                <Table.Cell>
                  <HStack gap="3" minW="0">
                    <FileTypeIcon
                      mimeType={file.mime_type}
                      filename={file.name}
                      size={28}
                    />
                    <styled.span display="block" minW="0">
                      <styled.button
                        type="button"
                        display="block"
                        maxW="full"
                        textAlign="left"
                        cursor="pointer"
                        overflowWrap="anywhere"
                        lineClamp="2"
                        title={
                          file.previewable
                            ? t.drive.preview.replace("{name}", file.name)
                            : t.drive.download.replace("{name}", file.name)
                        }
                        onClick={() => handleOpen(file)}
                      >
                        {file.name}
                      </styled.button>
                      <styled.span
                        display="flex"
                        gap="3"
                        hideFrom="md"
                        color="fg.muted"
                        fontSize="xs"
                      >
                        {size && <span>{size}</span>}
                        {modified && <span>{modified}</span>}
                      </styled.span>
                    </styled.span>
                  </HStack>
                </Table.Cell>

                <Table.Cell color="fg.muted" hideBelow="lg">
                  {driveKindLabel(t, file.mime_type, false)}
                </Table.Cell>

                <Table.Cell
                  color="fg.muted"
                  fontVariantNumeric="tabular-nums"
                  hideBelow="md"
                >
                  {size}
                </Table.Cell>

                <Table.Cell
                  color="fg.muted"
                  fontVariantNumeric="tabular-nums"
                  hideBelow="md"
                >
                  {modified}
                </Table.Cell>

                <Table.Cell>
                  <IconButton
                    type="button"
                    size="sm"
                    variant="ghost"
                    color="fg.muted"
                    aria-label={t.drive.download.replace("{name}", file.name)}
                    title={t.filePreview.download}
                    onClick={() => handleDownload(file)}
                  >
                    <Download size={16} />
                  </IconButton>
                </Table.Cell>
              </Table.Row>
            );
          })}
        </Table.Body>
      </Table.Root>

      {previewing && (
        <FilePreviewModal
          url={getDriveFileURL(folderID, previewing.id, "inline")}
          displayName={previewing.name}
          mimeType={previewing.mime_type}
          onClose={() => setPreviewingID(undefined)}
          onDownload={() => handleDownload(previewing)}
          onPrevious={previous && (() => setPreviewingID(previous.id))}
          onNext={next && (() => setPreviewingID(next.id))}
        />
      )}
    </>
  );
}

function CompactSort({ sort, onSort }: Pick<Props, "sort" | "onSort">) {
  const t = useTranslation();
  const Icon = sort.descending ? ArrowDownIcon : ArrowUpIcon;

  return (
    <HStack gap="1">
      <Box w="32">
        <NativeSelect
          aria-label={t.drive.sortBy}
          value={sort.key}
          options={DRIVE_SORT_KEYS.map((key) => ({
            value: key,
            label: t.drive[key],
          }))}
          onChange={(e) =>
            onSort(nextDriveSort(sort, e.target.value as DriveSortKey))
          }
        />
      </Box>
      <IconButton
        type="button"
        size="md"
        variant="ghost"
        aria-label={t.drive.reverseOrder}
        title={t.drive.reverseOrder}
        onClick={() => onSort({ ...sort, descending: !sort.descending })}
      >
        <Icon width="4" height="4" />
      </IconButton>
    </HStack>
  );
}

type SortHeaderProps = Pick<Props, "sort" | "onSort"> &
  Omit<Table.HeaderProps, "onSelect"> & {
    column: DriveSortKey;
    label: string;
  };

function SortHeader({
  sort,
  onSort,
  column,
  label,
  ...props
}: SortHeaderProps) {
  const active = sort.key === column;
  const Icon = sort.descending ? ArrowDownIcon : ArrowUpIcon;

  return (
    <Table.Header
      aria-sort={
        active ? (sort.descending ? "descending" : "ascending") : undefined
      }
      {...props}
    >
      <styled.button
        type="button"
        display="inline-flex"
        alignItems="center"
        gap="1"
        cursor="pointer"
        color={active ? "fg.default" : "fg.muted"}
        _hover={{ color: "fg.default" }}
        onClick={() => onSort(nextDriveSort(sort, column))}
      >
        {label}
        {active && <Icon width="3.5" height="3.5" />}
      </styled.button>
    </Table.Header>
  );
}
