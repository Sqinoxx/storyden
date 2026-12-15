"use client";

import { PropsWithChildren, useState } from "react";

import { Button } from "@/components/ui/button";
import { IconButton } from "@/components/ui/icon-button";
import { InfoIcon } from "@/components/ui/icons/Info";
import { useTranslation } from "@/lib/i18n";
import {
  PUSH_PLATFORMS,
  PushPlatform,
  detectPushPlatform,
} from "@/lib/push/push";
import { Grid, HStack, LStack, styled } from "@/styled-system/jsx";

type Props = PropsWithChildren<{
  blocked?: boolean;
}>;

export function PushHint({ children, blocked = false }: Props) {
  const t = useTranslation();
  const [open, setOpen] = useState(false);

  return (
    <LStack gap="2" w="full">
      <HStack gap="1" alignItems="start" w="full">
        <styled.span color="fg.muted" fontSize="sm" flex="1" minW="0" pt="1">
          {children}
        </styled.span>
        <IconButton
          size="xs"
          variant="ghost"
          flexShrink="0"
          minW={{ base: "8", md: "6" }}
          h={{ base: "8", md: "6" }}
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

function PushGuide({ blocked }: { blocked: boolean }) {
  const t = useTranslation();
  const [platform, setPlatform] = useState<PushPlatform>(detectPushPlatform);

  const steps = blocked
    ? t.push.help.unblock[platform]
    : t.push.help.enable[platform];

  return (
    <LStack
      gap="3"
      p="3"
      borderRadius="l2"
      bg="bg.subtle"
      fontSize="sm"
      data-testid="push-help"
    >
      <Grid
        gridTemplateColumns={{ base: "repeat(2, minmax(0, 1fr))", sm: "repeat(4, minmax(0, 1fr))" }}
        gap="2"
        w="full"
      >
        {PUSH_PLATFORMS.map((p) => (
          <Button
            key={p}
            size={{ base: "sm", md: "xs" }}
            w="full"
            variant={p === platform ? "solid" : "outline"}
            onClick={() => setPlatform(p)}
            aria-pressed={p === platform}
          >
            {t.push.help.platforms[p]}
          </Button>
        ))}
      </Grid>
      <styled.ol
        display="flex"
        flexDirection="column"
        gap="2"
        pl="5"
        lineHeight="relaxed"
        listStyleType="decimal"
      >
        {steps.map((step) => (
          <li key={step}>{step}</li>
        ))}
      </styled.ol>
    </LStack>
  );
}
