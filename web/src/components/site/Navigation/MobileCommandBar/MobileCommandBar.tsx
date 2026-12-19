"use client";

import { CommandDock } from "@/components/site/CommandDock/CommandDock";
import { ButtonProps } from "@/components/ui/button";
import { IconButton } from "@/components/ui/icon-button";
import { MenuIcon } from "@/components/ui/icons/Menu";
import { SiteIcon } from "@/components/ui/icons/Site";
import { useTranslation } from "@/lib/i18n";
import { WStack } from "@/styled-system/jsx";

import { CloseAction } from "../../Action/Close";
import { PresenceFooter } from "../../PresenceIndicator/PresenceIndicator";
import { AccountMenu } from "../AccountMenu/AccountMenu";
import { ComposeAnchor } from "../Anchors/Compose";
import { HomeAnchor } from "../Anchors/Home";
import { LoginAnchor } from "../Anchors/Login";
import {
  MarketplaceAnchor,
  MarketplaceSpotlight,
  useMarketplaceVisible,
} from "../Anchors/Marketplace";
import { SearchAnchor } from "../Anchors/Search";
import { ContentNavigationList } from "../ContentNavigationList/ContentNavigationList";

import { NavSwitchHighlight } from "./NavSwitchHighlight";
import { useMobileCommandBar } from "./useMobileCommandBar";

type Props = {
  canRegister?: boolean;
};

export function MobileCommandBar({ canRegister }: Props) {
  const {
    isExpanded,
    onExpand,
    onClose,
    account,
    isAccountMenuOpen,
    onAccountMenuOpenChange,
  } = useMobileCommandBar();
  const marketplaceVisible = useMarketplaceVisible();

  function handleAccountMenuOpenChange(details: { open: boolean }) {
    onAccountMenuOpenChange(details.open);
  }

  return (
    <CommandDock
      isOpen={isExpanded}
      onClickOutside={onClose}
      render={() => {
        return <ContentNavigationList hideMarketplace />;
      }}
    >
      <NavSwitchHighlight>
        <WStack alignItems="center">
          {isExpanded ? (
            <>
              {account ? (
                <AccountMenu
                  account={account}
                  size="sm"
                  open={isAccountMenuOpen}
                  onOpenChange={handleAccountMenuOpenChange}
                  closeOnThemeChange
                  showNotifications
                />
              ) : (
                <SiteIcon borderRadius="md" w="8" h="8" />
              )}
              <HomeAnchor hideLabel size="sm" />
              {account ? (
                <ComposeAnchor hideLabel size="sm" />
              ) : (
                <LoginAnchor />
              )}
              {marketplaceVisible && <MarketplaceAnchor hideLabel size="sm" />}
              <SearchAnchor hideLabel size="sm" />
              <CloseAction onClick={onClose} size="sm" />
            </>
          ) : (
            <>
              {account ? (
                <AccountMenu
                  account={account}
                  size="sm"
                  open={isAccountMenuOpen}
                  onOpenChange={handleAccountMenuOpenChange}
                  closeOnThemeChange
                  showNotifications
                />
              ) : (
                <SiteIcon borderRadius="md" w="8" h="8" />
              )}
              <HomeAnchor hideLabel size="sm" />
              {account ? (
                <ComposeAnchor hideLabel size="sm" />
              ) : (
                <LoginAnchor />
              )}
              {marketplaceVisible && (
                <MarketplaceSpotlight placement="top">
                  <MarketplaceAnchor hideLabel size="sm" />
                </MarketplaceSpotlight>
              )}
              <SearchAnchor hideLabel size="sm" />
              {account && <ExpandTrigger onClick={onExpand} />}
            </>
          )}
        </WStack>
      </NavSwitchHighlight>
      {account && !isExpanded && <PresenceFooter />}
    </CommandDock>
  );
}

function ExpandTrigger(props: ButtonProps) {
  const t = useTranslation();
  return (
    <IconButton title={t.nav.mainMenu} variant="ghost" size="sm" {...props}>
      <MenuIcon />
    </IconButton>
  );
}
