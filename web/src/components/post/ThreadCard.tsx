"use client";

import { Lock } from "lucide-react";
import Link from "next/link";
import { memo } from "react";

import {
  Asset,
  Permission,
  ThreadReference,
  Visibility,
} from "@/api/openapi-schema";
import { useSession } from "@/auth";
import { Byline } from "@/components/content/Byline";
import { CollectionMenu } from "@/components/content/CollectionMenu/CollectionMenu";
import {
  ExamSurveyThreadCard,
  threadExamSurveyID,
} from "@/components/exam-protocol/ExamSurveyThreadCard";
import { LinkPreviewCard } from "@/components/library/links/LinkPreviewCard";
import { TagBadgeList } from "@/components/tag/TagBadgeList";

import { Card } from "@/components/ui/rich-card";
import { Box, HStack, LStack, styled } from "@/styled-system/jsx";
import {
  FileAttachmentBadge,
  isDocumentAsset,
} from "./FileAttachmentList";
import {
  getAssetURL,
  getCleanFilename,
  normalizeAssetPath,
  normalizeFilename,
} from "@/utils/asset";
import { timestamp } from "@/utils/date";
import { hasPermission } from "@/utils/permissions";
import { useLanguage } from "@/lib/i18n";
import { useHiddenCategoryIDs } from "@/lib/category/useHiddenCategories";
import { useSettings } from "@/lib/settings/settings-client";

import { CategoryBadge } from "../category/CategoryBadge";
import { PostReviewBadge } from "../thread/PostReviewBadge";
import { ThreadMenu } from "../thread/ThreadMenu/ThreadMenu";
import {
  DiscussionIcon,
  DiscussionParticipatingIcon,
} from "../ui/icons/Discussion";
import { PinIcon } from "../ui/icons/Pin";
import { LikeButton } from "./LikeButton/LikeButton";
import { useThreadCardModeration } from "./useThreadCardModeration";

function isDocumentHref(href: string): boolean {
  if (!href) return false;
  const lower = href.toLowerCase();
  const hasDocExt =
    /\.(pdf|docx?|xlsx?|pptx?|zip|rar|7z|txt|csv)(\?.*)?$/i.test(lower);
  const isAssetUrl =
    lower.includes("/api/assets/") || lower.includes("/assets/");
  const isImage = /\.(png|jpe?g|gif|webp|svg|bmp)(\?.*)?$/i.test(lower);
  return (hasDocExt || isAssetUrl) && !isImage;
}

