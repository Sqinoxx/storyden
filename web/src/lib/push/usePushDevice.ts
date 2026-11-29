"use client";

import { useCallback, useEffect, useState } from "react";

import { useNotificationPushConfigGet } from "@/api/openapi-client/notifications";
import { useSession } from "@/auth";

import {
  PushSupport,
  disablePush,
  enablePush,
  getCurrentSubscription,
  getPermission,
  getPushSupport,
} from "./push";

export function usePushDevice() {
  const session = useSession();
  const config = useNotificationPushConfigGet({
    swr: { enabled: Boolean(session) },
  });

  const [ready, setReady] = useState(false);
  const [support, setSupport] = useState<PushSupport>("unsupported");
  const [permission, setPermission] = useState<
    NotificationPermission | "unsupported"
  >("unsupported");
  const [subscribed, setSubscribed] = useState(false);

  const refresh = useCallback(async () => {
    setSupport(getPushSupport());
    setPermission(getPermission());
    const sub = await getCurrentSubscription().catch(() => null);
    setSubscribed(Boolean(sub));
    setReady(true);
  }, []);

  useEffect(() => {
    void refresh();
  }, [refresh]);

  const accountID = session?.id;

  const enable = useCallback(async () => {
    if (!accountID) return "unsupported" as const;
    try {
      return await enablePush(accountID);
    } finally {
      await refresh();
    }
  }, [accountID, refresh]);

  const disable = useCallback(async () => {
    try {
      await disablePush();
    } finally {
      await refresh();
    }
  }, [refresh]);

  return {
    ready: ready && config.data !== undefined,
    serverEnabled: config.data?.enabled ?? false,
    support,
    permission,
    subscribed,
    enable,
    disable,
    refresh,
  };
}
