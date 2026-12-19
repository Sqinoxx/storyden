"use client";

import { Portal } from "@ark-ui/react";
import { ReactNode, forwardRef, useState } from "react";

import { usePresenceMemberList } from "@/api/openapi-client/misc";
import { Permission, ProfileReference } from "@/api/openapi-schema";
import { useSession } from "@/auth";
import { MemberBadge } from "@/components/member/MemberBadge/MemberBadge";
import * as Popover from "@/components/ui/popover";
import * as Tooltip from "@/components/ui/tooltip";
import { useTranslation } from "@/lib/i18n";
import { usePresence } from "@/lib/presence/usePresence";
import { HStack, VStack, styled } from "@/styled-system/jsx";
import { hasPermission } from "@/utils/permissions";

import styles from "./PresenceIndicator.module.css";

function usePresenceLabels() {
  const t = useTranslation();
  const presence = usePresence();

  if (!presence) {
    return undefined;
  }

  const { online, inCategory, category } = presence;
  const showCategory = category !== undefined && inCategory !== undefined;

  const onlineLabel = t.presence.online.replace("{count}", String(online));
  const inCategoryLabel =
    showCategory && inCategory > 0
      ? t.presence.inCategory.replace("{count}", String(inCategory))
      : undefined;
  const description = [
    (online === 1
      ? t.presence.onlineDescriptionOne
      : t.presence.onlineDescription
    ).replace("{count}", String(online)),
    showCategory &&
      (inCategory > 0
        ? (inCategory === 1
            ? t.presence.inCategoryDescriptionOne
            : t.presence.inCategoryDescription
          )
            .replace("{count}", String(inCategory))
            .replace("{name}", category.name)
        : t.presence.inCategoryAlone.replace("{name}", category.name)),
  ]
    .filter(Boolean)
    .join(" ");

  return { onlineLabel, inCategoryLabel, description };
}

type PillProps = {
  onlineLabel: string;
  inCategoryLabel: string | undefined;
  description: string;
  interactive?: boolean;
};

const PresencePill = forwardRef<HTMLDivElement, PillProps>(
  function PresencePill(
    { onlineLabel, inCategoryLabel, description, interactive, ...rest },
    ref,
  ) {
    return (
      <HStack
        ref={ref}
        data-testid="presence-indicator"
        aria-label={description}
        gap="1.5"
        px="2.5"
        h="7"
        borderRadius="full"
        borderWidth="thin"
        borderColor="border.subtle"
        bg="bg.subtle/60"
        color="fg.muted"
        fontSize="xs"
        fontWeight="medium"
        fontVariantNumeric="tabular-nums"
        whiteSpace="nowrap"
        cursor={interactive ? "pointer" : "default"}
        userSelect="none"
        transition="colors"
        _hover={{ color: "fg.default", borderColor: "border.default" }}
        {...rest}
      >
        <span className={styles["dot"]} />
        <styled.span flexShrink="0">{onlineLabel}</styled.span>
        {inCategoryLabel && (
          <>
            <styled.span
              h="3"
              flexShrink="0"
              borderLeftWidth="thin"
              borderColor="border.default"
            />
            <styled.span
              minW="0"
              overflow="hidden"
              textOverflow="ellipsis"
              color="fg.default"
              data-testid="presence-in-category"
            >
              {inCategoryLabel}
            </styled.span>
          </>
        )}
      </HStack>
    );
  },
);

export function PresenceIndicator() {
  const session = useSession();
  const labels = usePresenceLabels();
  if (!labels) {
    return null;
  }

  if (hasPermission(session, Permission.ADMINISTRATOR)) {
    return <AdminPresenceIndicator {...labels} />;
  }

  return (
    <Tooltip.Root openDelay={300} positioning={{ placement: "bottom" }}>
      <Tooltip.Trigger asChild>
        <PresencePill {...labels} />
      </Tooltip.Trigger>
      <Portal>
        <Tooltip.Positioner>
          <Tooltip.Content p="2" borderRadius="lg" maxW="xs" fontSize="xs">
            {labels.description}
          </Tooltip.Content>
          <Tooltip.Arrow>
            <Tooltip.ArrowTip />
          </Tooltip.Arrow>
        </Tooltip.Positioner>
      </Portal>
    </Tooltip.Root>
  );
}

