"use client";

import { NotificationPreferenceGroup } from "@/api/openapi-schema";
import {
  PushHint,
  PushStatus,
  PushStatusTone,
} from "@/components/notifications/PushHelp/PushHint";
import { Unready } from "@/components/site/Unready";
import { Heading } from "@/components/ui/heading";
import { ChevronRightIcon } from "@/components/ui/icons/Chevron";
import { Switch } from "@/components/ui/switch";
import { useTranslation } from "@/lib/i18n";
import { CardBox, HStack, LStack, WStack, styled } from "@/styled-system/jsx";
import { lstack } from "@/styled-system/patterns";

import { useNotificationSettings } from "./useNotificationSettings";

export function NotificationSettings() {
  const t = useTranslation();
  const { device, preferences, error, setPreference, setDevice } =
    useNotificationSettings();

  if (!preferences) return <Unready error={error} />;

  const deviceStatus = () => {
    if (!device.ready) return null;
    if (!device.serverEnabled) return t.push.serverDisabled;
    if (device.support === "needs_install") return t.push.installHint;
    if (device.support === "unsupported") return t.push.unsupported;
    if (device.permission === "denied") return t.push.blocked;
    return device.subscribed ? t.push.deviceOn : t.push.deviceOff;
  };

  const statusTone = (): PushStatusTone => {
    if (device.subscribed) return "on";
    if (device.permission === "denied" || device.support === "needs_install")
      return "warning";
    return "off";
  };

  const canToggleDevice =
    device.ready &&
    device.serverEnabled &&
    device.support === "supported" &&
    device.permission !== "denied";

  return (
    <LStack gap="4">
      <CardBox className={lstack()} gap="4">
        <LStack>
          <Heading size="md">{t.push.settingsTitle}</Heading>
          <styled.p color="fg.muted">{t.push.settingsDescription}</styled.p>
        </LStack>

        <Switch
          data-testid="push-device-switch"
          checked={device.subscribed}
          disabled={!canToggleDevice}
          onCheckedChange={({ checked }) => setDevice(checked)}
        >
          {t.push.deviceLabel}
        </Switch>

        {device.ready &&
        device.serverEnabled &&
        device.support !== "unsupported" &&
        !device.subscribed ? (
          <PushHint
            blocked={device.permission === "denied"}
            tone={statusTone()}
          >
            <span data-testid="push-device-hint">{deviceStatus()}</span>
          </PushHint>
        ) : (
          <PushStatus tone={device.ready ? statusTone() : undefined}>
            {deviceStatus()}
          </PushStatus>
        )}
      </CardBox>

      <CardBox className={lstack()} gap="4">
        <LStack>
          <Heading size="md">{t.push.preferencesTitle}</Heading>
          <styled.p color="fg.muted">{t.push.preferencesHint}</styled.p>
        </LStack>

        <LStack gap="2" data-testid="push-preference-groups">
          {preferences.groups.map((group) => (
            <PreferenceGroup
              key={group.id}
              group={group}
              onChange={setPreference}
            />
          ))}
        </LStack>
      </CardBox>
    </LStack>
  );
}

type GroupProps = {
  group: NotificationPreferenceGroup;
  onChange: (
    event: NotificationPreferenceGroup["preferences"][number]["event"],
    enabled: boolean,
  ) => void;
};

function PreferenceGroup({ group, onChange }: GroupProps) {
  const t = useTranslation();
  const enabled = group.preferences.filter((p) => p.enabled).length;

  return (
    <styled.details
      w="full"
      borderWidth="thin"
      borderStyle="solid"
      borderColor="border.subtle"
      borderRadius="l2"
      css={{ "&[open] [data-chevron]": { transform: "rotate(90deg)" } }}
      data-testid={`push-group-${group.id}`}
    >
      <styled.summary
        cursor="pointer"
        px="3"
        py="2"
        listStyle="none"
        _hover={{ bg: "bg.subtle" }}
        css={{ "&::-webkit-details-marker": { display: "none" } }}
      >
        <WStack>
          <HStack gap="2">
            <ChevronRightIcon
              data-chevron
              w="4"
              h="4"
              color="fg.muted"
              flexShrink="0"
              transition="transform"
              transitionDuration="normal"
            />
            <styled.span fontWeight="medium">
              {t.push.groups[group.id]}
            </styled.span>
          </HStack>
          <styled.span color="fg.muted" fontSize="sm">
            {enabled}/{group.preferences.length}
          </styled.span>
        </WStack>
      </styled.summary>

      <LStack gap="3" px="3" pb="3" pt="1">
        {group.preferences.map((pref) => (
          <HStack key={pref.event} w="full" justify="space-between" gap="3">
            <Switch
              size="sm"
              data-testid={`push-pref-${pref.event}`}
              checked={pref.enabled}
              disabled={pref.locked}
              onCheckedChange={({ checked }) => onChange(pref.event, checked)}
            >
              {t.push.events[pref.event]}
            </Switch>
            {pref.locked && (
              <styled.span color="fg.muted" fontSize="xs">
                {t.push.locked}
              </styled.span>
            )}
          </HStack>
        ))}
      </LStack>
    </styled.details>
  );
}
