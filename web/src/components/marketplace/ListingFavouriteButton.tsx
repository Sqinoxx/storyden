"use client";

import { MouseEvent, useEffect, useState } from "react";
import { useSWRConfig } from "swr";

import { handle } from "@/api/client";
import {
  getListingGetKey,
  listingFavouriteAdd,
  listingFavouriteRemove,
} from "@/api/openapi-client/listings";
import { Listing } from "@/api/openapi-schema";
import { IconButton } from "@/components/ui/icon-button";
import { LikeIcon, LikeSavedIcon } from "@/components/ui/icons/Like";
import { useTranslation } from "@/lib/i18n";
import { useListingErrorMessage } from "@/lib/marketplace/errors";
import { flyToFavourites } from "@/lib/marketplace/flyToFavourites";

type Props = {
  listing: Listing;
  onChange?: () => void;
  overlay?: boolean;
};

export function ListingFavouriteButton({ listing, onChange, overlay }: Props) {
  const t = useTranslation();
  const describeError = useListingErrorMessage();
  const { mutate } = useSWRConfig();
  const [favourite, setFavourite] = useState(listing.is_favourite);

  useEffect(() => {
    setFavourite(listing.is_favourite);
  }, [listing.is_favourite]);

  if (listing.is_own) {
    return null;
  }

  async function handleToggle(event: MouseEvent<HTMLButtonElement>) {
    const next = !favourite;
    setFavourite(next);
    if (next) {
      flyToFavourites(event.currentTarget);
    }
    await handle(
      async () => {
        if (next) {
          await listingFavouriteAdd(listing.slug);
        } else {
          await listingFavouriteRemove(listing.slug);
        }
        await mutate<Listing>(
          getListingGetKey(listing.slug),
          (current) => current && { ...current, is_favourite: next },
        );
        onChange?.();
      },
      {
        onError: async () => setFavourite(!next),
        describeError: (error) => describeError(error),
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
      bg={overlay ? "bg.default/90" : undefined}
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
