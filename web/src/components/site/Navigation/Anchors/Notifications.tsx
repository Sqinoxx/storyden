"use client";

import Link from "next/link";

import { useNotificationList } from "@/api/openapi-client/notifications";
import { NotificationStatus } from "@/api/openapi-schema";
import { NotificationIcon } from "@/components/ui/icons/Notification";
import { LinkButtonStyleProps } from "@/components/ui/link-button";
import { Item } from "@/components/ui/menu";
import { useTranslation } from "@/lib/i18n";
import { styled } from "@/styled-system/jsx";

import { Anchor, AnchorProps, MenuItem } from "./Anchor";

export const NotificationsID = "notifications";
export const NotificationsRoute = "/notifications";
export const NotificationsLabel = "Notifications";
export const NotificationsIcon = <NotificationIcon />;

export function NotificationsAnchor(props: AnchorProps & LinkButtonStyleProps) {
  const t = useTranslation();
  return (
    <Anchor
      id={NotificationsID}
      route={NotificationsRoute}
      label={t.nav.notifications}
      icon={NotificationsIcon}
      {...props}
    />
  );
}

export function NotificationsMenuItem() {
  const t = useTranslation();
  const unreads = useUnreadNotificationCount();
  return (
    <Link href={NotificationsRoute}>
      <Item value={NotificationsID}>
        {NotificationsIcon}
        &nbsp;<span>{t.nav.notifications}</span>
        {unreads > 0 && (
          <styled.span
            ml="auto"
            px="1.5"
            minW="5"
            textAlign="center"
            borderRadius="full"
            bgColor="fg.destructive"
            color="white"
            fontSize="xs"
            fontWeight="semibold"
          >
            {unreads}
          </styled.span>
        )}
      </Item>
    </Link>
  );
}

export function useUnreadNotificationCount() {
  const { data } = useNotificationList({ status: [NotificationStatus.unread] });
  return (
    data?.notifications.filter((n) => n.status === NotificationStatus.unread)
      .length ?? 0
  );
}
