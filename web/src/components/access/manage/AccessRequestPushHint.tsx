"use client";

import { useState } from "react";
import { toast } from "sonner";

import { handle } from "@/api/client";
import {
  notificationPreferencesUpdate,
  useNotificationPreferencesGet,
} from "@/api/openapi-client/notifications";
import { NotificationEvent } from "@/api/openapi-schema";
import { PushHint } from "@/components/notifications/PushHelp/PushHint";
import { Button } from "@/components/ui/button";
import { NotificationIcon } from "@/components/ui/icons/Notification";
import { useTranslation } from "@/lib/i18n";
import { usePushDevice } from "@/lib/push/usePushDevice";
import { CardBox, HStack, LStack, styled } from "@/styled-system/jsx";

export function AccessRequestPushHint() {
  const t = useTranslation();
  const device = usePushDevice();
  const prefs = useNotificationPreferencesGet();
  const [busy, setBusy] = useState(false);

  const requested = prefs.data?.groups
    .flatMap((g) => g.preferences)
    .find((p) => p.event === NotificationEvent.access_requested);

  if (!requested || requested.enabled) return null;
  if (!device.ready || !device.serverEnabled) return null;
  if (device.support === "unsupported") return null;

  async function handleEnable() {
    setBusy(true);
    await handle(
      async () => {
        if (!device.subscribed) {
          const result = await device.enable();
          if (result !== "enabled") {
            toast.info(result === "denied" ? t.push.blocked : t.push.failed);
            return;
          }
        }

        const updated = await notificationPreferencesUpdate({
          preferences: [
            { event: NotificationEvent.access_requested, enabled: true },
          ],
        });
        await prefs.mutate(updated, { revalidate: false });
        toast.success(t.push.managerHint.enabled);
      },
      { cleanup: async () => setBusy(false) },
    );
  }

  return (
    <CardBox w="full" data-testid="access-request-push-hint">
      <LStack gap="3">
        <HStack gap="2">
          <NotificationIcon w="4" h="4" color="fg.muted" flexShrink="0" />
          <styled.p fontWeight="semibold">{t.push.managerHint.title}</styled.p>
        </HStack>
        <PushHint
          blocked={device.permission === "denied"}
          tone={
            device.permission === "denied" || device.support === "needs_install"
              ? "warning"
              : undefined
          }
        >
          {device.support === "needs_install"
            ? t.push.installHint
            : device.permission === "denied"
              ? t.push.blocked
              : t.push.managerHint.body}
        </PushHint>
        {device.support === "supported" && device.permission !== "denied" && (
          <Button
            size="sm"
            w={{ base: "full", sm: "auto" }}
            loading={busy}
            onClick={handleEnable}
          >
            {t.push.managerHint.action}
          </Button>
        )}
      </LStack>
    </CardBox>
  );
}
