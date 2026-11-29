"use client";

import { toast } from "sonner";

import { handle } from "@/api/client";
import {
  notificationPreferencesUpdate,
  useNotificationPreferencesGet,
} from "@/api/openapi-client/notifications";
import { NotificationEvent } from "@/api/openapi-schema";
import { useTranslation } from "@/lib/i18n";
import { usePushDevice } from "@/lib/push/usePushDevice";

export function useNotificationSettings() {
  const t = useTranslation();
  const device = usePushDevice();
  const prefs = useNotificationPreferencesGet();

  async function setPreference(event: NotificationEvent, enabled: boolean) {
    await handle(async () => {
      const updated = await notificationPreferencesUpdate({
        preferences: [{ event, enabled }],
      });
      await prefs.mutate(updated, { revalidate: false });
      toast.success(t.push.saved);
    });
  }

  async function setDevice(enabled: boolean) {
    if (!enabled) {
      await handle(async () => {
        await device.disable();
        toast.success(t.push.disabledToast);
      });
      return;
    }

    await handle(async () => {
      const result = await device.enable();
      if (result === "enabled") {
        toast.success(t.push.enabledToast);
      } else if (result === "denied") {
        toast.info(t.push.blocked);
      } else {
        toast.error(t.push.failed);
      }
    });
  }

  return {
    device,
    preferences: prefs.data,
    error: prefs.error,
    setPreference,
    setDevice,
  };
}
