"use client";

import { MenuSelectionDetails, Portal } from "@ark-ui/react";
import { useState } from "react";

import { Account, Permission } from "@/api/openapi-schema";
import { BugReportModal } from "@/components/bug-report/BugReportModal";
import { MemberAvatar } from "@/components/member/MemberBadge/MemberAvatar";
import { MemberBadge } from "@/components/member/MemberBadge/MemberBadge";
import * as Menu from "@/components/ui/menu";
import { useTranslation } from "@/lib/i18n";
import { Box } from "@/styled-system/jsx";
import {
  canAccessAdminArea,
  canManageTags,
  hasPermission,
  isModeratorOrAdmin,
} from "@/utils/permissions";
import { useDisclosure } from "@/utils/useDisclosure";

import { AdminMenuItem } from "../Anchors/Admin";
import { BugReportID, BugReportMenuItem } from "../Anchors/BugReport";
import { DraftsMenuItem } from "../Anchors/Drafts";
import { LanguageMenuItem } from "../Anchors/Language";
import { LogoutMenuItem } from "../Anchors/Logout";
import {
  NotificationsMenuItem,
  useUnreadNotificationCount,
} from "../Anchors/Notifications";
import { ProfileMenuItem } from "../Anchors/Profile";
import { QueueMenuItem } from "../Anchors/Queue";
import { ReportsMenuItem } from "../Anchors/Reports";
import { SettingsMenuItem } from "../Anchors/Settings";
import { SuggestionID, SuggestionMenuItem } from "../Anchors/Suggestion";
import { TagManagementMenuItem, TagsMenuItem } from "../Anchors/Tags";
import { ThemeMenuItem } from "../Anchors/Theme";
import { TrashMenuItem } from "../Anchors/Trash";

import { BuildInfo } from "./BuildInfo";
import {
  InvitationID,
  InvitationMenuItem,
  InvitationModal,
  useInvitation,
} from "./InvitationMenuItem";
import { ServerLoadBadge } from "./ServerLoadBadge";

type Props = {
  account: Account;
  size?: "sm" | "md";
  open?: boolean;
  onOpenChange?: (details: { open: boolean }) => void;
  closeOnThemeChange?: boolean;
  showNotifications?: boolean;
};

export function AccountMenu({
  account,
  size = "md",
  open,
  onOpenChange,
  closeOnThemeChange = false,
  showNotifications = false,
}: Props) {
  const t = useTranslation();
  const isAdmin = hasPermission(account, Permission.ADMINISTRATOR);
  const canAccessAdmin = canAccessAdminArea(account);
  const canCreateInvitations = hasPermission(
    account,
    Permission.CREATE_INVITATION,
  );
  const isStaff = isModeratorOrAdmin(account);
  const isTagManager = canManageTags(account);
  const invitationDisclosure = useDisclosure();
  const invitation = useInvitation();
  const bugReportDisclosure = useDisclosure();
  const suggestionDisclosure = useDisclosure();
  const [internalOpen, setInternalOpen] = useState(false);
  const menuOpen = open ?? internalOpen;
  const unreadNotifications = useUnreadNotificationCount();
  const showUnreadDot = showNotifications && unreadNotifications > 0;

  function handleOpenChange(details: { open: boolean }) {
    setInternalOpen(details.open);
    onOpenChange?.(details);
  }

  async function handleInvitationSelect() {
    invitationDisclosure.onOpen();
    await invitation.createInvitation();
  }

  function handleSelect(details: MenuSelectionDetails) {
    if (details.value === InvitationID) {
      void handleInvitationSelect();
    }
    if (details.value === BugReportID) {
      bugReportDisclosure.onOpen();
    }
    if (details.value === SuggestionID) {
      suggestionDisclosure.onOpen();
    }
  }

  return (
    <>
      <Menu.Root
        size="md"
        open={open}
        onOpenChange={handleOpenChange}
        onSelect={handleSelect}
        positioning={{
          fitViewport: true,
          slide: true,
          strategy: size === "sm" ? "fixed" : "absolute",
          placement: "bottom-end",
          shift: size === "md" ? 24 : 0,
        }}
      >
        <Menu.Trigger
          cursor="pointer"
          aria-label={t.nav.accountMenu}
          position="relative"
        >
          <MemberAvatar profile={account} size={size} />
          {showUnreadDot && (
            <Box
              position="absolute"
              top="0"
              right="0"
              w="2.5"
              h="2.5"
              borderRadius="full"
              bgColor="fg.destructive"
              borderWidth="thin"
              borderColor="bg.default"
            />
          )}
        </Menu.Trigger>

        <Portal>
          <Menu.Positioner>
            <Menu.Content minW="72" userSelect="none">
              <Menu.ItemGroup id="account">
                <Menu.ItemGroupLabel display="flex" gap="2" alignItems="center">
                  <MemberBadge
                    profile={account}
                    as="link"
                    size="md"
                    name="full-vertical"
                  />
                </Menu.ItemGroupLabel>

                <Menu.Separator />

                <ProfileMenuItem handle={account.handle} />
                {showNotifications && <NotificationsMenuItem />}
                <SettingsMenuItem />
                {canAccessAdmin && <AdminMenuItem />}
                {canCreateInvitations && <InvitationMenuItem />}
              </Menu.ItemGroup>

              <Menu.ItemGroup id="content">
                <DraftsMenuItem />
                <TrashMenuItem />
                {isStaff && <QueueMenuItem />}
                <ReportsMenuItem />
                <TagsMenuItem />
                {isTagManager && <TagManagementMenuItem />}
                <SuggestionMenuItem />
                <BugReportMenuItem />
              </Menu.ItemGroup>

              <Menu.Separator />

              <Menu.ItemGroup id="language">
                <LanguageMenuItem />
                <ThemeMenuItem closeOnSelect={closeOnThemeChange} />
              </Menu.ItemGroup>

              <Menu.Separator />

              <Menu.ItemGroup id="logout">
                <LogoutMenuItem />
              </Menu.ItemGroup>

              {isAdmin && <ServerLoadBadge active={menuOpen} />}
              {isAdmin && <BuildInfo />}
            </Menu.Content>
          </Menu.Positioner>
        </Portal>
      </Menu.Root>

      <InvitationModal
        isOpen={invitationDisclosure.isOpen}
        invitation={invitation.invitation}
        onRetry={invitation.createInvitation}
        onClose={invitationDisclosure.onClose}
      />

      <BugReportModal
        isOpen={bugReportDisclosure.isOpen}
        onOpen={bugReportDisclosure.onOpen}
        onClose={bugReportDisclosure.onClose}
      />

      <BugReportModal
        variant="suggestion"
        isOpen={suggestionDisclosure.isOpen}
        onOpen={suggestionDisclosure.onOpen}
        onClose={suggestionDisclosure.onClose}
      />
    </>
  );
}
