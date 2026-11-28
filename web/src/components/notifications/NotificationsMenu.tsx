import { Portal } from "@ark-ui/react";
import Link from "next/link";

import { DatagraphItem } from "@/api/openapi-schema";
import { MemberAvatar } from "@/components/member/MemberBadge/MemberAvatar";
import { Button } from "@/components/ui/button";
import { IconButton } from "@/components/ui/icon-button";
import { ArchiveIcon } from "@/components/ui/icons/Archive";
import { SettingsIcon } from "@/components/ui/icons/Settings";
import { LinkButton } from "@/components/ui/link-button";
import * as Menu from "@/components/ui/menu";
import { getCommonProperties } from "@/lib/datagraph/item";
import { useLanguage } from "@/lib/i18n";
import {
  Box,
  Center,
  HStack,
  LStack,
  WStack,
  styled,
} from "@/styled-system/jsx";
import { hstack } from "@/styled-system/patterns";
import { timestamp } from "@/utils/date";
import { deriveError } from "@/utils/error";

import { NotificationsTrigger } from "./NotificationsTrigger";
import { NotificationItem } from "./item";
import {
  Props as NotificationsProps,
  useNotifications,
} from "./useNotifications";

type Props = NotificationsProps & {
  size?: "sm" | "md";
};

export function NotificationsMenu({ size = "md", ...props }: Props) {
  const { t, language } = useLanguage();
  const { ready, error, data, handlers } = useNotifications(props);
  if (!ready) {
    return (
      <NotificationsTrigger
        hideLabel
        size={size}
        variant="ghost"
        disabled
        title={deriveError(error)}
      />
    );
  }

  const { unreads, notifications } = data;

  const isEmpty = notifications.length === 0;

  return (
    <Menu.Root closeOnSelect={false}>
      <Menu.Trigger cursor="pointer" position="relative" asChild>
        <NotificationsTrigger
          hideLabel
          size={size}
          variant="ghost"
          unread={!isEmpty}
        />
      </Menu.Trigger>

      <Portal>
        <Menu.Positioner>
          <Menu.Content w="sm" maxW="[calc(100vw - 2rem)]" userSelect="none">
            <Menu.ItemGroup id="heading">
              <Menu.ItemGroupLabel>
                <WStack alignItems="center" gap="2">
                  <styled.p color="fg.muted" fontSize="sm" minW="0" truncate>
                    {t.nav.notifications} ({unreads})
                  </styled.p>

                  <HStack gap="1" flexShrink="0">
                    {!isEmpty && (
                      <IconButton
                        size="xs"
                        variant="ghost"
                        title={t.notifications.archiveAll}
                        aria-label={t.notifications.archiveAll}
                        onClick={handlers.handleMarkAllAsRead}
                      >
                        <ArchiveIcon />
                      </IconButton>
                    )}
                    <LinkButton
                      href="/notifications"
                      size="xs"
                      variant="outline"
                    >
                      {t.notifications.seeAll}
                    </LinkButton>
                  </HStack>
                </WStack>
              </Menu.ItemGroupLabel>

              <Menu.Separator />

              {isEmpty ? (
                <Center w="full" py="4" color="fg.muted" fontSize="xs">
                  {t.notifications.allCaughtUp}
                </Center>
              ) : (
                notifications.map((notification) => (
                  <Menu.Item
                    key={notification.id}
                    value={notification.id}
                    height="auto"
                    py="2"
                    alignItems="flex-start"
                  >
                    <HStack w="full" minW="0" gap="2" alignItems="flex-start">
                      <Link
                        className={hstack({
                          flex: "1",
                          minW: "0",
                          gap: "2",
                          alignItems: "flex-start",
                        })}
                        href={notification.url}
                        onClick={() =>
                          handlers.handleMarkAs(notification.id, "read")
                        }
                      >
                        <Box flexShrink="0" pt="0.5">
                          <NotificationAvatar notification={notification} />
                        </Box>
                        <LStack gap="0.5" minW="0" flex="1">
                          <HStack gap="2" w="full" minW="0">
                            <styled.span
                              fontWeight="semibold"
                              truncate
                              minW="0"
                            >
                              {notification.source?.handle ??
                                t.notifications.system}
                            </styled.span>
                            <styled.span
                              color="fg.subtle"
                              fontSize="xs"
                              fontWeight="normal"
                              flexShrink="0"
                            >
                              {timestamp(
                                notification.createdAt,
                                false,
                                language,
                              )}
                            </styled.span>
                          </HStack>
                          <styled.span
                            fontWeight="normal"
                            color="fg.muted"
                            whiteSpace="normal"
                            wordBreak="break-word"
                            lineClamp="3"
                          >
                            {notification.description}
                            {notification.item && (
                              <NotificationSubject item={notification.item} />
                            )}
                          </styled.span>
                        </LStack>
                      </Link>

                      <IconButton
                        variant="ghost"
                        size="xs"
                        flexShrink="0"
                        title={t.notifications.markAsRead}
                        aria-label={t.notifications.markAsRead}
                        onClick={() =>
                          handlers.handleMarkAs(notification.id, "read")
                        }
                      >
                        <ArchiveIcon />
                      </IconButton>
                    </HStack>
                  </Menu.Item>
                ))
              )}
            </Menu.ItemGroup>
          </Menu.Content>
        </Menu.Positioner>
      </Portal>
    </Menu.Root>
  );
}

export function NotificationAvatar(props: { notification: NotificationItem }) {
  if (props.notification.source) {
    return <MemberAvatar profile={props.notification.source} size="sm" />;
  }

  return <SettingsIcon />;
}

function NotificationSubject({ item }: { item: DatagraphItem }) {
  const subject = getCommonProperties(item).description;
  if (!subject) return null;

  return (
    <>
      {" "}
      <styled.span color="fg.default">„{subject}“</styled.span>
    </>
  );
}