const MEMBER_LIST_INTERVAL = 20_000;

function AdminPresenceIndicator(labels: Omit<PillProps, "interactive">) {
  return (
    <AdminPresencePopover description={labels.description} placement="bottom">
      <PresencePill {...labels} interactive />
    </AdminPresencePopover>
  );
}

function AdminPresencePopover({
  description,
  placement,
  children,
}: {
  description: string;
  placement: "top" | "bottom";
  children: ReactNode;
}) {
  const t = useTranslation();
  const [open, setOpen] = useState(false);
  const { data, error } = usePresenceMemberList({
    swr: {
      enabled: open,
      refreshInterval: MEMBER_LIST_INTERVAL,
      keepPreviousData: true,
    },
  });

  return (
    <Popover.Root
      open={open}
      onOpenChange={({ open }) => setOpen(open)}
      positioning={{ placement }}
      lazyMount
      unmountOnExit
    >
      <Popover.Trigger asChild>{children}</Popover.Trigger>
      <Portal>
        <Popover.Positioner>
          <Popover.Content
            data-testid="presence-member-list"
            p="3"
            w="xs"
            maxW="xs"
            display="flex"
            flexDirection="column"
            gap="2"
          >
            <Popover.Arrow>
              <Popover.ArrowTip />
            </Popover.Arrow>
            <VStack alignItems="start" gap="0.5">
              <Popover.Title fontSize="sm" fontWeight="semibold">
                {t.presence.whoIsOnline}
              </Popover.Title>
              <Popover.Description fontSize="xs" color="fg.muted">
                {description}
              </Popover.Description>
            </VStack>
            <PresenceMemberList
              members={data?.members}
              error={error !== undefined}
            />
          </Popover.Content>
        </Popover.Positioner>
      </Portal>
    </Popover.Root>
  );
}

function PresenceMemberList({
  members,
  error,
}: {
  members: ProfileReference[] | undefined;
  error: boolean;
}) {
  const t = useTranslation();

  if (!members) {
    return (
      <styled.p fontSize="xs" color="fg.muted">
        {error ? t.presence.whoIsOnlineError : t.presence.whoIsOnlineLoading}
      </styled.p>
    );
  }

  if (members.length === 0) {
    return (
      <styled.p fontSize="xs" color="fg.muted">
        {t.presence.whoIsOnlineEmpty}
      </styled.p>
    );
  }

  return (
    <styled.ul
      display="flex"
      flexDirection="column"
      gap="1"
      maxH="72"
      overflowY="auto"
      listStyle="none"
    >
      {members.map((member) => (
        <styled.li key={member.id} data-testid="presence-member" minW="0">
          <MemberBadge
            profile={member}
            size="sm"
            name="full-horizontal"
            as="link"
          />
        </styled.li>
      ))}
    </styled.ul>
  );
}

export function PresenceFooter() {
  const session = useSession();
  const labels = usePresenceLabels();
  if (!labels) {
    return null;
  }

  if (hasPermission(session, Permission.ADMINISTRATOR)) {
    return (
      <AdminPresencePopover description={labels.description} placement="top">
        <PresenceFooterContent {...labels} interactive />
      </AdminPresencePopover>
    );
  }

  return <PresenceFooterContent {...labels} />;
}

const PresenceFooterContent = forwardRef<HTMLDivElement, PillProps>(
  function PresenceFooterContent(
    { onlineLabel, inCategoryLabel, description, interactive, ...rest },
    ref,
  ) {
    return (
      <HStack
        ref={ref}
        data-testid="presence-indicator"
        aria-label={description}
        w="full"
        justify="center"
        gap="1.5"
        pt="1.5"
        borderTopWidth="thin"
        borderColor="border.muted"
        color="fg.muted"
        fontSize="xs"
        fontVariantNumeric="tabular-nums"
        whiteSpace="nowrap"
        userSelect="none"
        cursor={interactive ? "pointer" : "default"}
        {...rest}
      >
        <span className={styles["dot"]} />
        <span>{onlineLabel}</span>
        {inCategoryLabel && (
          <>
            <span>·</span>
            <styled.span color="fg.default" data-testid="presence-in-category">
              {inCategoryLabel}
            </styled.span>
          </>
        )}
      </HStack>
    );
  },
);
