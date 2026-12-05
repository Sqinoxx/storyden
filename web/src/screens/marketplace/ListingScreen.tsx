"use client";

import { ReactNode, useEffect, useRef, useState } from "react";

import { useListingGet } from "@/api/openapi-client/listings";
import { Listing, ListingPriceType, ListingStatus } from "@/api/openapi-schema";
import { ListingFavouriteButton } from "@/components/marketplace/ListingFavouriteButton";
import { ListingGallery } from "@/components/marketplace/ListingGallery";
import { ListingOfferPanel } from "@/components/marketplace/ListingOfferPanel";
import { ListingOwnerPanel } from "@/components/marketplace/ListingOwnerPanel";
import { ListingShareButton } from "@/components/marketplace/ListingShareButton";
import { ListingStatusBadge } from "@/components/marketplace/ListingStatusBadge";
import { PriceTag } from "@/components/marketplace/PriceTag";
import { useMarketCategories } from "@/components/marketplace/useMarketCategories";
import { MemberBadge } from "@/components/member/MemberBadge/MemberBadge";
import { ReportListingModal } from "@/components/report/ReportListingModal";
import { ModalDrawer } from "@/components/site/Modaldrawer/Modaldrawer";
import { UnreadyBanner } from "@/components/site/Unready";
import { Breadcrumbs } from "@/components/ui/Breadcrumbs";
import { Button } from "@/components/ui/button";
import { Heading } from "@/components/ui/heading";
import { ReportIcon } from "@/components/ui/icons/Report";
import { useTranslation } from "@/lib/i18n";
import { formatDate, formatRemaining } from "@/lib/marketplace/marketplace";
import {
  Box,
  CardBox,
  Grid,
  HStack,
  LStack,
  WStack,
  styled,
} from "@/styled-system/jsx";
import { Floating } from "@/styled-system/patterns";
import { useDisclosure } from "@/utils/useDisclosure";
import { useMediaQuery } from "@/utils/useMediaQuery";

type Props = {
  slug: string;
  initialListing?: Listing;
};

export function ListingScreen({ slug, initialListing }: Props) {
  const t = useTranslation();
  const report = useDisclosure();
  const offerSheet = useDisclosure();
  const categories = useMarketCategories();
  const isWide = useMediaQuery("(min-width: 48em)");
  const { data, error, mutate } = useListingGet(slug, {
    swr: { fallbackData: initialListing },
  });

  if (!data) {
    return <UnreadyBanner error={error} />;
  }

  const listing = data;
  const available =
    !listing.is_expired && listing.status !== ListingStatus.sold;
  const isFree = listing.price_type === ListingPriceType.free;
  const canOffer = !listing.is_own;
  const compact = isWide === false;

  const offerLabel = listing.has_offered
    ? isFree
      ? t.marketplace.offer.interestChange
      : t.marketplace.offer.change
    : isFree
      ? t.marketplace.offer.interestTitle
      : t.marketplace.offer.title;

  return (
    <LStack gap="4">
      <Box w="full" hideBelow="md">
        <Breadcrumbs
          index={{ href: "/flohmarkt", label: t.nav.marketplace }}
          crumbs={[
            { label: listing.title, href: `/flohmarkt/${listing.slug}` },
          ]}
        />
      </Box>

      {listing.is_expired && (
        <CardBox w="full" bg="bg.warning" data-testid="listing-expired">
          <styled.p fontSize="sm">{t.marketplace.detail.expired}</styled.p>
        </CardBox>
      )}

      <Grid
        w="full"
        columnGap="8"
        rowGap="5"
        gridTemplateColumns={{
          base: "minmax(0, 1fr)",
          lg: "minmax(0, 3fr) minmax(0, 2fr)",
        }}
        gridTemplateAreas={{
          base: `"gallery" "summary" "side" "details"`,
          lg: `"gallery side" "summary side" "details side"`,
        }}
        gridTemplateRows={{ lg: "auto auto 1fr" }}
        alignItems="start"
      >
        <Box gridArea="gallery" minW="0">
          <ListingGallery assets={listing.assets} title={listing.title} />
        </Box>

        <LStack gridArea="summary" gap="3" w="full" minW="0">
          <WStack alignItems="start" gap="3">
            <Heading size="xl" wordBreak="break-word">
              {listing.title}
            </Heading>
            <HStack gap="1" flexShrink="0">
              <ListingShareButton listing={listing} />
              <ListingFavouriteButton
                listing={listing}
                onChange={() => mutate()}
              />
            </HStack>
          </WStack>

          <HStack gap="3" flexWrap="wrap">
            <PriceTag
              listing={listing}
              size="lg"
              onSite
              data-testid="listing-price"
            />
            <ListingStatusBadge status={listing.status} />
          </HStack>

          <HStack gap="2" flexWrap="wrap">
            <Fact label={t.marketplace.detail.category}>
              {categories.label(listing.category)}
            </Fact>
            <Fact label={t.marketplace.detail.condition}>
              {t.marketplace.conditions[listing.condition]}
            </Fact>
          </HStack>

          {canOffer && compact && (
            <MobileOffer
              listing={listing}
              available={available}
              label={offerLabel}
              onOpen={offerSheet.onOpen}
              onOffered={() => mutate()}
            />
          )}
        </LStack>

        <LStack
          gridArea="side"
          gap="4"
          w="full"
          minW="0"
          position={{ lg: "sticky" }}
          top={{ lg: "4" }}
        >
          {listing.can_manage && (
            <ListingOwnerPanel listing={listing} onChange={() => mutate()} />
          )}

          {canOffer && isWide && (
            <Box id="offer" w="full" scrollMarginTop="4">
              <ListingOfferPanel listing={listing} onOffered={() => mutate()} />
            </Box>
          )}

          <CardBox w="full">
            <LStack gap="2">
              <styled.span fontSize="xs" color="fg.muted">
                {t.marketplace.detail.seller}
              </styled.span>
              <MemberBadge
                profile={listing.owner}
                size="md"
                name="full-horizontal"
              />
            </LStack>
          </CardBox>
        </LStack>

        <LStack gridArea="details" gap="5" w="full" minW="0">
          {listing.description && (
            <LStack
              gap="2"
              w="full"
              pt="5"
              borderTopWidth="thin"
              borderTopStyle="solid"
              borderColor="border.subtle"
            >
              <Heading size="md">{t.marketplace.detail.description}</Heading>
              <styled.p
                whiteSpace="pre-wrap"
                wordBreak="break-word"
                lineHeight="relaxed"
                maxW="prose"
              >
                {listing.description}
              </styled.p>
            </LStack>
          )}

          <LStack gap="0.5" fontSize="xs" color="fg.muted">
            <styled.span>
              {t.marketplace.postedOn.replace(
                "{date}",
                formatDate(listing.createdAt),
              )}
            </styled.span>
            <styled.span>
              {(listing.is_expired
                ? t.marketplace.expiredOn
                : t.marketplace.expiresOn
              ).replace("{date}", formatDate(listing.expires_at))}
              {!listing.is_expired &&
                ` (${formatRemaining(t, listing.expires_at)})`}
            </styled.span>
          </LStack>

          {!listing.is_own && (
            <Button
              type="button"
              size="xs"
              variant="ghost"
              alignSelf="start"
              color="fg.muted"
              onClick={report.onOpen}
            >
              <ReportIcon />
              {t.marketplace.detail.report}
            </Button>
          )}
        </LStack>
      </Grid>

      {canOffer && compact && (
        <ModalDrawer title={offerLabel} {...offerSheet}>
          <ListingOfferPanel
            listing={listing}
            mode="form"
            onOffered={async () => {
              await mutate();
              offerSheet.onClose();
            }}
          />
        </ModalDrawer>
      )}

      <ReportListingModal listing={listing} {...report} />
    </LStack>
  );
}

