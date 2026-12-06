"use client";

import { Portal } from "@ark-ui/react";
import { SparklesIcon } from "lucide-react";
import { PropsWithChildren, useEffect, useRef, useState } from "react";

import { Button } from "@/components/ui/button";
import { IconButton } from "@/components/ui/icon-button";
import { CloseIcon } from "@/components/ui/icons/Close";
import * as Popover from "@/components/ui/popover";
import { useTranslation } from "@/lib/i18n";
import { Box, HStack, styled } from "@/styled-system/jsx";

import { useFeatureSpotlight } from "./useFeatureSpotlight";

const Sparkles = styled(SparklesIcon);

const SHOW_DELAY_MS = 800;

type Placement = "top" | "bottom" | "left" | "right";

export type FeatureSpotlightProps = PropsWithChildren<{
  id: string;
  title: string;
  description: string;
  placement?: Placement;
  enabled?: boolean;
  fullWidth?: boolean;
}>;

export function FeatureSpotlight({
  id,
  title,
  description,
  placement = "top",
  enabled = true,
  fullWidth,
  children,
}: FeatureSpotlightProps) {
  const t = useTranslation();
  const { active, dismiss } = useFeatureSpotlight(id, enabled);
  const anchorRef = useRef<HTMLDivElement>(null);
  const [open, setOpen] = useState(false);

  useEffect(() => {
    if (!active) {
      setOpen(false);
      return;
    }
    const anchor = anchorRef.current;
    if (!anchor) return;

    let timer: number | undefined;
    const update = () => {
      window.clearTimeout(timer);
      const visible = anchor.getClientRects().length > 0;
      if (!visible) {
        setOpen(false);
        return;
      }
      timer = window.setTimeout(() => setOpen(true), SHOW_DELAY_MS);
    };

    const observer = new ResizeObserver(update);
    observer.observe(anchor);
    update();

    return () => {
      observer.disconnect();
      window.clearTimeout(timer);
    };
  }, [active]);

  const vertical = placement === "top" || placement === "bottom";

  return (
    <Popover.Root
      open={open}
      onOpenChange={(details) => {
        if (!details.open) dismiss();
      }}
      modal={false}
      autoFocus={false}
      closeOnInteractOutside={false}
      lazyMount
      unmountOnExit
      positioning={{ placement, gutter: 14, overflowPadding: 12 }}
    >
      <Popover.Anchor
        ref={anchorRef}
        position="relative"
        display="flex"
        w={fullWidth ? "full" : undefined}
        onClickCapture={active ? dismiss : undefined}
      >
        {children}
        {active && <NewDot />}
      </Popover.Anchor>

      <Portal>
        <Popover.Positioner
          animation={vertical ? "spotlight-nudge-y" : "spotlight-nudge-x"}
          _motionReduce={{ animationName: "[none]" }}
        >
          <Popover.Content
            data-testid="feature-spotlight"
            bg="bg.accent"
            color="fg.accent"
            maxW="xs"
            p="4"
            gap="2"
            borderRadius="l3"
            boxShadow="xl"
            style={
              {
                "--arrow-background": "var(--colors-bg-accent)",
              } as React.CSSProperties
            }
          >
            <Popover.Arrow>
              <Popover.ArrowTip borderWidth="none" />
            </Popover.Arrow>

            <HStack justify="space-between" gap="2">
              <HStack
                gap="1"
                px="2"
                py="0.5"
                borderRadius="full"
                bg="bg.default"
                color="fg.default"
                fontSize="xs"
                fontWeight="bold"
                letterSpacing="wider"
                textTransform="uppercase"
              >
                <Sparkles w="3" h="3" />
                {t.featureSpotlight.badge}
              </HStack>
              <Popover.CloseTrigger asChild>
                <IconButton
                  variant="ghost"
                  size="xs"
                  color="fg.accent"
                  _hover={{ bg: "transparent", opacity: "7" }}
                  aria-label={t.featureSpotlight.close}
                >
                  <CloseIcon />
                </IconButton>
              </Popover.CloseTrigger>
            </HStack>

            <Popover.Title color="fg.accent" fontWeight="bold" textStyle="md">
              {title}
            </Popover.Title>
            <Popover.Description
              color="fg.accent"
              opacity="9"
              overflowY="visible"
            >
              {description}
            </Popover.Description>

            <HStack justify="flex-end" pt="1">
              <Button
                size="xs"
                variant="solid"
                bg="bg.default"
                color="fg.default"
                _hover={{ bg: "bg.subtle" }}
                onClick={dismiss}
              >
                {t.featureSpotlight.gotIt}
              </Button>
            </HStack>
          </Popover.Content>
        </Popover.Positioner>
      </Portal>
    </Popover.Root>
  );
}

function NewDot() {
  return (
    <Box
      position="absolute"
      top="0.5"
      right="0.5"
      w="2.5"
      h="2.5"
      pointerEvents="none"
      aria-hidden
    >
      <Box
        position="absolute"
        inset="0"
        borderRadius="full"
        bg="bg.accent"
        animation="spotlight-ping"
        _motionReduce={{ animationName: "[none]" }}
      />
      <Box
        position="absolute"
        inset="0"
        borderRadius="full"
        bg="bg.accent"
        borderWidth="thin"
        borderColor="bg.default"
      />
    </Box>
  );
}
