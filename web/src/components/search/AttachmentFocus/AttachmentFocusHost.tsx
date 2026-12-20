"use client";

import { FilePreviewModal } from "@/components/post/FilePreviewModal";
import { downloadAsset, getAssetURL, getCleanFilename } from "@/utils/asset";

import { closeAttachmentFocus, useAttachmentFocus } from "./attachmentFocus";

export function AttachmentFocusHost() {
  const focus = useAttachmentFocus();
  if (!focus) return null;

  const { asset, query, page } = focus;
  const displayName = getCleanFilename(asset.filename);
  const url = getAssetURL(asset.path, displayName);
  if (!url) return null;

  return (
    <FilePreviewModal
      key={`${asset.id}-${query}`}
      url={url}
      displayName={displayName}
      mimeType={asset.mime_type}
      find={query ? { query, page } : undefined}
      onClose={closeAttachmentFocus}
      onDownload={() => downloadAsset(url, displayName)}
    />
  );
}
