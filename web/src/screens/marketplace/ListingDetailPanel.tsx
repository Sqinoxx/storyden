"use client";

import {
  AnimatePresence,
  MotionConfig,
  motion,
  useReducedMotion,
} from "framer-motion";
import { Maximize2 } from "lucide-react";
import { useEffect, useRef } from "react";
import { createPortal } from "react-dom";

import { Listing } from "@/api/openapi-schema";
import { IconButton } from "@/components/ui/icon-button";
import { CloseIcon } from "@/components/ui/icons/Close";
import { LinkButton } from "@/components/ui/link-button";
import { useTranslation } from "@/lib/i18n";
import { css } from "@/styled-system/css";
import { Box, HStack } from "@/styled-system/jsx";
import { DETAIL_DURATION_MS, DETAIL_EASING } from "@/utils/useDetailLayout";

import { ListingScreen } from "./ListingScreen";

const SLIDE = { duration: DETAIL_DURATION_MS / 1000, ease: DETAIL_EASING };
const OFFSCREEN = { transform: "translateX(110%)" };
const ONSCREEN = { transform: "translateX(0%)" };

type Props = {
  slug: string | null;
  initialListing?: Listing;
  onChange: () => void;
  onClose: (slug?: string) => void;
};

export function ListingDetailPanel({
  slug,
  initialListing,
  onChange,
  onClose,
}: Props) {
  const t = useTranslation();
  const reducedMotion = useReducedMotion();
  const panelRef = useRef<HTMLElement>(null);

  useEffect(() => {
    if (slug) panelRef.current?.focus({ preventScroll: true });
  }, [slug]);

  const container = document.getElementById("navigation__fixed");
  if (!container) return null;

  return createPortal(
    <MotionConfig reducedMotion="user">
      <AnimatePresence initial={false}>
        {slug && (
          <motion.aside
            key="listing-panel"
            ref={panelRef}
            tabIndex={-1}
            aria-label={t.marketplace.detail.panel}
            data-testid="listing-panel"
            className={panelClass}
            initial={OFFSCREEN}
            animate={ONSCREEN}
            exit={OFFSCREEN}
            transition={reducedMotion ? { duration: 0 } : SLIDE}
          >
            <HStack
              justify="space-between"
              flexShrink="0"
              p="2"
              borderBottomWidth="thin"
              borderBottomStyle="solid"
              borderColor="border.subtle"
            >
              <LinkButton
                href={`/flohmarkt/${slug}`}
                size="sm"
                variant="ghost"
                color="fg.muted"
              >
                <Maximize2 />
                {t.marketplace.detail.openFullPage}
              </LinkButton>
              <IconButton
                type="button"
                size="sm"
                variant="ghost"
                aria-label={t.actions.close}
                title={t.actions.close}
                onClick={() => onClose()}
              >
                <CloseIcon />
              </IconButton>
            </HStack>

            <Box position="relative" flex="1" minH="0">
              <AnimatePresence initial={false}>
                <motion.div
                  key={slug}
                  className={contentClass}
                  initial={{ opacity: 0, y: 12 }}
                  animate={{
                    opacity: 1,
                    y: 0,
                    transition: {
                      duration: 0.24,
                      delay: 0.06,
                      ease: "easeOut",
                    },
                  }}
                  exit={{
                    opacity: 0,
                    pointerEvents: "none",
                    transition: { duration: 0.12 },
                  }}
                >
                  <ListingScreen
                    slug={slug}
                    initialListing={initialListing}
                    panel={{ onChange, onClose }}
                  />
                </motion.div>
              </AnimatePresence>
            </Box>
          </motion.aside>
        )}
      </AnimatePresence>
    </MotionConfig>,
    container,
  );
}

const panelClass = css({
  gridArea: "[rightbar]",
  justifySelf: "end",
  w: "[var(--detail-panel-width)]",
  minH: "0",
  display: "flex",
  flexDir: "column",
  overflow: "hidden",
  pointerEvents: "auto",
  bg: "bg.default",
  borderWidth: "thin",
  borderStyle: "solid",
  borderColor: "border.default",
  borderRadius: "xl",
  boxShadow: "lg",
  _focusVisible: { outline: "none" },
});

const contentClass = css({
  position: "absolute",
  inset: "0",
  p: "5",
  overflowY: "auto",
  overscrollBehavior: "contain",
});
