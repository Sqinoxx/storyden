"use client";

import Link from "next/link";
import { ReactNode } from "react";

import {
  Listing,
  ListingCondition,
  ListingPriceType,
  ListingStatus,
} from "@/api/openapi-schema";
import { LikeIcon } from "@/components/ui/icons/Like";
import { MarketplaceIcon } from "@/components/ui/icons/Marketplace";
import { ShowIcon } from "@/components/ui/icons/ShowIcon";
import { type Translations, useTranslation } from "@/lib/i18n";
import { formatRemaining, listingURL } from "@/lib/marketplace/marketplace";
import { useListingPrefetch } from "@/lib/marketplace/prefetch";
import { css } from "@/styled-system/css";
import { Box, HStack, styled } from "@/styled-system/jsx";
import { getAssetURL } from "@/utils/asset";

import styles from "./ListingCard.module.css";

import { ListingCardImages } from "./ListingCardImages";
import { ListingFavouriteButton } from "./ListingFavouriteButton";
import { ListingStatusBadge } from "./ListingStatusBadge";
import { PriceTag } from "./PriceTag";

type Props = {
  listing: Listing;
  onChange?: () => void;
  priority?: boolean;
  current?: boolean;
};

export function ListingCard({ listing, onChange, priority, current }: Props) {
  const t = useTranslation();

  const hasStats =
    listing.view_count !== undefined || listing.favourite_count !== undefined;

  const showOwnerLine =
    listing.can_manage &&
    (hasStats || listing.offer_count !== undefined || !listing.is_expired);

  return (
    <ListingCardView
      listing={listing}
      href={listingURL(listing)}
      imageURLs={listing.assets.map((a) => getAssetURL(a.path))}
      priority={priority}
      current={current}
      data-glide={listing.slug}
      action={
        <ListingFavouriteButton listing={listing} onChange={onChange} overlay />
      }
      footer={
        showOwnerLine && (
          <Box display="flex" flexDir="column" gap="1" w="full" minW="0">
            {hasStats && (
              <HStack gap="3" fontSize="sm" color="fg.muted">
                {listing.view_count !== undefined && (
                  <Stat
                    icon={<ShowIcon w="4" h="4" />}
                    count={listing.view_count}
                    label={t.marketplace.viewCount}
                    testID="listing-card-views"
                  />
                )}
                {listing.favourite_count !== undefined && (
                  <Stat
                    icon={<LikeIcon w="4" h="4" />}
                    count={listing.favourite_count}
                    label={t.marketplace.favouriteCount}
                    testID="listing-card-favourites"
                  />
                )}
              </HStack>
            )}
            <HStack
              gap="2"
              w="full"
              fontSize="sm"
              minW="0"
              justify="space-between"
            >
              {listing.offer_count !== undefined && (
                <styled.span
                  fontWeight="semibold"
                  color={listing.offer_count > 0 ? "fg.default" : "fg.muted"}
                  truncate
                >
                  {formatOfferCount(t, listing.price_type, listing.offer_count)}
                </styled.span>
              )}
              {!listing.is_expired && (
                <styled.span
                  color="fg.subtle"
                  truncate
                  data-testid="listing-card-remaining"
                >
                  {formatRemaining(t, listing.expires_at)}
                </styled.span>
              )}
            </HStack>
          </Box>
        )
      }
      data-testid="listing-card"
    />
  );
}

function Stat({
  icon,
  count,
  label,
  testID,
}: {
  icon: ReactNode;
  count: number;
  label: string;
  testID: string;
}) {
  const text = label.replace("{count}", String(count));
  return (
    <HStack gap="1" title={text} aria-label={text} data-testid={testID}>
      {icon}
      <styled.span fontVariantNumeric="tabular-nums">{count}</styled.span>
    </HStack>
  );
}