type MobileOfferProps = {
  listing: Listing;
  available: boolean;
  label: string;
  onOpen: () => void;
  onOffered: () => Promise<unknown>;
};

function MobileOffer({
  listing,
  available,
  label,
  onOpen,
  onOffered,
}: MobileOfferProps) {
  const t = useTranslation();
  const anchorRef = useRef<HTMLDivElement>(null);
  const [pinned, setPinned] = useState(false);

  useEffect(() => {
    const anchor = anchorRef.current;
    if (!anchor || !available) return;

    const observer = new IntersectionObserver(([entry]) => {
      if (!entry) return;
      setPinned(!entry.isIntersecting && entry.boundingClientRect.top < 0);
    });
    observer.observe(anchor);
    return () => observer.disconnect();
  }, [available]);

  return (
    <LStack gap="3" w="full">
      <ListingOfferPanel
        listing={listing}
        mode="contact"
        onOffered={onOffered}
      />

      {available ? (
        <Box ref={anchorRef} w="full">
          <Button type="button" size="lg" w="full" onClick={onOpen}>
            {label}
          </Button>
        </Box>
      ) : (
        <styled.p fontSize="sm" color="fg.muted">
          {t.marketplace.offer.unavailable}
        </styled.p>
      )}

      {available && (
        <HStack
          className={Floating()}
          position="fixed"
          top="[calc(env(safe-area-inset-top) + var(--spacing-2))]"
          insetX="2"
          zIndex="overlay"
          gap="3"
          p="2"
          pl="3"
          borderRadius="xl"
          borderWidth="thin"
          borderStyle="solid"
          borderColor="border.muted"
          transitionProperty="[opacity, transform]"
          transitionDuration="normal"
          opacity={pinned ? "full" : "0"}
          transform={pinned ? "none" : "translateY(-100%)"}
          pointerEvents={pinned ? "auto" : "none"}
          aria-hidden={!pinned}
          inert={!pinned}
          data-testid="listing-offer-bar"
        >
          <styled.span
            flex="1"
            minW="0"
            fontSize="sm"
            fontWeight="medium"
            truncate
          >
            {listing.title}
          </styled.span>
          <PriceTag listing={listing} />
          <Button type="button" size="sm" flexShrink="0" onClick={onOpen}>
            {label}
          </Button>
        </HStack>
      )}
    </LStack>
  );
}

function Fact({ label, children }: { label: string; children: ReactNode }) {
  return (
    <HStack
      gap="1"
      px="2.5"
      py="1"
      fontSize="sm"
      borderRadius="full"
      bg="bg.muted"
      title={label}
    >
      <styled.span srOnly>{label}:</styled.span>
      {children}
    </HStack>
  );
}
