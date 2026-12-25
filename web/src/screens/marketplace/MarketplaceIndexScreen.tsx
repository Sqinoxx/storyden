"use client";

import {
  FormEvent,
  PropsWithChildren,
  useEffect,
  useRef,
  useState,
} from "react";

import {
  ListingScopeQueryParameter,
  ListingSortQueryParameter,
  Permission,
} from "@/api/openapi-schema";
import { useSession } from "@/auth";
import { Chip, ChoiceChips } from "@/components/marketplace/ChoiceChips";
import { ListingCard } from "@/components/marketplace/ListingCard";
import {
  ListingCardBones,
  ListingGridSkeleton,
  listingGridColumns,
} from "@/components/marketplace/MarketplaceSkeletons";
import { NativeSelect } from "@/components/marketplace/NativeSelect";
import { PriceRangeSlider } from "@/components/marketplace/PriceRangeSlider";
import { RecentlyViewedListings } from "@/components/marketplace/RecentlyViewedListings";
import {
  conditionOptions,
  priceTypeOptions,
} from "@/components/marketplace/options";
import { useMarketCategories } from "@/components/marketplace/useMarketCategories";
import { ModalDrawer } from "@/components/site/Modaldrawer/Modaldrawer";
import { UnreadyBanner } from "@/components/site/Unready";
import { Button } from "@/components/ui/button";
import { Heading } from "@/components/ui/heading";
import { AddIcon } from "@/components/ui/icons/Add";
import { CloseIcon } from "@/components/ui/icons/Close";
import { FilterIcon } from "@/components/ui/icons/Filter";
import { MarketplaceIcon } from "@/components/ui/icons/Marketplace";
import { SearchIcon } from "@/components/ui/icons/Search";
import { Input } from "@/components/ui/input";
import { LinkButton } from "@/components/ui/link-button";
import {
  scrollFadeClass,
  useScrollFade,
} from "@/components/ui/scroll-fade/useScrollFade";
import { useTranslation } from "@/lib/i18n";
import { eurosToCents, formatCents } from "@/lib/marketplace/marketplace";
import { Box, Flex, Grid, HStack, LStack, styled } from "@/styled-system/jsx";
import { hasPermission } from "@/utils/permissions";
import { useBorderSpotlight } from "@/utils/useBorderSpotlight";
import { useDetailLayout } from "@/utils/useDetailLayout";
import { useDisclosure } from "@/utils/useDisclosure";
import { useFlipReflow } from "@/utils/useFlipReflow";
import { useScrollRestoration } from "@/utils/useScrollRestoration";
import { useStuck } from "@/utils/useStuck";

import styles from "./MarketplaceIndexScreen.module.css";

import { ListingDetailPanel } from "./ListingDetailPanel";
import { useInfiniteListings } from "./useInfiniteListings";
import { useListingPanel } from "./useListingPanel";
import { useMarketplaceFilters } from "./useMarketplaceFilters";

const PRIORITY_CARDS = 4;
const MAX_UPCOMING_BONES = 8;
const LOAD_MARGIN = "100000px 0px 800px";

