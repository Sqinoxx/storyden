"use client";

import { ReactNode, useEffect, useRef, useState } from "react";

import { RequestError } from "@/api/common";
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
import {
  activePriceDrop,
  deletionDate,
  formatCents,
  formatDate,
  formatRemaining,
  priceDropPercent,
} from "@/lib/marketplace/marketplace";
import { rememberListing } from "@/lib/marketplace/recentlyViewed";
import { useSettings } from "@/lib/settings/settings-client";
import { Box, Grid, HStack, LStack, WStack, styled } from "@/styled-system/jsx";
import { Floating } from "@/styled-system/patterns";
import { useDisclosure } from "@/utils/useDisclosure";
import { useMediaQuery } from "@/utils/useMediaQuery";

type Props = {
  slug: string;
  initialListing?: Listing;
  panel?: {
    onChange: () => void;
    onClose: (slug?: string) => void;
  };
};

export function ListingScreen({ slug, initialListing, panel }: Props) {
  const t = useTranslation();
  const report = useDisclosure();
  const offerSheet = useDisclosure();
  const categories = useMarketCategories();
  const isWide = useMediaQuery("(min-width: 48em)");
  const settings = useSettings();
  const { data, error, mutate } = useListingGet(slug, undefined, {
    swr: { fallbackData: initialListing },
  });

  useEffect(() => {
    if (data && !data.is_own) rememberListing(data);
  }, [data]);

  const gone = error instanceof RequestError && error.status === 404;
  if (!data || gone) {
    return <UnreadyBanner error={error} />;
  }

  async function handleChange() {
    await mutate();
    panel?.onChange();
  }

  function handleDeleted() {
    panel?.onClose(slug);
    panel?.onChange();
  }

  const listing = data;
  const available =
    !listing.is_expired && listing.status !== ListingStatus.sold;
  const isFree = listing.price_type === ListingPriceType.free;
  const canOffer = !listing.is_own;
  const compact = isWide === false;
  const retentionDays = settings.ready
    ? settings.settings.marketplace_expired_retention_days
    : undefined;

  const offerLabel = listing.has_offered
    ? isFree
      ? t.marketplace.offer.interestChange
      : t.marketplace.offer.change
    : isFree
      ? t.marketplace.offer.interestTitle
      : t.marketplace.offer.title;

  return (
    <LStack gap={{ base: "4", md: "5" }}>
      {!panel && (
        <Breadcrumbs
          index={{ href: "/flohmarkt", label: t.nav.marketplace }}
          crumbs={[
            { label: listing.title, href: `/flohmarkt/${listing.slug}` },
          ]}
        />
      )}

      {listing.is_expired && (
        <styled.p
          w="full"
          px="4"
          py="3"
          fontSize="sm"
          borderRadius="xl"
          bg="bg.warning"
          data-testid="listing-expired"
        >
          {t.marketplace.detail.expired}
          {listing.is_own && retentionDays && (
            <styled.span color="fg.muted" data-testid="listing-deletion">
              {" "}
              {t.marketplace.detail.expiredDeletion.replace(
                "{date}",
                formatDate(deletionDate(listing.expires_at, retentionDays)),
              )}
            </styled.span>
          )}
        </styled.p>
      )}

      <Grid
        w="full"
        columnGap="10"
        rowGap="6"
        gridTemplateColumns={
          panel
            ? "minmax(0, 1fr)"
            : {
                base: "minmax(0, 1fr)",
                lg: "minmax(0, 7fr) minmax(0, 5fr)",
              }
        }
        alignItems="start"
      >
        <LStack gap="6" w="full" minW="0">
          <Box w="full" minW="0">
            <ListingGallery assets={listing.assets} title={listing.title} />
          </Box>

          {!panel && (
            <Box hideBelow="lg" w="full">
              <ListingDetails listing={listing} onReport={report.onOpen} />
            </Box>
          )}
        </LStack>

        <LStack
          gap="5"
          w="full"
          minW="0"
          position={panel ? undefined : { lg: "sticky" }}
          top={{
            lg: "[calc(var(--grid-row-padding-top) + var(--sizes-12) + var(--grid-row-padding-inner))]",
          }}
        >
          <LStack gap="4" w="full">
            <WStack alignItems="start" gap="3">
              <Heading
                size="2xl"
                fontWeight="bold"
                letterSpacing="tight"
                lineHeight="tight"
                wordBreak="break-word"
              >
                {listing.title}
              </Heading>
              <HStack gap="3" flexShrink="0" mt="-0.5">
                <ListingShareButton listing={listing} />
                <ListingFavouriteButton
                  listing={listing}
                  onChange={handleChange}
                />
              </HStack>
            </WStack>

            <HStack gap="3" flexWrap="wrap">
              <PriceTag
                listing={listing}
                size="lg"
                data-testid="listing-price"
              />
              <ListingStatusBadge status={listing.status} />
            </HStack>
            <PriceDropNote listing={listing} />
          </LStack>

          <styled.dl
            display="grid"
            gridTemplateColumns="auto minmax(0, 1fr)"
            columnGap="6"
            rowGap="2"
            w="full"
            fontSize="sm"
          >
            <Fact label={t.marketplace.detail.category}>
              {categories.label(listing.category)}
            </Fact>
            <Fact label={t.marketplace.detail.condition}>
              {t.marketplace.conditions[listing.condition]}
            </Fact>
            <Fact label={t.marketplace.detail.posted}>
              {formatDate(listing.createdAt)}
            </Fact>
            <Fact
              label={
                listing.is_expired
                  ? t.marketplace.detail.expiredAt
                  : t.marketplace.detail.visibleUntil
              }
            >
              {formatDate(listing.expires_at)}
              {!listing.is_expired && (
                <styled.span color="fg.muted">
                  {` (${formatRemaining(t, listing.expires_at)})`}
                </styled.span>
              )}
            </Fact>
          </styled.dl>

          {canOffer && compact && (
            <MobileOffer
              listing={listing}
              available={available}
              label={offerLabel}
              onOpen={offerSheet.onOpen}
              onOffered={handleChange}
            />
          )}

          {listing.can_manage && (
            <ListingOwnerPanel
              listing={listing}
              onChange={handleChange}
              onDeleted={panel && handleDeleted}
            />
          )}

          {canOffer && isWide && (
            <Box id="offer" w="full" scrollMarginTop="4">
              <ListingOfferPanel listing={listing} onOffered={handleChange} />
            </Box>
          )}

          <HStack
            w="full"
            gap="3"
            pt="4"
            justify="space-between"
            borderTopWidth="thin"
            borderTopStyle="solid"
            borderColor="border.subtle"
          >
            <MemberBadge
              profile={listing.owner}
              size="md"
              name="full-horizontal"
            />
            <styled.span fontSize="xs" color="fg.muted" flexShrink="0">
              {t.marketplace.detail.seller}
            </styled.span>
          </HStack>
        </LStack>

        <Box hideFrom={panel ? undefined : "lg"} w="full">
          <ListingDetails listing={listing} onReport={report.onOpen} />
        </Box>
      </Grid>

      {canOffer && compact && (
        <ModalDrawer title={offerLabel} {...offerSheet}>
          <ListingOfferPanel
            listing={listing}
            mode="form"
            onOffered={async () => {
              await handleChange();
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
          <Button
            type="button"
            size="lg"
            w="full"
            borderRadius="full"
            onClick={onOpen}
          >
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
          pl="4"
          borderRadius="full"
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
          <Button
            type="button"
            size="sm"
            flexShrink="0"
            borderRadius="full"
            onClick={onOpen}
          >
            {label}
          </Button>
        </HStack>
      )}
    </LStack>
  );
}

function ListingDetails({
  listing,
  onReport,
}: {
  listing: Listing;
  onReport: () => void;
}) {
  const t = useTranslation();
  return (
    <LStack gap="4" w="full" minW="0">
      {listing.description && (
        <LStack gap="2" w="full">
          <Heading size="lg" fontWeight="semibold">
            {t.marketplace.detail.description}
          </Heading>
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

      {!listing.is_own && (
        <Button
          type="button"
          size="xs"
          variant="ghost"
          alignSelf="start"
          color="fg.muted"
          ml="-2"
          onClick={onReport}
        >
          <ReportIcon />
          {t.marketplace.detail.report}
        </Button>
      )}
    </LStack>
  );
}

function Fact({ label, children }: { label: string; children: ReactNode }) {
  return (
    <>
      <styled.dt color="fg.muted">{label}</styled.dt>
      <styled.dd fontWeight="medium" minW="0" wordBreak="break-word">
        {children}
      </styled.dd>
    </>
  );
}

function PriceDropNote({ listing }: { listing: Listing }) {
  const t = useTranslation();
  if (listing.is_expired || listing.status === ListingStatus.sold) return null;
  const drop = activePriceDrop(listing);
  if (!drop) return null;

  return (
    <styled.p fontSize="sm" color="fg.muted" data-testid="listing-price-drop">
      <styled.span color="red.11" fontWeight="semibold">
        {t.marketplace.priceDrop.percent.replace(
          "{percent}",
          String(priceDropPercent(drop.previous_price, listing.price)),
        )}
      </styled.span>{" "}
      {t.marketplace.priceDrop.detail
        .replace("{date}", formatDate(drop.dropped_at))
        .replace("{price}", formatCents(drop.previous_price))}
    </styled.p>
  );
}
