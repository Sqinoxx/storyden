"use client";

import Link from "next/link";

import { Listing, ListingPriceType } from "@/api/openapi-schema";
import { Timestamp } from "@/components/site/Timestamp";
import { MarketplaceIcon } from "@/components/ui/icons/Marketplace";
import { useTranslation } from "@/lib/i18n";
import { formatRemaining, listingURL } from "@/lib/marketplace/marketplace";
import { Box, HStack, LStack, styled } from "@/styled-system/jsx";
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
  const coverURL = cover ? getAssetURL(cover.path) : undefined;

  return (
    <styled.article
      className="group"
      display="flex"
      flexDir="column"
      minW="0"
      borderWidth="thin"
      borderStyle="solid"
      borderColor="border.subtle"
      borderRadius="xl"
      overflow="hidden"
      bg="bg.default"
      position="relative"
      isolation="isolate"
      transitionProperty="common"
      transitionDuration="normal"
      opacity={listing.is_expired ? "7" : undefined}
      _hover={{ borderColor: "border.default" }}
      _focusWithin={{ borderColor: "border.accent" }}
      data-testid="listing-card"
    >
      <Box
        w="full"
        aspectRatio="[4/3]"
        bg="bg.muted"
        display="flex"
        alignItems="center"
        justifyContent="center"
        overflow="hidden"
      >
        {coverURL ? (
          <styled.img
            src={coverURL}
            alt=""
            loading="lazy"
            w="full"
            h="full"
            objectFit="cover"
          />
        ) : (
          <MarketplaceIcon w="10" h="10" color="fg.subtle" />
        )}
      </Box>

      <Box position="absolute" top="2" left="2" pointerEvents="none">
        <ListingStatusBadge status={listing.status} />
      </Box>

      <Box position="absolute" top="1" right="1" zIndex="docked">
        <ListingFavouriteButton listing={listing} onChange={onChange} />
      </Box>

      <LStack
        gap="1.5"
        px={{ base: "2", md: "3" }}
        pt={{ base: "2.5", md: "3" }}
        pb={{ base: "2.5", md: "3" }}
        w="full"
        flexGrow="1"
      >
        <PriceTag listing={listing} />

        <Link href={listingURL(listing)} style={{ width: "100%" }}>
          <styled.span
            display="block"
            fontSize="sm"
            fontWeight="medium"
            lineHeight="tight"
            lineClamp="2"
            wordBreak="break-word"
            _before={{
              content: '""',
              position: "absolute",
              inset: "0",
            }}
          >
            {listing.title}
          </styled.span>
        </Link>

        <HStack
          gap="2"
          mt="auto"
          fontSize="xs"
          color="fg.muted"
          minW="0"
          justify="space-between"
        >
          <styled.span truncate>
            {t.marketplace.conditions[listing.condition]}
          </styled.span>
          <Timestamp created={listing.createdAt} />
        </HStack>

        {listing.can_manage &&
          (listing.offer_count !== undefined || !listing.is_expired) && (
            <HStack
              gap="2"
              fontSize="xs"
              minW="0"
              justify="space-between"
              pt="1.5"
              borderTopWidth="thin"
              borderTopStyle="solid"
              borderColor="border.subtle"
            >
              {listing.offer_count !== undefined && (
                <styled.span fontWeight="semibold" truncate>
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
          )}
      </LStack>
    </styled.article>
  );
}