export function MarketplaceIndexScreen() {
  const t = useTranslation();
  const scopesFadeRef = useScrollFade<HTMLDivElement>();
  const categoriesFadeRef = useScrollFade<HTMLDivElement>();
  const filtersFadeRef = useScrollFade<HTMLDivElement>();
  const { filters, params, update: updateFilters } = useMarketplaceFilters();
  const {
    summary: data,
    listings,
    error,
    failed,
    pending,
    outdated,
    hasMore,
    moreFailed,
    remaining,
    canLoadMore,
    loadMore,
    refresh,
  } = useInfiniteListings(params);
  const showGrid = !failed && !pending && listings.length > 0;
  const marketCategories = useMarketCategories();
  const session = useSession();
  const canManage = hasPermission(session, Permission.MANAGE_LISTINGS);
  const filterSheet = useDisclosure();
  const rootRef = useRef<HTMLDivElement>(null);
  const gridRef = useRef<HTMLDivElement>(null);
  const panel = useListingPanel();
  useDetailLayout(rootRef, panel.open, panel.slug);
  useFlipReflow(gridRef, showGrid ? listings.map((l) => l.id) : []);
  useBorderSpotlight(gridRef, showGrid);
  useScrollRestoration("flohmarkt", data !== undefined, "listing");

  const headerRef = useRef<HTMLDivElement>(null);
  const stuck = useStuck(headerRef);

  function update(next: Parameters<typeof updateFilters>[0]) {
    updateFilters(next);
    if (stuck) window.scrollTo({ top: 0, behavior: "instant" });
  }

  useEffect(() => {
    const lastCard = gridRef.current?.children[listings.length - 1];
    if (!lastCard || !showGrid || !canLoadMore) return;
    const observer = new IntersectionObserver(
      ([entry]) => {
        if (!entry?.isIntersecting) return;
        observer.disconnect();
        loadMore();
      },
      { rootMargin: LOAD_MARGIN },
    );
    observer.observe(lastCard);
    return () => observer.disconnect();
  }, [showGrid, canLoadMore, listings.length]);

  const lastBounds = useRef({ min: 0, max: 0 });
  if (data) {
    lastBounds.current = {
      min: Math.floor(data.price_min / 100),
      max: Math.ceil(data.price_max / 100),
    };
  }
  const bounds = lastBounds.current;

  const scope = filters.scope ?? ListingScopeQueryParameter.all;

  const [query, setQuery] = useState(filters.q);
  const pushedQuery = useRef(filters.q);

  useEffect(() => {
    if (filters.q !== pushedQuery.current) {
      pushedQuery.current = filters.q;
      setQuery(filters.q);
    }
  }, [filters.q]);

  useEffect(() => {
    if (query === pushedQuery.current) return;
    const timeout = setTimeout(() => {
      pushedQuery.current = query;
      update({ q: query });
    }, 300);
    return () => clearTimeout(timeout);
  }, [query]);

  function handleSearch(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    pushedQuery.current = query;
    update({ q: query });
  }

  function resetFilters() {
    update({
      q: "",
      category: null,
      condition: null,
      price_type: null,
      price_min: null,
      price_max: null,
    });
  }

  const scopes = [
    { value: ListingScopeQueryParameter.all, label: t.marketplace.scopeAll },
    { value: ListingScopeQueryParameter.mine, label: t.marketplace.scopeMine },
    {
      value: ListingScopeQueryParameter.favourites,
      label: t.marketplace.scopeFavourites,
    },
    ...(canManage
      ? [
          {
            value: ListingScopeQueryParameter.manage,
            label: t.marketplace.scopeManage,
          },
        ]
      : []),
  ];

  const categories = [
    { value: null as string | null, label: t.marketplace.all },
    ...marketCategories.options,
  ];

  const priceLabel =
    filters.price_min != null && filters.price_max != null
      ? `${formatCents(eurosToCents(filters.price_min))} – ${formatCents(eurosToCents(filters.price_max))}`
      : filters.price_min != null
        ? `≥ ${formatCents(eurosToCents(filters.price_min))}`
        : filters.price_max != null
          ? `≤ ${formatCents(eurosToCents(filters.price_max))}`
          : null;

  const activeFilters = [
    filters.q && { key: "q", label: `„${filters.q}“`, clear: { q: "" } },
    filters.category && {
      key: "category",
      label: marketCategories.label(filters.category),
      clear: { category: null },
    },
    filters.condition && {
      key: "condition",
      label: t.marketplace.conditions[filters.condition],
      clear: { condition: null },
    },
    filters.price_type && {
      key: "price_type",
      label: t.marketplace.priceTypes[filters.price_type],
      clear: { price_type: null },
    },
    priceLabel && {
      key: "price",
      label: priceLabel,
      clear: { price_min: null, price_max: null },
    },
  ].filter(Boolean) as {
    key: string;
    label: string;
    clear: Parameters<typeof update>[0];
  }[];

  const showRecent =
    scope === ListingScopeQueryParameter.all && activeFilters.length === 0;

  const sheetFilterCount =
    [filters.condition, filters.price_type, filters.sort].filter(
      (v) => v != null,
    ).length + (filters.price_min != null || filters.price_max != null ? 1 : 0);

  const priceSlider = (
    <PriceRangeSlider
      key={`${bounds.min}-${bounds.max}-${filters.price_min}-${filters.price_max}`}
      boundsMin={bounds.min}
      boundsMax={bounds.max}
      min={filters.price_min}
      max={filters.price_max}
      onChange={(price_min, price_max) => update({ price_min, price_max })}
    />
  );

  const sortOptions = [
    {
      value: ListingSortQueryParameter.newest,
      label: t.marketplace.sortNewest,
    },
    {
      value: ListingSortQueryParameter.price_asc,
      label: t.marketplace.sortPriceAsc,
    },
    {
      value: ListingSortQueryParameter.price_desc,
      label: t.marketplace.sortPriceDesc,
    },
  ];

  const sort = filters.sort ?? ListingSortQueryParameter.newest;

  function updateSort(value: string) {
    update({
      sort:
        value === ListingSortQueryParameter.newest
          ? null
          : (value as typeof filters.sort),
    });
  }

  const resultsLabel =
    data && !pending && !failed
      ? t.marketplace.results.replace("{count}", String(data.results))
      : "\u00a0";

  return (
    <LStack
      ref={rootRef}
      gap={{ base: "4", md: "5" }}
      css={{ "& > *:not([data-sticky])": { isolation: "isolate" } }}
    >
      <Box
        data-sticky=""
        hideFrom="md"
        position="fixed"
        top="0"
        left="0"
        right="0"
        h={HEADROOM_TOP.base}
        zIndex="[1]"
        pointerEvents="none"
        bg="bg.site"
      />

      <HStack w="full" gap="3" justify="space-between" alignItems="end">
        <LStack gap="1" minW="0" data-glide="">
          <Heading
            size="2xl"
            fontWeight="bold"
            letterSpacing="tight"
            lineHeight="tight"
          >
            {t.marketplace.title}
          </Heading>
          <styled.p
            color="fg.muted"
            fontSize="sm"
            hideBelow="md"
            maxW="full"
            truncate
          >
            {t.marketplace.description}
          </styled.p>
        </LStack>
        <LinkButton
          href="/flohmarkt/new"
          flexShrink="0"
          borderRadius="full"
          data-glide=""
        >
          <AddIcon />
          <styled.span hideFrom="md">{t.marketplace.newShort}</styled.span>
          <styled.span hideBelow="md">{t.marketplace.newListing}</styled.span>
        </LinkButton>
      </HStack>

      <LStack
        ref={headerRef}
        data-sticky=""
        data-stuck={stuck || undefined}
        w="full"
        gap={{ base: "4", md: "5" }}
        pt={{ base: "2", md: "3" }}
        mt={{ base: "-2", md: "-3" }}
        pb={{ base: "3", md: "4" }}
        mb={{ base: "-3", md: "-4" }}
        position="sticky"
        top={HEADROOM_TOP}
        zIndex="[1]"
        bg="bg.site"
        _before={{
          content: '""',
          position: "absolute",
          zIndex: "hide",
          pointerEvents: "none",
          top: HEADROOM_COVER_TOP,
          bottom: "0",
          left: "[-100vw]",
          right: "[-100vw]",
          bg: "bg.site",
          opacity: "0",
        }}
        _after={{
          content: '""',
          position: "absolute",
          top: "[100%]",
          left: "[-100vw]",
          right: "[-100vw]",
          h: "4",
          pointerEvents: "none",
          background: "scroll-fade-top",
          opacity: "0",
          transitionProperty: "[opacity]",
          transitionDuration: "fast",
        }}
        css={{
          "&[data-stuck]::before, &[data-stuck]::after": { opacity: "full" },
        }}
      >
        <HStack
          ref={scopesFadeRef}
          data-glide=""
          className={scrollFadeClass}
          w="full"
          gap={{ base: "4", md: "6" }}
          overflowX="auto"
          scrollbar="hidden"
          borderBottomWidth="thin"
          borderBottomStyle="solid"
          borderColor="border.subtle"
        >
          {scopes.map((s) => (
            <ScopeTab
              key={s.value}
              active={scope === s.value}
              favouritesTarget={
                s.value === ListingScopeQueryParameter.favourites
              }
              onClick={() =>
                update({
                  scope:
                    s.value === ListingScopeQueryParameter.all ? null : s.value,
                })
              }
            >
              {s.label}
            </ScopeTab>
          ))}
        </HStack>

        <LStack w="full" gap="3">
          <styled.form
            w="full"
            display="flex"
            gap="2"
            role="search"
            onSubmit={handleSearch}
          >
            <Box position="relative" flex="1" minW="0" data-glide="">
              <Flex
                position="absolute"
                insetY="0"
                left="3.5"
                align="center"
                pointerEvents="none"
              >
                <SearchIcon w="4" h="4" color="fg.muted" />
              </Flex>
              <Input
                name="q"
                type="search"
                enterKeyHint="search"
                h="11"
                pl="10"
                borderRadius="full"
                bg="bg.default"
                fontSize={{ base: "md", md: "sm" }}
                placeholder={t.marketplace.searchPlaceholder}
                value={query}
                onChange={(e) => setQuery(e.target.value)}
                aria-label={t.marketplace.searchPlaceholder}
              />
            </Box>
            <Button
              type="button"
              variant="outline"
              h="11"
              flexShrink="0"
              position="relative"
              px={{ base: "3.5", md: "4" }}
              borderRadius="full"
              bg="bg.default"
              aria-label={t.marketplace.filters}
              title={t.marketplace.filtersAndSort}
              onClick={filterSheet.onOpen}
              data-glide=""
            >
              <FilterIcon />
              <styled.span hideBelow="md">{t.marketplace.filters}</styled.span>
              {sheetFilterCount > 0 && (
                <styled.span
                  minW="5"
                  h="5"
                  px="1"
                  borderRadius="full"
                  bg="bg.accent"
                  color="fg.accent"
                  fontSize="xs"
                  fontWeight="semibold"
                  display="inline-flex"
                  alignItems="center"
                  justifyContent="center"
                  position={{ base: "absolute", md: "static" }}
                  top="-1"
                  right="-1"
                  aria-hidden
                >
                  {sheetFilterCount}
                </styled.span>
              )}
            </Button>
            <NativeSelect
              w="auto"
              maxW="48"
              h="11"
              px="4"
              borderRadius="full"
              hideBelow="md"
              data-glide=""
              aria-label={t.marketplace.sort}
              value={sort}
              onChange={(e) => updateSort(e.target.value)}
              options={sortOptions}
            />
          </styled.form>

          <HStack
            ref={categoriesFadeRef}
            data-glide=""
            className={scrollFadeClass}
            w={{ base: "[calc(100% + var(--spacing-4))]", md: "full" }}
            mx={{ base: "-2", md: "0" }}
            px={{ base: "2", md: "0" }}
            gap="2"
            overflowX="auto"
            scrollbar="hidden"
            scrollPaddingInline="2"
          >
            {categories.map((c) => (
              <Chip
                key={c.value ?? "all"}
                active={(filters.category ?? null) === c.value}
                onClick={() => update({ category: c.value })}
              >
                {c.label}
              </Chip>
            ))}
          </HStack>
        </LStack>
      </LStack>

      {showRecent && (
        <RecentlyViewedListings
          paused={panel.open}
          onClickCapture={panel.handleListingClick}
        />
      )}

      <HStack
        ref={filtersFadeRef}
        data-glide=""
        className={scrollFadeClass}
        w="full"
        gap="2"
        minH="8"
        overflowX="auto"
        scrollbar="hidden"
        flexWrap={{ base: "nowrap", md: "wrap" }}
      >
        <styled.span
          fontSize="sm"
          fontWeight="medium"
          whiteSpace="nowrap"
          flexShrink="0"
          mr="1"
          aria-live="polite"
        >
          {resultsLabel}
        </styled.span>
        {activeFilters.map((f) => (
          <styled.button
            key={f.key}
            type="button"
            display="inline-flex"
            flexShrink="0"
            alignItems="center"
            gap="1"
            minH="7"
            pl="2.5"
            pr="1.5"
            fontSize="xs"
            fontWeight="medium"
            borderRadius="full"
            bg="bg.emphasized"
            color="fg.default"
            cursor="pointer"
            _hover={{ bg: "bg.muted" }}
            onClick={() => update(f.clear)}
          >
            {f.label}
            <CloseIcon w="3" h="3" />
          </styled.button>
        ))}
        {activeFilters.length > 1 && (
          <Button
            type="button"
            size="xs"
            variant="ghost"
            flexShrink="0"
            color="fg.muted"
            onClick={resetFilters}
          >
            {t.marketplace.resetFilters}
          </Button>
        )}
      </HStack>

      {failed ? (
        <UnreadyBanner error={error} />
      ) : pending ? (
        <ListingGridSkeleton />
      ) : listings.length === 0 ? (
        <LStack
          w="full"
          gap="3"
          py="16"
          px="4"
          alignItems="center"
          textAlign="center"
          borderRadius="2xl"
          bg="bg.muted"
        >
          <MarketplaceIcon w="10" h="10" color="fg.subtle" />
          <styled.p
            fontSize="lg"
            fontWeight="semibold"
            data-testid="marketplace-empty"
          >
            {activeFilters.length > 0
              ? t.marketplace.emptyFiltered
              : scope === ListingScopeQueryParameter.favourites
                ? t.marketplace.emptyFavourites
                : scope === ListingScopeQueryParameter.mine
                  ? t.marketplace.emptyMine
                  : t.marketplace.empty}
          </styled.p>
          {activeFilters.length > 0 ? (
            <Button
              type="button"
              variant="outline"
              borderRadius="full"
              bg="bg.default"
              onClick={resetFilters}
            >
              {t.marketplace.resetFilters}
            </Button>
          ) : scope === ListingScopeQueryParameter.favourites ? (
            <styled.p fontSize="sm" color="fg.muted" maxW="sm">
              {t.marketplace.emptyFavouritesHint}
            </styled.p>
          ) : (
            <>
              <styled.p fontSize="sm" color="fg.muted" maxW="sm">
                {t.marketplace.emptyHint}
              </styled.p>
              <LinkButton href="/flohmarkt/new" borderRadius="full" mt="2">
                <AddIcon />
                {t.marketplace.newListing}
              </LinkButton>
            </>
          )}
        </LStack>
      ) : (
        <>
          {data?.fuzzy && filters.q && (
            <styled.p
              w="full"
              fontSize="sm"
              color="fg.muted"
              data-testid="marketplace-fuzzy"
            >
              {t.marketplace.fuzzyResults.replace("{query}", filters.q)}
            </styled.p>
          )}
          <Grid
            ref={gridRef}
            className={styles["grid"]}
            position="relative"
            w="full"
            onClickCapture={panel.handleListingClick}
            aria-busy={outdated || (hasMore && !canLoadMore && !moreFailed)}
            columnGap={{ base: "3", md: "5" }}
            rowGap={{ base: "5", md: "7" }}
            gridTemplateColumns={listingGridColumns}
          >
            {listings.map((l, i) => (
              <ListingCard
                key={l.id}
                listing={l}
                onChange={refresh}
                priority={i < PRIORITY_CARDS}
                current={l.slug === panel.slug}
              />
            ))}
            {hasMore && !moreFailed && (
              <ListingCardBones
                count={Math.min(remaining, MAX_UPCOMING_BONES)}
              />
            )}
          </Grid>

          {moreFailed && (
            <Button
              type="button"
              variant="outline"
              borderRadius="full"
              bg="bg.default"
              mx="auto"
              onClick={loadMore}
            >
              {t.actions.tryAgain}
            </Button>
          )}
        </>
      )}

      {panel.isWide && (
        <ListingDetailPanel
          slug={panel.slug}
          initialListing={listings.find((l) => l.slug === panel.slug)}
          onChange={refresh}
          onClose={panel.close}
        />
      )}

      <ModalDrawer title={t.marketplace.filtersAndSort} {...filterSheet}>
        <LStack gap="6" pt="2" w="full" minW={{ md: "md" }}>
          <SheetField label={t.marketplace.sort}>
            <ChoiceChips
              label={t.marketplace.sort}
              name="sheet-sort"
              value={sort}
              onChange={updateSort}
              options={sortOptions}
            />
          </SheetField>
          <SheetField label={t.marketplace.form.condition}>
            <ChoiceChips
              label={t.marketplace.form.condition}
              name="sheet-condition"
              value={filters.condition ?? ""}
              onChange={(v) =>
                update({ condition: (v || null) as typeof filters.condition })
              }
              options={[
                { value: "", label: t.marketplace.all },
                ...conditionOptions(t),
              ]}
            />
          </SheetField>
          <SheetField label={t.marketplace.form.priceType}>
            <ChoiceChips
              label={t.marketplace.form.priceType}
              name="sheet-price-type"
              value={filters.price_type ?? ""}
              onChange={(v) =>
                update({ price_type: (v || null) as typeof filters.price_type })
              }
              options={[
                { value: "", label: t.marketplace.all },
                ...priceTypeOptions(t),
              ]}
            />
          </SheetField>
          <SheetField label={t.marketplace.priceLabel}>
            <Box w="full" data-vaul-no-drag="">
              {priceSlider}
            </Box>
          </SheetField>
          <HStack
            w="full"
            gap="2"
            pt="4"
            borderTopWidth="thin"
            borderTopStyle="solid"
            borderColor="border.subtle"
          >
            <Button
              type="button"
              variant="ghost"
              flexShrink="0"
              onClick={() =>
                update({
                  sort: null,
                  condition: null,
                  price_type: null,
                  price_min: null,
                  price_max: null,
                })
              }
            >
              {t.marketplace.resetFilters}
            </Button>
            <Button
              type="button"
              flex="1"
              size="lg"
              borderRadius="full"
              onClick={filterSheet.onClose}
            >
              {data
                ? t.marketplace.showResults.replace(
                    "{count}",
                    String(data.results),
                  )
                : t.marketplace.filters}
            </Button>
          </HStack>
        </LStack>
      </ModalDrawer>
    </LStack>
  );
}

