"use client";

import { useEffect, useState } from "react";

import { handle } from "@/api/client";
import {
  listingFavouriteAdd,
  listingFavouriteRemove,
} from "@/api/openapi-client/listings";
import { Listing } from "@/api/openapi-schema";
import { IconButton } from "@/components/ui/icon-button";
import { LikeIcon, LikeSavedIcon } from "@/components/ui/icons/Like";
import { useTranslation } from "@/lib/i18n";

type Props = {
  listing: Listing;
  onChange?: () => void;
  overlay?: boolean;
};

export function ListingFavouriteButton({ listing, onChange, overlay }: Props) {
  const t = useTranslation();
  const [favourite, setFavourite] = useState(listing.is_favourite);

  useEffect(() => {
    setFavourite(listing.is_favourite);
  }, [listing.is_favourite]);

  if (listing.is_own) {
    return null;
  }

  async function handleToggle() {
    const next = !favourite;
    setFavourite(next);
    await handle(
      async () => {
        if (next) {
          await listingFavouriteAdd(listing.slug);
        } else {
          await listingFavouriteRemove(listing.slug);
        }
        onChange?.();
      },
      {
        onError: async () => setFavourite(!next),
      },
    );
  }

  const label = favourite
    ? t.marketplace.detail.unfavourite
    : t.marketplace.detail.favourite;

  return (
    <IconButton
      type="button"
      size="sm"
      variant={overlay ? "ghost" : "outline"}
      borderRadius="full"
      bg={overlay ? "bg.default/85" : undefined}
      backdropBlur={overlay ? "sm" : undefined}
      backdropFilter={overlay ? "auto" : undefined}
      shadow={overlay ? "xs" : undefined}
      color={favourite ? "fg.error" : "fg.default"}
      _hover={overlay ? { bg: "bg.default" } : undefined}
      aria-label={label}
      title={label}
      aria-pressed={favourite}
      onClick={handleToggle}
    >
      {favourite ? <LikeSavedIcon /> : <LikeIcon />}
    </IconButton>
  );
}