/** Extracts all assets (images + documents) from thread.assets and parses fallback links from thread.body if necessary. */
export function extractDocumentAssetsFromThread(
  thread: Partial<ThreadReference> & {
    body?: string;
    assets?: Asset[];
    createdAt?: string;
  }
): Asset[] {
  const rawAssets = thread.assets ?? [];
  const assets: Asset[] = [];

  for (const a of rawAssets) {
    if (!a) continue;
    assets.push({ ...a });
  }

  if (thread.body) {
    try {
      const anchorRegex = /<a\b([^>]*)>(.*?)<\/a>/gi;
      let match: RegExpExecArray | null;
      while ((match = anchorRegex.exec(thread.body)) !== null) {
        const attrString = match[1] ?? "";
        const innerText = (match[2] ?? "").replace(/<[^>]+>/g, "").trim();

        const hrefMatch = /href=["']([^"']+)["']/i.exec(attrString);
        const href = hrefMatch ? hrefMatch[1] : null;

        if (href && isDocumentHref(href)) {
          const filenameMatch =
            /data-filename=["']([^"']+)["']/i.exec(attrString);
          const filenameAttr = filenameMatch ? filenameMatch[1] : null;
          const filename =
            filenameAttr ||
            innerText ||
            href.split("/").pop() ||
            "Attachment";

          const normP = normalizeAssetPath(href);
          const normN = normalizeFilename(filename);
          const cleanN = getCleanFilename(filename).toLowerCase();

          const existing = assets.find((existingAsset) => {
            const aNormP = normalizeAssetPath(
              existingAsset.path ?? existingAsset.id
            );
            const aNormN = normalizeFilename(existingAsset.filename);
            const aCleanN = getCleanFilename(
              existingAsset.filename
            ).toLowerCase();

            const pathMatches =
              normP &&
              aNormP &&
              (normP === aNormP ||
                normP.includes(aNormP) ||
                aNormP.includes(normP));
            const idMatches =
              existingAsset.id &&
              href.toLowerCase().includes(existingAsset.id.toLowerCase());
            const nameMatches =
              (normN && aNormN && normN === aNormN) ||
              (cleanN && aCleanN && cleanN === aCleanN);

            return Boolean(pathMatches || idMatches || nameMatches);
          });

          if (existing) {
            if (filename && filename !== existing.filename) {
              const currentClean = getCleanFilename(existing.filename);
              if (
                currentClean.includes("-") ||
                currentClean.endsWith("-pdf") ||
                currentClean === currentClean.toLowerCase()
              ) {
                existing.filename = filename;
              }
            }
          } else {
            const path = href.replace(/^\/api\/assets\//, "");
            assets.push({
              id: path,
              filename,
              path:
                href.startsWith("/") || href.startsWith("http")
                  ? href
                  : `/api/assets/${path}`,
              mime_type: filename.endsWith(".pdf")
                ? "application/pdf"
                : "application/octet-stream",
              size: 0,
              created_at: thread.createdAt,
            } as unknown as Asset);
          }
        }
      }
    } catch {
      // Ignore regex errors
    }
  }

  const uniqueAssets: Asset[] = [];
  const seenPaths = new Set<string>();
  const seenNames = new Set<string>();

  for (const a of assets) {
    const normP = normalizeAssetPath(a.path ?? a.id);
    const normN = normalizeFilename(a.filename);

    if (normP && seenPaths.has(normP)) continue;
    if (normN && seenNames.has(normN)) continue;

    if (normP) seenPaths.add(normP);
    if (normN) seenNames.add(normN);

    uniqueAssets.push(a);
  }

  if (uniqueAssets.length > 1) {
    const hasNamedAsset = uniqueAssets.some(
      (a) =>
        a.filename &&
        !a.filename.toLowerCase().endsWith("-untitled") &&
        a.filename.toLowerCase() !== "untitled"
    );
    if (hasNamedAsset) {
      return uniqueAssets.filter(
        (a) =>
          a.filename &&
          !a.filename.toLowerCase().endsWith("-untitled") &&
          a.filename.toLowerCase() !== "untitled"
      );
    }
  }

  return uniqueAssets;
}

function isImageUrl(url: string | null | undefined): boolean {
  if (!url) return false;
  const lower = url.toLowerCase();
  if (/\.(png|jpe?g|gif|webp|svg|bmp)(\?.*)?$/i.test(lower)) return true;
  if (lower.includes("image/")) return true;
  return false;
}

/** Extracts all image URLs from thread.assets, link primary_image, or embedded <img>/markdown tags in thread.body. */
export function extractImageUrlsFromThread(
  thread: Partial<ThreadReference> & { body?: string; assets?: Asset[] },
): string[] {
  const urls: string[] = [];
  const seen = new Set<string>();

  function addUrl(url?: string | null) {
    if (!url) return;
    const resolved = getAssetURL(url);
    if (resolved && !seen.has(resolved)) {
      seen.add(resolved);
      urls.push(resolved);
    }
  }

  // 1. Explicit non-document image assets attached to thread.assets
  const imageAssets = (thread.assets ?? []).filter((a) => !isDocumentAsset(a));
  for (const asset of imageAssets) {
    if (asset.path) {
      addUrl(asset.path);
    }
  }

  // 2. Primary image from link preview
  if (thread.link?.primary_image?.path) {
    addUrl(thread.link.primary_image.path);
  }

  // 3. Extract HTML <img> tags, Markdown images, and <a> image links from thread.body
  if (thread.body) {
    try {
      // HTML <img ... src="...">
      const imgRegex = /<img\b[^>]*\bsrc=["']([^"']+)["'][^>]*>/gi;
      let match: RegExpExecArray | null;
      while ((match = imgRegex.exec(thread.body)) !== null) {
        if (match[1]) {
          addUrl(match[1]);
        }
      }

      // Markdown ![alt](url)
      const mdImgRegex = /!\[[^\]]*\]\(([^)\s]+)(?:\s+["'][^"']*["'])?\)/gi;
      while ((match = mdImgRegex.exec(thread.body)) !== null) {
        if (match[1]) {
          addUrl(match[1]);
        }
      }

      // HTML <a ... href="..."> links pointing to images
      const anchorRegex = /<a\b[^>]*\bhref=["']([^"']+)["'][^>]*>/gi;
      while ((match = anchorRegex.exec(thread.body)) !== null) {
        const href = match[1];
        if (href && isImageUrl(href)) {
          addUrl(href);
        }
      }
    } catch {
      // Ignore regex errors
    }
  }

  return urls;
}