const HEADROOM_TOP = {
  base: "[calc(env(safe-area-inset-top) + var(--spacing-2))]",
  md: "[calc(var(--grid-row-padding-top) + var(--sizes-12) + var(--grid-row-padding-inner))]",
} as const;

const HEADROOM_COVER_TOP = {
  base: "[calc(-1 * (env(safe-area-inset-top) + var(--spacing-2)))]",
  md: "[calc(-1 * (var(--grid-row-padding-top) + var(--sizes-12) + var(--grid-row-padding-inner)))]",
} as const;

function SheetField({ label, children }: PropsWithChildren<{ label: string }>) {
  return (
    <LStack gap="2" w="full">
      <styled.span fontSize="sm" fontWeight="semibold">
        {label}
      </styled.span>
      {children}
    </LStack>
  );
}

type ToggleProps = PropsWithChildren<{
  active: boolean;
  onClick: () => void;
}>;

function ScopeTab({
  active,
  favouritesTarget,
  onClick,
  children,
}: ToggleProps & { favouritesTarget?: boolean }) {
  return (
    <styled.button
      data-favourites-target={favouritesTarget || undefined}
      type="button"
      flexShrink="0"
      position="relative"
      py="2.5"
      fontSize="sm"
      fontWeight={active ? "semibold" : "medium"}
      whiteSpace="nowrap"
      cursor="pointer"
      color={active ? "fg.default" : "fg.muted"}
      transitionProperty="common"
      transitionDuration="fast"
      _hover={{ color: "fg.default" }}
      _focusVisible={{
        outlineWidth: "medium",
        outlineStyle: "solid",
        outlineColor: "border.accent",
        borderRadius: "sm",
      }}
      _after={{
        content: '""',
        position: "absolute",
        insetX: "0",
        bottom: "0",
        h: "0.5",
        borderRadius: "full",
        bg: active ? "fg.default" : "transparent",
      }}
      aria-pressed={active}
      onClick={onClick}
    >
      {children}
    </styled.button>
  );
}
