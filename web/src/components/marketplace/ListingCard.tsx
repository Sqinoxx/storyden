"use client";

import Link from "next/link";
import { ReactNode } from "react";

import {
  Listing,
  ListingCondition,
  ListingPriceType,
  ListingStatus,
} from "@/api/openapi-schema";
import { Timestamp } from "@/components/site/Timestamp";
import { MarketplaceIcon } from "@/components/ui/icons/Marketplace";
import { useTranslation } from "@/lib/i18n";
import { formatRemaining, listingURL } from "@/lib/marketplace/marketplace";
import { css } from "@/styled-system/css";
import { Box, HStack, styled } from "@/styled-system/jsx";
import { getAssetURL } from "@/utils/asset";

import { ListingFavouriteButton } from "./ListingFavouriteButton";
import { ListingStatusBadge } from "./ListingStatusBadge";
import { PriceTag } from "./PriceTag";

type Props = {
  listing: Listing;
  onChange?: () => void;
};

export function ListingCard({ listing, onChange }: Props) {
  const t = useTranslation();
  const cover = listing.assets[0];

  const showOwnerLine =
    listing.can_manage &&
    (listing.offer_count !== undefined || !listing.is_expired);

  return (
    <ListingCardView
      listing={listing}
      href={listingURL(listing)}
      coverURL={cover ? getAssetURL(cover.path) : undefined}
      createdAt={listing.createdAt}
      action={
        <ListingFavouriteButton listing={listing} onChange={onChange} overlay />
      }
      footer={
        showOwnerLine && (
          <HStack
            gap="2"
            w="full"
            fontSize="xs"
            minW="0"
            justify="space-between"
          >
            {listing.offer_count !== undefined && (
              <styled.span
                fontWeight="semibold"
                color={listing.offer_count > 0 ? "fg.default" : "fg.muted"}
                truncate
              >
                {(listing.price_type === ListingPriceType.free
                  ? t.marketplace.interests
                  : t.marketplace.offers
                ).replace("{count}", String(listing.offer_count))}
              </styled.span>
            )}
            {!listing.is_expired && (
              <styled.span
                color="fg.muted"
                truncate
                data-testid="listing-card-remaining"
              >
                {formatRemaining(t, listing.expires_at)}
              </styled.span>
            )}
          </HStack>
        )
      }
      data-testid="listing-card"
    />
  );
}

type ViewProps = {
  listing: Pick<
    Listing,
    "title" | "price" | "price_type" | "status" | "is_expired"
  > & { condition?: ListingCondition };
  href?: string;
  coverURL?: string;
  createdAt?: string;
  action?: ReactNode;
  footer?: ReactNode;
  "data-testid"?: string;
};

export function ListingCardView({
  listing,
  href,
  coverURL,
  createdAt,
  action,
  footer,
  ...rest
}: ViewProps) {
  const t = useTranslation();
  const faded = listing.is_expired || listing.status === ListingStatus.sold;

  const title = (
    <styled.span
      display="block"
      fontSize="sm"
      fontWeight="medium"
      lineHeight="tight"
      lineClamp="2"
      wordBreak="break-word"
      color={listing.title ? "fg.default" : "fg.subtle"}
      _before={
        href
          ? { content: '""', position: "absolute", inset: "0", zIndex: "base" }
          : undefined
      }
    >
      {listing.title || t.marketplace.form.titlePlaceholder}
    </styled.span>
  );

  return (
    <styled.article
      display="flex"
      flexDir="column"
      gap="2"
      minW="0"
      position="relative"
      isolation="isolate"
      borderRadius="xl"
      outlineWidth="medium"
      outlineOffset="1"
      _focusWithin={{ outlineStyle: "solid", outlineColor: "border.accent" }}
      {...rest}
    >
      <Box
        position="relative"
        w="full"
        aspectRatio="[1/1]"
        borderRadius="xl"
        overflow="hidden"
        bg="bg.muted"
        display="flex"
        alignItems="center"
        justifyContent="center"
      >
        {coverURL ? (
          <styled.img
            src={coverURL}
            alt=""
            loading="lazy"
            w="full"
            h="full"
            objectFit="cover"
            filter={faded ? "[grayscale(0.85)]" : undefined}
            opacity={faded ? "8" : undefined}
          />
        ) : (
          <MarketplaceIcon w="10" h="10" color="fg.subtle" />
        )}

        <Box position="absolute" top="2" left="2" pointerEvents="none">
          <ListingStatusBadge status={listing.status} />
        </Box>

        <PriceTag listing={listing} className={priceTagPosition} />
      </Box>

      {action && (
        <Box position="absolute" top="1.5" right="1.5" zIndex="docked">
          {action}
        </Box>
      )}

      <Box display="flex" flexDir="column" gap="1" px="0.5" w="full" minW="0">
        {href ? (
          <Link href={href} className={linkReset}>
            {title}
          </Link>
        ) : (
          title
        )}

        <HStack
          gap="2"
          fontSize="xs"
          color="fg.muted"
          minW="0"
          justify="space-between"
        >
          {listing.condition && (
            <styled.span truncate>
              {t.marketplace.conditions[listing.condition]}
            </styled.span>
          )}
          {createdAt && <Timestamp created={createdAt} />}
        </HStack>

        {footer}
      </Box>
    </styled.article>
  );
}

const priceTagPosition = css({
  position: "absolute",
  left: "2",
  bottom: "2",
  maxW: "[calc(100% - var(--spacing-4))]",
});

const linkReset = css({
  display: "block",
  w: "full",
  _focusVisible: { outline: "none" },
});
