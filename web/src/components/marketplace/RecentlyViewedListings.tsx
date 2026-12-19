"use client";

import { Button } from "@/components/ui/button";
import { useTranslation } from "@/lib/i18n";
import { listingURL } from "@/lib/marketplace/marketplace";
import { useRecentListings } from "@/lib/marketplace/recentlyViewed";
import { Box, HStack, LStack, styled } from "@/styled-system/jsx";
import { getAssetURL } from "@/utils/asset";

import { ListingCardView } from "./ListingCard";

export function RecentlyViewedListings() {
  const t = useTranslation();
  const { items, clear } = useRecentListings();

  if (items.length === 0) return null;

  return (
    <LStack
      w="full"
      gap="2"
      p={{ base: "3", md: "4" }}
      bg="bg.subtle"
      borderWidth="thin"
      borderStyle="solid"
      borderColor="border.subtle"
      borderRadius="2xl"
      data-testid="marketplace-recently-viewed"
    >
      <HStack w="full" justify="space-between" gap="2">
        <styled.h2 fontSize="md" fontWeight="semibold">
          {t.marketplace.recentlyViewed}
        </styled.h2>
        <Button
          type="button"
          size="xs"
          variant="ghost"
          color="fg.muted"
          onClick={clear}
        >
          {t.marketplace.recentlyViewedClear}
        </Button>
      </HStack>
      <HStack
        w="full"
        pb="1"
        gap={{ base: "3", md: "4" }}
        alignItems="stretch"
        overflowX="auto"
        scrollbar="hidden"
        scrollSnapType="x"
              >
        {items.map((l) => (
          <Box
            key={l.id}
            flexShrink="0"
            w={{ base: "36", md: "44" }}
            scrollSnapAlign="start"
          >
            <ListingCardView
              listing={l}
              href={listingURL(l)}
              coverURL={l.cover ? getAssetURL(l.cover) : undefined}
            />
          </Box>
        ))}
      </HStack>
    </LStack>
  );
}
