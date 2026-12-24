"use client";

import { usePathname } from "next/navigation";
import { PropsWithChildren } from "react";

import { useSession } from "@/auth";
import { FeatureSpotlight } from "@/components/site/FeatureSpotlight/FeatureSpotlight";
import { MarketplaceIcon } from "@/components/ui/icons/Marketplace";
import { LinkButtonStyleProps } from "@/components/ui/link-button";
import { useTranslation } from "@/lib/i18n";
import { useMarketplacePrefetch } from "@/lib/marketplace/prefetch";
import {
  canSeeMarketplace,
  isMarketplaceBeta,
} from "@/lib/marketplace/visibility";
import { useSettings } from "@/lib/settings/settings-client";
import { spotlightConfig, spotlightStorageId } from "@/lib/settings/spotlights";
import { Box, HStack } from "@/styled-system/jsx";

import { NavigationHeader } from "../ContentNavigationList/NavigationHeader";

import { Anchor, AnchorProps, MenuItem } from "./Anchor";

export const MarketplaceID = "marketplace";
export const MarketplaceRoute = "/flohmarkt";

export function useMarketplaceVisible() {
  const session = useSession();
  const settings = useSettings(undefined, true);
  return (
    !!session &&
    settings.ready &&
    canSeeMarketplace(settings.settings.marketplace_enabled, session)
  );
}

function useMarketplaceLabel() {
  const t = useTranslation();
  const settings = useSettings(undefined, true);
  const beta =
    settings.ready && isMarketplaceBeta(settings.settings.marketplace_enabled);
  return beta
    ? `${t.nav.marketplace} (${t.marketSettings.betaBadge})`
    : t.nav.marketplace;
}

export function MarketplaceAnchor(props: AnchorProps & LinkButtonStyleProps) {
  const label = useMarketplaceLabel();
  return (
    <Anchor
      id={MarketplaceID}
      route={MarketplaceRoute}
      label={label}
      icon={<MarketplaceIcon />}
      {...props}
    />
  );
}

export function MarketplaceHeader() {
  const label = useMarketplaceLabel();
  const prefetch = useMarketplacePrefetch(MarketplaceRoute);
  return (
    <Box w="full" {...prefetch}>
      <NavigationHeader href={MarketplaceRoute} size="sm">
        <HStack gap="2">
          <MarketplaceIcon w="5" h="5" />
          {label}
        </HStack>
      </NavigationHeader>
    </Box>
  );
}

export function MarketplaceMenuItem() {
  const label = useMarketplaceLabel();
  return (
    <MenuItem
      id={MarketplaceID}
      route={MarketplaceRoute}
      label={label}
      icon={<MarketplaceIcon />}
    />
  );
}

export function MarketplaceSpotlight({
  placement,
  disabled = false,
  children,
}: PropsWithChildren<{ placement: "top" | "right"; disabled?: boolean }>) {
  const t = useTranslation();
  const pathname = usePathname();
  const settings = useSettings();
  const config = spotlightConfig(
    settings.ready ? settings.settings.metadata.spotlights : undefined,
    "marketplace",
  );
  return (
    <FeatureSpotlight
      id={spotlightStorageId("marketplace", config.version)}
      title={config.title || t.featureSpotlight.marketplace.title}
      description={
        config.description || t.featureSpotlight.marketplace.description
      }
      placement={placement}
      fullWidth={placement === "right"}
      enabled={
        !disabled &&
        settings.ready &&
        config.enabled &&
        !pathname?.startsWith(MarketplaceRoute)
      }
    >
      {children}
    </FeatureSpotlight>
  );
}
