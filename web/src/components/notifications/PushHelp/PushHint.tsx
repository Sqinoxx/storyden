"use client";

import { PropsWithChildren, useState } from "react";

import { IconButton } from "@/components/ui/icon-button";
import { InfoIcon } from "@/components/ui/icons/Info";
import { useTranslation } from "@/lib/i18n";
import {
  PUSH_PLATFORMS,
  PushPlatform,
  detectPushPlatform,
} from "@/lib/push/push";
import { Box, Grid, HStack, LStack, styled } from "@/styled-system/jsx";

export type PushStatusTone = "on" | "off" | "warning";

type Props = PropsWithChildren<{
  blocked?: boolean;
  tone?: PushStatusTone;
}>;

export function PushHint({ children, blocked = false, tone }: Props) {
  const t = useTranslation();
  const [open, setOpen] = useState(false);

  return (
    <LStack gap="3" w="full">
      <HStack gap="2" alignItems="center" w="full">
        <PushStatus tone={tone}>{children}</PushStatus>
        <IconButton
          size="xs"
          variant="ghost"
          flexShrink="0"
          minW={{ base: "8", md: "6" }}
          h={{ base: "8", md: "6" }}
          color={open ? "fg.default" : "fg.muted"}
          bg={open ? "bg.muted" : undefined}
          aria-label={t.push.help.label}
          aria-expanded={open}
          title={t.push.help.label}
          onClick={() => setOpen((v) => !v)}
          data-testid="push-help-toggle"
        >
          <InfoIcon />
        </IconButton>
      </HStack>
      {open && <PushGuide blocked={blocked} />}
    </LStack>
  );
}

const toneColour = {
  on: "fg.success",
  off: "fg.subtle",
  warning: "fg.warning",
} as const;

export function PushStatus({
  tone,
  children,
}: PropsWithChildren<{ tone?: PushStatusTone }>) {
  return (
    <HStack gap="2" flex="1" minW="0" alignItems="baseline">
      {tone && (
        <Box
          aria-hidden
          flexShrink="0"
          w="2"
          h="2"
          borderRadius="full"
          bg={toneColour[tone]}
          alignSelf="center"
        />
      )}
      <styled.span color="fg.muted" fontSize="sm" lineHeight="normal">
        {children}
      </styled.span>
    </HStack>
  );
}

function PushGuide({ blocked }: { blocked: boolean }) {
  const t = useTranslation();
  const [platform, setPlatform] = useState<PushPlatform>(detectPushPlatform);

  const mode = blocked ? "unblock" : "enable";
  const steps = t.push.help[mode][platform];
  const fallback = t.push.help.fallback[mode][platform];

  return (
    <LStack
      gap="4"
      p="3"
      w="full"
      borderRadius="l3"
      bg="bg.subtle"
      borderWidth="thin"
      borderColor="border.subtle"
      fontSize="sm"
      data-testid="push-help"
    >
      <Grid
        role="group"
        aria-label={t.push.help.platformLabel}
        gridTemplateColumns={{
          base: "repeat(2, minmax(0, 1fr))",
          sm: "repeat(4, minmax(0, 1fr))",
        }}
        gap="1"
        p="1"
        w="full"
        borderRadius="l2"
        bg="bg.muted"
      >
        {PUSH_PLATFORMS.map((p) => {
          const selected = p === platform;
          return (
            <styled.button
              key={p}
              type="button"
              aria-pressed={selected}
              onClick={() => setPlatform(p)}
              minH={{ base: "9", md: "8" }}
              px="2"
              borderRadius="l1"
              fontSize="sm"
              fontWeight="medium"
              whiteSpace="nowrap"
              overflow="hidden"
              textOverflow="ellipsis"
              cursor="pointer"
              color={selected ? "fg.default" : "fg.muted"}
              bg={selected ? "bg.default" : "transparent"}
              boxShadow={selected ? "xs" : undefined}
              transitionProperty="common"
              transitionDuration="fast"
              _hover={{ color: "fg.default" }}
              _focusVisible={{
                outlineWidth: "medium",
                outlineStyle: "solid",
                outlineColor: "border.accent",
              }}
            >
              {t.push.help.platforms[p]}
            </styled.button>
          );
        })}
      </Grid>

      <styled.ol display="flex" flexDirection="column" w="full" px="1">
        {steps.map((step, i) => {
          const last = i === steps.length - 1;
          return (
            <styled.li
              key={step}
              display="grid"
              gridTemplateColumns="auto 1fr"
              columnGap="3"
            >
              <Box
                display="flex"
                flexDirection="column"
                alignItems="center"
                aria-hidden
              >
                <Box
                  display="flex"
                  alignItems="center"
                  justifyContent="center"
                  flexShrink="0"
                  w="6"
                  h="6"
                  borderRadius="full"
                  bg="bg.default"
                  borderWidth="thin"
                  borderColor="border.default"
                  fontSize="xs"
                  fontWeight="semibold"
                  fontVariantNumeric="tabular-nums"
                >
                  {i + 1}
                </Box>
                {!last && (
                  <Box
                    flex="1"
                    minH="3"
                    my="1"
                    borderLeftWidth="thin"
                    borderColor="border.default"
                  />
                )}
              </Box>
              <styled.span pt="0.5" pb={last ? "0" : "3"} lineHeight="relaxed">
                {step}
              </styled.span>
            </styled.li>
          );
        })}
      </styled.ol>

      {fallback.length > 0 && (
        <LStack
          gap="1.5"
          w="full"
          pt="3"
          borderTopWidth="thin"
          borderColor="border.subtle"
        >
          <styled.p fontWeight="medium">{t.push.help.fallbackTitle}</styled.p>
          <styled.ul
            display="flex"
            flexDirection="column"
            gap="1.5"
            pl="5"
            listStyleType="disc"
            color="fg.muted"
            lineHeight="relaxed"
          >
            {fallback.map((tip) => (
              <li key={tip}>{tip}</li>
            ))}
          </styled.ul>
        </LStack>
      )}
    </LStack>
  );
}
