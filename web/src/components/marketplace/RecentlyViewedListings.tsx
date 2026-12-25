"use client";

import { MouseEventHandler, useEffect, useId, useState } from "react";

import { Button } from "@/components/ui/button";
import { ChevronDownIcon } from "@/components/ui/icons/Chevron";
import {
  scrollFadeClass,
  useScrollFade,
} from "@/components/ui/scroll-fade/useScrollFade";
import { useTranslation } from "@/lib/i18n";
import { listingURL } from "@/lib/marketplace/marketplace";
import { useRecentListings } from "@/lib/marketplace/recentlyViewed";
import { Box, HStack, LStack, styled } from "@/styled-system/jsx";
import { getAssetURL } from "@/utils/asset";

import { ListingCardView } from "./ListingCard";

const OPEN_KEY = "storyden:marketplace:recently-viewed-open";
const PEEK = 5;
const EASE = "[cubic-bezier(0.65, 0, 0.35, 1)]";

type Props = {
  paused?: boolean;
  onClickCapture?: MouseEventHandler<HTMLElement>;
};

export function RecentlyViewedListings({ paused, onClickCapture }: Props) {
  const t = useTranslation();
  const { items, clear } = useRecentListings(paused);
  const [open, setOpen] = useState(false);
  const panelId = useId();
  const fadeRef = useScrollFade<HTMLDivElement>();

  useEffect(() => {
    try {
      setOpen(window.localStorage.getItem(OPEN_KEY) === "1");
    } catch {}
  }, []);

  function toggle() {
    const next = !open;
    setOpen(next);
    try {
      window.localStorage.setItem(OPEN_KEY, next ? "1" : "0");
    } catch {}
  }

  if (items.length === 0) return null;

  const peek = items.slice(0, PEEK);

  return (
    <LStack
      w="full"
      gap="0"
      p={{ base: "2", md: "3" }}
      bg="bg.subtle"
      borderWidth="thin"
      borderStyle="solid"
      borderColor="border.subtle"
      borderRadius="2xl"
      onClickCapture={onClickCapture}
      data-glide=""
      data-testid="marketplace-recently-viewed"
      data-open={open}
    >
      <HStack w="full" justify="space-between" gap="2">
        <styled.button
          type="button"
          onClick={toggle}
          aria-expanded={open}
          aria-controls={panelId}
          display="flex"
          alignItems="center"
          gap="3"
          flex="1"
          minW="0"
          px="2"
          py="1.5"
          borderRadius="xl"
          cursor="pointer"
          textAlign="left"
          _hover={{ bg: "bg.muted" }}
          _focusVisible={{
            outlineWidth: "medium",
            outlineStyle: "solid",
            outlineColor: "colorPalette.default",
          }}
        >
          <styled.h2
            fontSize={{ base: "md", md: "lg" }}
            fontWeight="semibold"
            flexShrink="0"
          >
            {t.marketplace.recentlyViewed}
          </styled.h2>

          <HStack gap="0" aria-hidden>
            {peek.map((l, i) => (
              <Box
                key={l.id}
                opacity={open ? "0" : "1"}
                transform={
                  open ? "translateX(-6px) scale(0.85)" : "translateX(0) scale(1)"
                }
                transitionProperty="[opacity, transform]"
                transitionDuration="slow"
                transitionTimingFunction={EASE}
                style={{
                  transitionDelay: `${(open ? i : peek.length - 1 - i) * 35}ms`,
                }}
                _motionReduce={{ transitionDuration: "[0s]" }}
                w={{ base: "7", md: "10" }}
                h={{ base: "7", md: "10" }}
                ml={i === 0 ? "0" : { base: "-2", md: "-3" }}
                borderRadius="lg"
                borderWidth="medium"
                borderStyle="solid"
                borderColor="bg.subtle"
                bg="bg.emphasized"
                boxShadow="sm"
                overflow="hidden"
                flexShrink="0"
              >
                {l.cover && (
                  <styled.img
                    src={getAssetURL(l.cover)}
                    alt=""
                    w="full"
                    h="full"
                    objectFit="cover"
                    loading="lazy"
                  />
                )}
              </Box>
            ))}
            {items.length > PEEK && (
              <styled.span
                ml={{ base: "1.5", md: "2" }}
                opacity={open ? "0" : "1"}
                transitionProperty="[opacity]"
                transitionDuration="slow"
                transitionTimingFunction={EASE}
                _motionReduce={{ transitionDuration: "[0s]" }}
                fontSize={{ base: "xs", md: "sm" }}
                fontWeight="medium"
                color="fg.muted"
              >
                +{items.length - PEEK}
              </styled.span>
            )}
          </HStack>

          <ChevronDownIcon
            ml="auto"
            w={{ base: "4", md: "5" }}
            h={{ base: "4", md: "5" }}
            flexShrink="0"
            color="fg.default"
            transform={open ? "rotate(180deg)" : "rotate(0deg)"}
            transitionProperty="[transform]"
            transitionDuration="slower"
            transitionTimingFunction={EASE}
            _motionReduce={{ transitionDuration: "[0s]" }}
          />
        </styled.button>

        <Button
          type="button"
          size="xs"
          variant="subtle"
          color="fg.default"
          onClick={clear}
        >
          {t.marketplace.recentlyViewedClear}
        </Button>
      </HStack>

      <Box
        id={panelId}
        w="full"
        display="grid"
        gridTemplateRows={open ? "1fr" : "0fr"}
        transitionProperty="[grid-template-rows]"
        transitionDuration="slower"
        transitionTimingFunction={EASE}
        _motionReduce={{ transitionDuration: "[0s]" }}
        inert={!open}
      >
        <Box overflow="hidden" minH="0">
          <HStack
            ref={fadeRef}
            className={scrollFadeClass}
            w="full"
            pt="2"
            px="1"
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
        </Box>
      </Box>
    </LStack>
  );
}
