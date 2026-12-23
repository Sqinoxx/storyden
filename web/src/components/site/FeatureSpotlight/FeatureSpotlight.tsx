"use client";

import { Portal } from "@ark-ui/react";
import { SparklesIcon } from "lucide-react";
import {
  MouseEventHandler,
  PropsWithChildren,
  forwardRef,
  useEffect,
  useRef,
  useState,
} from "react";

import { Button } from "@/components/ui/button";
import { IconButton } from "@/components/ui/icon-button";
import { CloseIcon } from "@/components/ui/icons/Close";
import * as Popover from "@/components/ui/popover";
import { useTranslation } from "@/lib/i18n";
import { Box, Flex, HStack, VStack, styled } from "@/styled-system/jsx";

import { useFeatureSpotlight } from "./useFeatureSpotlight";

const Sparkles = styled(SparklesIcon);

const SHOW_DELAY_MS = 800;
const CHECK_INTERVAL_MS = 250;

function isShown(element: HTMLElement) {
  if (element.getClientRects().length === 0) return false;
  if (typeof element.checkVisibility !== "function") return true;
  return element.checkVisibility({
    checkOpacity: true,
    checkVisibilityCSS: true,
  });
}

const OPEN_OVERLAYS = ["menu", "dialog", "select", "combobox", "popover"]
  .map(
    (scope) =>
      `[data-scope="${scope}"][data-part="content"][data-state="open"]:not([data-testid="feature-spotlight"])`,
  )
  .concat('[data-vaul-drawer][data-state="open"]')
  .join(",");

function openOverlays(anchor: HTMLElement) {
  return Array.from(
    document.querySelectorAll<HTMLElement>(OPEN_OVERLAYS),
  ).filter((overlay) => !overlay.contains(anchor) && isShown(overlay));
}

function layerIndex(element: HTMLElement) {
  return Number(element.style.getPropertyValue("--layer-index") || -1);
}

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
  const { active, dismiss } = useFeatureSpotlight(id, enabled);
  const anchorRef = useRef<HTMLDivElement>(null);
  const [open, setOpen] = useState(false);
  const contentRef = useRef<HTMLDivElement>(null);
  const [covered, setCovered] = useState(false);

  useEffect(() => {
    if (!active) {
      setOpen(false);
      return;
    }
    const anchor = anchorRef.current;
    if (!anchor) return;

    let visibleSince: number | undefined;
    const check = () => {
      if (!isShown(anchor)) {
        visibleSince = undefined;
        setOpen(false);
        return;
      }
      const overlays = openOverlays(anchor);
      setCovered(overlays.length > 0);
      if (overlays.length > 0) {
        visibleSince = undefined;
        // Closing a layer also dismisses every layer stacked above it.
        const bubble = contentRef.current;
        const isBelowOverlay =
          bubble &&
          overlays.some((overlay) => layerIndex(overlay) > layerIndex(bubble));
        if (!isBelowOverlay) setOpen(false);
        return;
      }
      visibleSince ??= Date.now();
      if (Date.now() - visibleSince >= SHOW_DELAY_MS) setOpen(true);
    };

    check();
    const interval = window.setInterval(check, CHECK_INTERVAL_MS);
    return () => window.clearInterval(interval);
  }, [active]);

  const vertical = placement === "top" || placement === "bottom";

  return (
    <Popover.Root
      open={open}
      onEscapeKeyDown={dismiss}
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
          visibility={covered ? "hidden" : undefined}
        >
          <Popover.Content
            ref={contentRef}
            data-testid="feature-spotlight"
            {...bubbleStyle}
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
              <SpotlightBadge />
              <SpotlightCloseButton onClick={dismiss} />
            </HStack>

            <Popover.Title {...titleStyle}>{title}</Popover.Title>
            <Popover.Description {...descriptionStyle}>
              {description}
            </Popover.Description>

            <HStack justify="flex-end" pt="1">
              <SpotlightGotItButton onClick={dismiss} />
            </HStack>
          </Popover.Content>
        </Popover.Positioner>
      </Portal>
    </Popover.Root>
  );
}

type SpotlightButtonProps = {
  onClick?: MouseEventHandler<HTMLButtonElement>;
  tabIndex?: number;
};

const bubbleStyle = {
  bg: "bg.accent",
  color: "fg.accent",
  maxW: "xs",
  p: "4",
  gap: "2",
  borderRadius: "l3",
  boxShadow: "xl",
} as const;

const titleStyle = {
  color: "fg.accent",
  fontWeight: "bold",
  textStyle: "md",
} as const;

const descriptionStyle = {
  color: "fg.accent",
  opacity: "9",
  textStyle: "sm",
  overflowY: "visible",
} as const;

function SpotlightBadge() {
  const t = useTranslation();
  return (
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
  );
}

const SpotlightCloseButton = forwardRef<
  HTMLButtonElement,
  SpotlightButtonProps
>(function SpotlightCloseButton(props, ref) {
  const t = useTranslation();
  return (
    <IconButton
      ref={ref}
      variant="ghost"
      size="xs"
      color="fg.accent"
      _hover={{ bg: "transparent", opacity: "7" }}
      aria-label={t.featureSpotlight.close}
      {...props}
    >
      <CloseIcon />
    </IconButton>
  );
});

function SpotlightGotItButton(props: SpotlightButtonProps) {
  const t = useTranslation();
  return (
    <Button
      size="xs"
      variant="solid"
      bg="bg.default"
      color="fg.default"
      _hover={{ bg: "bg.subtle" }}
      {...props}
    >
      {t.featureSpotlight.gotIt}
    </Button>
  );
}

export function FeatureSpotlightPreview({
  title,
  description,
  children,
}: PropsWithChildren<{ title: string; description: string }>) {
  return (
    <VStack gap="0" data-testid="spotlight-preview" aria-hidden>
      <Flex direction="column" {...bubbleStyle} w="full">
        <HStack justify="space-between" gap="2">
          <SpotlightBadge />
          <SpotlightCloseButton tabIndex={-1} />
        </HStack>
        <styled.p {...titleStyle}>{title}</styled.p>
        <styled.p {...descriptionStyle}>{description}</styled.p>
        <HStack justify="flex-end" pt="1">
          <SpotlightGotItButton tabIndex={-1} />
        </HStack>
      </Flex>
      <Box
        w="3"
        h="3"
        mt="-1.5"
        bg="bg.accent"
        transform="rotate(45deg)"
        borderRadius="xs"
      />
      <Box position="relative" mt="2">
        {children}
        <NewDot />
      </Box>
    </VStack>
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
