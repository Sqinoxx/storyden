"use client";

import { Bone, SkeletonHandoff } from "@/components/ui/skeleton";
import { Box, Grid, HStack, LStack, styled } from "@/styled-system/jsx";

export const listingGridColumns = {
  base: "repeat(2, minmax(0, 1fr))",
  _containerMedium: "repeat(3, minmax(0, 1fr))",
  _containerLarge: "repeat(4, minmax(0, 1fr))",
};

const TITLE_WIDTHS = ["3/4", "2/3", "4/5", "1/2"] as const;

export function ListingCardBones({ count }: { count: number }) {
  return Array.from({ length: count }, (_, i) => (
    <LStack
      key={i}
      aria-hidden="true"
      gap="0"
      overflow="hidden"
      bg="bg.default"
      borderWidth="thin"
      borderStyle="solid"
      borderColor="border.subtle"
      borderRadius="xl"
    >
      <Bone w="full" h="auto" aspectRatio="[1/1]" borderRadius="none" />
      <LStack gap="2" p="3" w="full">
        <Bone h="4" w={TITLE_WIDTHS[i % TITLE_WIDTHS.length]} />
        <Bone h="3" w="1/3" />
      </LStack>
    </LStack>
  ));
}

export function ListingGridBones({ count = 8 }: { count?: number }) {
  return (
    <Grid
      w="full"
      columnGap={{ base: "3", md: "5" }}
      rowGap={{ base: "5", md: "7" }}
      gridTemplateColumns={listingGridColumns}
    >
      <ListingCardBones count={count} />
    </Grid>
  );
}

export function ListingGridSkeleton() {
  return (
    <SkeletonHandoff immediate>
      <ListingGridBones />
    </SkeletonHandoff>
  );
}

export function MarketplaceIndexSkeleton() {
  return (
    <SkeletonHandoff immediate>
      <LStack gap={{ base: "4", md: "5" }}>
        <HStack w="full" gap="3" justify="space-between" alignItems="end">
          <LStack gap="2" minW="0">
            <Bone h="8" w="40" />
            <Bone h="3" w="64" hideBelow="md" />
          </LStack>
          <Bone shape="pill" h="10" w="36" flexShrink="0" />
        </HStack>

        <HStack
          w="full"
          gap="4"
          pb="2"
          borderBottomWidth="thin"
          borderBottomStyle="solid"
          borderColor="border.subtle"
        >
          <Bone h="5" w="16" />
          <Bone h="5" w="20" />
          <Bone h="5" w="24" />
        </HStack>

        <HStack w="full" gap="2">
          <Box flex="1" minW="0">
            <Bone h="11" w="full" borderRadius="full" />
          </Box>
          <Bone h="11" w={{ base: "11", md: "28" }} borderRadius="full" />
        </HStack>

        <HStack w="full" gap="2" overflow="hidden">
          {(["20", "24", "16", "28", "20"] as const).map((w, i) => (
            <Bone key={i} shape="pill" h="8" w={w} flexShrink="0" />
          ))}
        </HStack>

        <ListingGridBones />
      </LStack>
    </SkeletonHandoff>
  );
}

export function ListingSkeleton() {
  return (
    <SkeletonHandoff immediate>
      <LStack gap={{ base: "4", md: "5" }}>
        <HStack gap="2">
          <Bone h="4" w="20" />
          <Bone h="4" w="40" />
        </HStack>

        <Grid
          w="full"
          columnGap="10"
          rowGap="6"
          gridTemplateColumns={{
            base: "minmax(0, 1fr)",
            lg: "minmax(0, 7fr) minmax(0, 5fr)",
          }}
          alignItems="start"
        >
          <LStack gap="3" w="full" minW="0">
            <Bone w="full" h="auto" aspectRatio="[4/3]" borderRadius="xl" />
            <HStack gap="2">
              {Array.from({ length: 4 }, (_, i) => (
                <Bone key={i} h="14" w="14" borderRadius="md" />
              ))}
            </HStack>
          </LStack>

          <LStack gap="5" w="full" minW="0">
            <LStack gap="3" w="full">
              <Bone h="8" w="4/5" />
              <Bone shape="pill" h="9" w="32" />
            </LStack>

            <styled.dl
              display="grid"
              gridTemplateColumns="auto minmax(0, 1fr)"
              columnGap="6"
              rowGap="3"
              w="full"
            >
              {(["1/2", "1/3", "2/5", "3/5"] as const).map((w, i) => (
                <Box key={i} display="contents">
                  <Bone h="3" w="20" />
                  <Bone h="3" w={w} />
                </Box>
              ))}
            </styled.dl>

            <Bone h="11" w="full" borderRadius="full" />

            <LStack gap="2" w="full">
              <Bone h="3" w="full" />
              <Bone h="3" w="11/12" />
              <Bone h="3" w="2/3" />
            </LStack>
          </LStack>
        </Grid>
      </LStack>
    </SkeletonHandoff>
  );
}
