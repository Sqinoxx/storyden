"use client";

import { useRouter } from "next/navigation";
import { Fragment } from "react";

import { DatagraphAssetMatch } from "@/api/openapi-schema";
import { isPreviewableAsset } from "@/components/post/FilePreviewModal";
import { openAttachmentFocus } from "@/components/search/AttachmentFocus/attachmentFocus";
import { FileTypeIcon } from "@/components/ui/FileTypeIcon/FileTypeIcon";
import { useTranslation } from "@/lib/i18n";
import { HStack, LStack, styled } from "@/styled-system/jsx";
import { getCleanFilename } from "@/utils/asset";

type Props = {
  matches?: DatagraphAssetMatch[];
  query?: string;
  href?: string;
};

export function AssetMatchList({ matches, query, href }: Props) {
  if (!matches || matches.length === 0) return null;

  return (
    <LStack
      gap="2"
      w="full"
      borderTopWidth="thin"
      borderColor="border.subtle"
      pt="2"
      mt="1"
    >
      {matches.map((match, i) => (
        <AssetMatchRow
          key={`${match.asset.id}-${i}`}
          match={match}
          query={query}
          href={href}
        />
      ))}
    </LStack>
  );
}

function AssetMatchRow({
  match,
  query,
  href,
}: {
  match: DatagraphAssetMatch;
  query?: string;
  href?: string;
}) {
  const t = useTranslation();
  const router = useRouter();
  const filename = getCleanFilename(match.asset.filename);
  const canOpen = isPreviewableAsset(match.asset.mime_type, match.asset.filename);

  function handleOpen() {
    if (href) router.push(href);
    if (canOpen) {
      openAttachmentFocus({
        asset: match.asset,
        query: query?.trim() || undefined,
        page: match.page,
      });
    }
  }

  const clickable = canOpen || !!href;

  return (
    <LStack
      gap="1"
      w="full"
      minWidth="0"
      textAlign="left"
      {...(clickable && {
        role: "button",
        tabIndex: 0,
        cursor: "pointer",
        borderRadius: "lg",
        _hover: { "& p": { borderColor: "border.default" } },
        onClick: handleOpen,
        onKeyDown: (e: React.KeyboardEvent) => {
          if (e.key === "Enter" || e.key === " ") {
            e.preventDefault();
            handleOpen();
          }
        },
      })}
    >
      <HStack gap="1" color="fg.muted" fontSize="xs">
        <FileTypeIcon
          mimeType={match.asset.mime_type}
          filename={match.asset.filename}
          size={18}
        />
        <styled.span fontWeight="medium">{t.ocr.matchInAttachment}</styled.span>
        <styled.span color="fg.subtle">·</styled.span>
        <styled.span
          overflow="hidden"
          whiteSpace="nowrap"
          textOverflow="ellipsis"
          minWidth="0"
        >
          {filename}
        </styled.span>
      </HStack>

      <styled.p
        fontSize="sm"
        color="fg.subtle"
        bg="bg.subtle"
        borderWidth="thin"
        borderColor="border.subtle"
        borderRadius="lg"
        px="3"
        py="2"
        w="full"
      >
        <HighlightedExcerpt text={match.excerpt} query={query} />
      </styled.p>
    </LStack>
  );
}

function HighlightedExcerpt({
  text,
  query,
}: {
  text: string;
  query?: string;
}) {
  const term = query?.trim();
  if (!term) return <>{text}</>;

  const escaped = term.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
  const parts = text.split(new RegExp(`(${escaped})`, "gi"));

  return (
    <>
      {parts.map((part, i) =>
        part.toLowerCase() === term.toLowerCase() ? (
          <styled.mark
            key={i}
            bg="amber.a4"
            color="amber.11"
            borderRadius="sm"
            px="0.5"
          >
            {part}
          </styled.mark>
        ) : (
          <Fragment key={i}>{part}</Fragment>
        ),
      )}
    </>
  );
}
