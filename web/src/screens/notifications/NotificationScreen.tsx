"use client";

import { useQueryState } from "nuqs";

import {
  NotificationListResult,
  NotificationStatus,
} from "@/api/openapi-schema";
import { NotificationCardList } from "@/components/notifications/NotificationCardList";
import { useNotifications } from "@/components/notifications/useNotifications";
import { UnreadyBanner } from "@/components/site/Unready";
import { Button } from "@/components/ui/button";
import { SettingsIcon } from "@/components/ui/icons/Settings";
import { LinkButton } from "@/components/ui/link-button";
import { Switch } from "@/components/ui/switch";
import { useTranslation } from "@/lib/i18n";
import { LStack, WStack, styled } from "@/styled-system/jsx";

type Props = {
  initialData: NotificationListResult;
};

export function useNotificationScreen(props: Props) {
  const [status, setStatus] = useQueryState<NotificationStatus>("status", {
    defaultValue: "unread",
    parse(v: string) {
      switch (v) {
        case "read":
          return NotificationStatus.read;
        default:
          return NotificationStatus.unread;
      }
    },
  });
  const { ready, data, error, handlers } = useNotifications({
    initialData: props.initialData,
    status,
  });
  if (!ready) {
    return {
      ready: false as const,
      error,
    };
  }

  function handleToggleStatus(showArchived: boolean) {
    setStatus(
      showArchived ? NotificationStatus.read : NotificationStatus.unread,
    );
  }

  return {
    ready: true as const,
    data,
    status,
    handlers: {
      handleToggleStatus,
      handleMarkAs: handlers.handleMarkAs,
      handleMarkAllAsRead: handlers.handleMarkAllAsRead,
    },
  };
}

export function NotificationScreen(props: Props) {
  const t = useTranslation();
  const { ready, error, data, status, handlers } = useNotificationScreen(props);
  if (!ready) {
    return <UnreadyBanner error={error} />;
  }

  const { notifications } = data;

  const showingArchived = status === NotificationStatus.read;

  const hasUnreadNotifications = data.unreads > 0 && !showingArchived;

  return (
    <LStack>
      <WStack justifyContent="space-between" alignItems="flex-start">
        <LStack>
          <styled.h1 fontWeight="bold">{t.nav.notifications}</styled.h1>

          <Switch
            size="sm"
            checked={showingArchived}
            onCheckedChange={({ checked }) =>
              handlers.handleToggleStatus(checked)
            }
          >
            {t.notifications.archived}
          </Switch>
        </LStack>

        <WStack w="auto" flexShrink="0" gap="1">
          {hasUnreadNotifications && (
            <Button
              variant="ghost"
              size="sm"
              onClick={handlers.handleMarkAllAsRead}
            >
              {t.notifications.archiveAll}
            </Button>
          )}
          <LinkButton
            href="/settings?tab=notifications"
            variant="ghost"
            size="sm"
          >
            <SettingsIcon />
            {t.notifications.settings}
          </LinkButton>
        </WStack>
      </WStack>

      <NotificationCardList
        notifications={notifications}
        onMove={handlers.handleMarkAs}
      />
    </LStack>
  );
}