function formatOfferCount(
  t: Translations,
  priceType: ListingPriceType,
  count: number,
) {
  const free = priceType === ListingPriceType.free;
  if (count === 1) {
    return free ? t.marketplace.interestsOne : t.marketplace.offersOne;
  }
  return (free ? t.marketplace.interests : t.marketplace.offers).replace(
    "{count}",
    String(count),
  );
}

type ViewProps = {
  listing: Pick<
    Listing,
    "title" | "price" | "price_type" | "status" | "is_expired"
  > & { condition?: ListingCondition };
  href?: string;
  coverURL?: string;
  imageURLs?: string[];
  priority?: boolean;
  current?: boolean;
  action?: ReactNode;
  footer?: ReactNode;
  "data-testid"?: string;
  "data-glide"?: string;
};

export function ListingCardView({
  listing,
  href,
  coverURL,
  imageURLs,
  priority,
  current,
  action,
  footer,
  ...rest
}: ViewProps) {
  const t = useTranslation();
  const faded = listing.is_expired || listing.status === ListingStatus.sold;
  const urls = imageURLs ?? (coverURL ? [coverURL] : []);
  const prefetch = useListingPrefetch(href, urls[0]);

  const title = (
    <styled.span
      display="block"
      fontSize="md"
      fontWeight="semibold"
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
      h="full"
      minW="0"
      position="relative"
      isolation="isolate"
      overflow="hidden"
      bg="bg.default"
      borderWidth="thin"
      borderStyle="solid"
      borderColor="border.subtle"
      borderRadius="xl"
      transition="colors"
      _hover={href ? { borderColor: "border.default" } : undefined}
      outlineWidth="medium"
      outlineOffset="1"
      outlineStyle={current ? "solid" : undefined}
      outlineColor={current ? "fg.default" : undefined}
      _focusWithin={{ outlineStyle: "solid", outlineColor: "border.accent" }}
      className={href ? styles["spotlight"] : undefined}
      data-spotlight={href ? "" : undefined}
      {...prefetch}
      {...rest}
    >
      <Box
        position="relative"
        w="full"
        aspectRatio="[1/1]"
        overflow="hidden"
        bg="bg.muted"
        borderBottomWidth="thin"
        borderBottomStyle="solid"
        borderColor="border.subtle"
        display="flex"
        alignItems="center"
        justifyContent="center"
      >
        {urls.length > 0 ? (
          <ListingCardImages
            urls={urls}
            href={href}
            faded={faded}
            priority={priority}
          />
        ) : (
          <MarketplaceIcon w="10" h="10" color="fg.subtle" />
        )}

        <Box
          position="absolute"
          top="2"
          left="2"
          zIndex="docked"
          pointerEvents="none"
        >
          <ListingStatusBadge status={listing.status} />
        </Box>

        <PriceTag listing={listing} className={priceTagPosition} />
      </Box>

      {action && (
        <Box position="absolute" top="1.5" right="1.5" zIndex="docked">
          {action}
        </Box>
      )}

      <Box
        display="flex"
        flexDir="column"
        flex="1"
        gap="1"
        p="3"
        w="full"
        minW="0"
      >
        {href ? (
          <Link
            href={href}
            className={linkReset}
            data-focus-ring="none"
            aria-current={current || undefined}
          >
            {title}
          </Link>
        ) : (
          title
        )}

        {listing.condition && (
          <styled.span fontSize="sm" color="fg.muted" truncate>
            {t.marketplace.conditions[listing.condition]}
          </styled.span>
        )}

        {footer && (
          <Box
            mt="auto"
            pt="2"
            borderTopWidth="thin"
            borderTopStyle="solid"
            borderColor="border.subtle"
          >
            {footer}
          </Box>
        )}
      </Box>
    </styled.article>
  );
}

const priceTagPosition = css({
  position: "absolute",
  right: "2",
  bottom: "2",
  zIndex: "docked",
  pointerEvents: "none",
  maxW: "[calc(100% - var(--spacing-4))]",
});

const linkReset = css({
  display: "block",
  w: "full",
  _focusVisible: { outline: "none" },
});
