"use client";

import { toast } from "sonner";

import { Listing } from "@/api/openapi-schema";
import { IconButton } from "@/components/ui/icon-button";
import { ShareIcon } from "@/components/ui/icons/Share";
import { WEB_ADDRESS } from "@/config";
import { useTranslation } from "@/lib/i18n";
import { formatListingPrice, listingURL } from "@/lib/marketplace/marketplace";
import { useShare } from "@/utils/client";
import { useCopyToClipboard } from "@/utils/useCopyToClipboard";

type Props = {
  listing: Listing;
};

export function ListingShareButton({ listing }: Props) {
  const t = useTranslation();
  const canShare = useShare();
  const [, copyToClipboard] = useCopyToClipboard();

  const url = `${WEB_ADDRESS}${listingURL(listing)}`;

  async function handleShare() {
    if (canShare) {
      await navigator
        .share({
          title: listing.title,
          text: `${listing.title} – ${formatListingPrice(t, listing)}`,
          url,
        })
        .catch(() => undefined);
      return;
    }

    await copyToClipboard(url);
    toast.success(t.marketplace.detail.linkCopied);
  }

  return (
    <IconButton
      type="button"
      size="sm"
      variant="subtle"
      bg="bg.default"
      aria-label={t.marketplace.detail.share}
      title={t.marketplace.detail.share}
      onClick={handleShare}
      data-testid="listing-share"
    >
      <ShareIcon />
    </IconButton>
  );
}