function extractCleanTextFromHTML(
  htmlString?: string,
  fallbackDescription?: string,
): string | undefined {
  const source = htmlString || fallbackDescription;
  if (!source) {
    return undefined;
  }

  try {
    let text = source;

    // Remove file attachment links and image tags
    text = text.replace(
      /<a\b[^>]*(?:data-type=["']file-attachment["']|data-filename)[^>]*>[\s\S]*?<\/a>/gi,
      "",
    );
    text = text.replace(/<img\b[^>]*>/gi, "");

    // Convert block level closing tags and line breaks to newlines
    text = text.replace(
      /<\/(p|div|h[1-6]|li|tr|blockquote|article|section)>/gi,
      "\n",
    );
    text = text.replace(/<br\s*\/?>/gi, "\n");

    // Remove all remaining HTML tags
    text = text.replace(/<[^>]+>/g, "");

    // Decode standard HTML entities
    text = text
      .replace(/&amp;/g, "&")
      .replace(/&lt;/g, "<")
      .replace(/&gt;/g, ">")
      .replace(/&quot;/g, '"')
      .replace(/&#39;/g, "'")
      .replace(/&nbsp;/g, " ");

    // Normalize whitespace per line and join lines with newlines (preserving empty lines)
    const lines = text
      .split("\n")
      .map((line) => line.replace(/[ \t]+/g, " ").trim());

    const cleaned = lines.join("\n").trim();
    return cleaned || fallbackDescription?.trim() || undefined;
  } catch {
    return fallbackDescription?.trim() || undefined;
  }
}

type Props = {
  thread: ThreadReference;
  hideCategoryBadge?: boolean;
};

export const ThreadReferenceCard = memo((props: Props) => {
  const surveyID = threadExamSurveyID(props.thread);
  if (surveyID) {
    return (
      <ExamSurveyThreadCard
        thread={props.thread}
        surveyID={surveyID}
        fallback={<DefaultThreadReferenceCard {...props} />}
      />
    );
  }
  return <DefaultThreadReferenceCard {...props} />;
});

ThreadReferenceCard.displayName = "ThreadReferenceCard";

const DefaultThreadReferenceCard = memo(
  ({ thread, hideCategoryBadge = false }: Props) => {
    const session = useSession();
    const hiddenIDs = useHiddenCategoryIDs();
    const isDraft = thread.visibility === Visibility.draft;
    const permalink = isDraft ? `/new?id=${thread.id}` : `/t/${thread.slug}`;
    const isModerator = hasPermission(
      session,
      Permission.MANAGE_POSTS,
      Permission.ADMINISTRATOR,
    );

    const { isConfirmingDelete, handlers } = useThreadCardModeration(thread);
    const { t, language } = useLanguage();
    const { settings } = useSettings();
    const showTags = settings?.metadata.postList.showTags ?? true;

    const title = thread.title || thread.link?.title || t.thread.untitled;

    const hasReplied = thread.reply_status.replied > 0;
    const replyCount = thread.reply_status.replies;
    const replyCountLabel =
      replyCount === 1 ? `1 ${t.thread.reply}` : `${replyCount} ${t.thread.replies}`;

    const replyStatusLabel = hasReplied
      ? `${replyCountLabel} ${t.thread.includingYou}`
      : replyCountLabel;

    const newRepliesCount = thread.read_status?.replies_since ?? 0;
    const lastReadAt = thread.read_status?.last_read_at;
    const newRepliesLabel =
      newRepliesCount > 0 && lastReadAt
        ? `${newRepliesCount} ${newRepliesCount === 1 ? t.thread.reply : t.thread.replies} ${t.thread.sinceLastVisit} ${timestamp(lastReadAt, false, language)}`
        : undefined;

    const isInReview = thread.visibility === Visibility.review;
    const isPinned = (thread.pinned ?? 0) > 0;
    const cardBackground = isPinned ? "emphasized" : "default";

    // Separate image assets from document assets.
    const documentAssets = extractDocumentAssetsFromThread(thread);
    // Image URLs from assets that will be shown as badges — exclude them from the thumbnail strip
    const assetImageUrls = new Set(
      (thread.assets ?? [])
        .filter((a) => !isDocumentAsset(a) && a.path)
        .map((a) => getAssetURL(a.path))
        .filter(Boolean) as string[]
    );
    const locked = thread.access?.locked === true;
    const showLinkPreview = Boolean(thread.link) && !locked && !isInReview;
    const linkPreviewImage = showLinkPreview
      ? getAssetURL(thread.link?.primary_image?.path)
      : undefined;
    const imageUrls = extractImageUrlsFromThread(thread).filter(
      (u) => u !== linkPreviewImage,
    );
    // Only show in the thumbnail strip images NOT already shown as an asset badge
    const extraImageUrls = imageUrls.filter((u) => !assetImageUrls.has(u));

    // Use only image assets (or link preview image or body image) as the card cover.
    // Document assets are shown as file badges, not as broken cover images.
    const image = isInReview ? undefined : imageUrls[0];

    // Suppress plain-text description if description is just the document filename
    // to avoid displaying duplicate plain text above the styled file attachment badge.
    let textDescription = extractCleanTextFromHTML(
      thread.body,
      thread.description,
    );

    if (textDescription && documentAssets.length > 0) {
      documentAssets.forEach((a) => {
        if (a.filename) {
          textDescription = textDescription
            ?.split(a.filename)
            .join("");
        }
      });
      if (textDescription) {
        textDescription = textDescription
          .split("\n")
          .map((line) => line.replace(/[ \t]+/g, " ").trim())
          .join("\n")
          .trim();
      }
    }

    if (!textDescription || textDescription === thread.title) {
      textDescription = undefined;
    }

    if (locked && thread.access) {
      textDescription = t.access.lockedPreview.replace(
        "{pass}",
        thread.access.passes.map((p) => p.name).join(", "),
      );
    }

    const titleIcon = locked ? (
      <Lock size={16} aria-label={t.access.locked} />
    ) : isPinned ? (
      <PinIcon w="4" />
    ) : undefined;

    return (
      <Card
        shape="responsive"
        backgroundColor={cardBackground}
        id={thread.id}
        title={title}
        titleIcon={titleIcon}
        titleAside={
          showTags && thread.tags.length > 0 ? (
            <TagBadgeList tags={thread.tags} />
          ) : undefined
        }
        text={textDescription}
        url={permalink}
        image={image}
        attachments={
          documentAssets.length > 0 ? (
            <styled.div
              display="flex"
              flexWrap="wrap"
              gap="2"
              w="full"
              minW="0"
              position="relative"
              style={{ zIndex: 1 }}
            >
              {documentAssets.map((asset) => (
                <FileAttachmentBadge
                  key={asset.id || asset.filename}
                  asset={asset}
                />
              ))}
            </styled.div>
          ) : undefined
        }
        controls={
          <HStack>
            {!hideCategoryBadge && thread.category && (
              <CategoryBadge
                category={thread.category}
                muted={hiddenIDs.has(thread.category.id)}
              />
            )}
            {isInReview ? (
              <>
                <PostReviewBadge
                  isModerator={isModerator}
                  postId={thread.id}
                  onAccept={handlers.handleAcceptThread}
                  onEditAndAccept={handlers.handleEditAndAccept}
                  onDelete={handlers.handleConfirmDelete}
                  isConfirmingDelete={isConfirmingDelete}
                  onCancelDelete={handlers.handleCancelDelete}
                />
              </>
            ) : (
              <>
                <LikeButton thread={thread} showCount />
                {session && (
                  <CollectionMenu account={session} thread={thread} />
                )}
              </>
            )}
            <ThreadMenu thread={thread} />
          </HStack>
        }
      >
        <LStack gap="2" w="full" minW="0">
          {extraImageUrls.length > 1 && (
            <styled.div
              display="flex"
              flexWrap="wrap"
              gap="2"
              position="relative"
              style={{ zIndex: 1 }}
            >
              {extraImageUrls.slice(1, 5).map((imgUrl, idx) => (
                <styled.a
                  key={idx}
                  href={imgUrl}
                  target="_blank"
                  rel="noopener noreferrer"
                  onClick={(e) => e.stopPropagation()}
                  display="inline-block"
                  borderRadius="md"
                  overflow="hidden"
                  borderWidth="thin"
                  borderColor="border.default"
                  _hover={{
                    borderColor: "border.muted",
                  }}
                  style={{ transition: "all 0.15s ease" }}
                >
                  <styled.img loading="lazy" decoding="async"
                    src={imgUrl}
                    alt=""
                    w="14"
                    h="14"
                    objectFit="cover"
                  />
                </styled.a>
              ))}
              {extraImageUrls.length > 5 && (
                <styled.div
                  display="flex"
                  alignItems="center"
                  justifyContent="center"
                  w="14"
                  h="14"
                  borderRadius="md"
                  bg="bg.emphasized"
                  color="fg.muted"
                  fontSize="xs"
                  fontWeight="medium"
                  borderWidth="thin"
                  borderColor="border.default"
                >
                  +{extraImageUrls.length - 5}
                </styled.div>
              )}
            </styled.div>
          )}
          {showLinkPreview && thread.link && (
            <styled.div
              position="relative"
              zIndex="docked"
              w="full"
              onClick={(e) => e.stopPropagation()}
            >
              <LinkPreviewCard link={thread.link} />
            </styled.div>
          )}
          <Byline
            href={permalink}
            author={thread.author}
            time={new Date(thread.createdAt)}
            updated={new Date(thread.updatedAt)}
            more={
              <Box
                className="thread-byline__more"
                flexShrink="0"
                overflow="hidden"
              >
                <Link
                  className="thread-byline__anchor"
                  href={permalink}
                  title={replyStatusLabel}
                >
                  <styled.span
                    className="thread-byline__reply-status-label"
                    color="fg.muted"
                    display="flex"
                    gap="0.5"
                    alignItems="center"
                  >
                    {hasReplied ? (
                      <DiscussionParticipatingIcon width="4" />
                    ) : (
                      <DiscussionIcon width="4" />
                    )}
                    {replyCount}
                    {newRepliesCount > 0 && (
                      <styled.span
                        color="fg.muted"
                        fontSize="xs"
                        title={newRepliesLabel}
                      >
                        +{newRepliesCount}
                      </styled.span>
                    )}
                  </styled.span>
                </Link>
              </Box>
            }
          />
        </LStack>
      </Card>
    );
  },
);

DefaultThreadReferenceCard.displayName = "DefaultThreadReferenceCard";


