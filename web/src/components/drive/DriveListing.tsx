"use client";

import { useState } from "react";

import { DriveEntry } from "@/api/openapi-schema";
import { Button } from "@/components/ui/button";
import { IconButton } from "@/components/ui/icon-button";
import { CloseIcon } from "@/components/ui/icons/Close";
import { SearchIcon } from "@/components/ui/icons/Search";
import { Input } from "@/components/ui/input";
import { useTranslation } from "@/lib/i18n";
import { Box, LStack, styled } from "@/styled-system/jsx";

import { DriveFileTable } from "./DriveFileTable";
import { DriveSubfolderGrid } from "./DriveFolderGrid";
import {
  DEFAULT_DRIVE_SORT,
  filterDriveEntries,
  sortDriveEntries,
} from "./arrange";
import { useDriveSort } from "./useDriveSort";

const SEARCH_FROM = 8;

type Props = {
  folderID: string;
  entries: DriveEntry[];
};

export function DriveListing({ folderID, entries }: Props) {
  const t = useTranslation();
  const [query, setQuery] = useState("");
  const [sort, setSort] = useDriveSort();

  const matches = filterDriveEntries(entries, query);
  const folders = sortDriveEntries(
    matches.filter((entry) => entry.is_folder),
    DEFAULT_DRIVE_SORT,
  );
  const files = sortDriveEntries(
    matches.filter((entry) => !entry.is_folder),
    sort,
  );

  return (
    <LStack gap="5">
      {entries.length >= SEARCH_FROM && (
        <SearchField
          label={t.drive.search}
          clearLabel={t.drive.clearSearch}
          value={query}
          onChange={setQuery}
        />
      )}

      {folders.length > 0 && (
        <DriveSubfolderGrid folderID={folderID} folders={folders} />
      )}

      {files.length > 0 && (
        <DriveFileTable
          folderID={folderID}
          files={files}
          sort={sort}
          onSort={setSort}
        />
      )}

      {matches.length === 0 && (
        <LStack gap="3" py="6" alignItems="center" textAlign="center">
          <styled.p color="fg.muted" overflowWrap="anywhere">
            {t.drive.noMatches.replace("{query}", () => query.trim())}
          </styled.p>
          <Button
            type="button"
            size="sm"
            variant="subtle"
            onClick={() => setQuery("")}
          >
            {t.drive.clearSearch}
          </Button>
        </LStack>
      )}
    </LStack>
  );
}

type SearchFieldProps = {
  label: string;
  clearLabel: string;
  value: string;
  onChange: (value: string) => void;
};

function SearchField({
  label,
  clearLabel,
  value,
  onChange,
}: SearchFieldProps) {
  return (
    <Box position="relative" w="full" role="search">
      <Box
        position="absolute"
        left="3"
        top="0"
        h="full"
        display="flex"
        alignItems="center"
        color="fg.subtle"
        pointerEvents="none"
      >
        <SearchIcon width="4" height="4" />
      </Box>
      <Input
        type="text"
        enterKeyHint="search"
        autoComplete="off"
        aria-label={label}
        placeholder={label}
        h={{ base: "10", md: "9" }}
        pl="9"
        pr="9"
        fontSize={{ base: "md", md: "sm" }}
        value={value}
        onChange={(e) => onChange(e.target.value)}
        onKeyDown={(e) => {
          if (e.key === "Escape") onChange("");
        }}
      />
      {value && (
        <Box
          position="absolute"
          right="1"
          top="0"
          h="full"
          display="flex"
          alignItems="center"
        >
          <IconButton
            type="button"
            size="xs"
            variant="ghost"
            aria-label={clearLabel}
            onClick={() => onChange("")}
          >
            <CloseIcon width="4" height="4" />
          </IconButton>
        </Box>
      )}
    </Box>
  );
}
