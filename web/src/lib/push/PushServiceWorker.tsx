"use client";

import { useEffect } from "react";

import { useSession } from "@/auth";

import { getPushSupport, registerServiceWorker, resyncPush } from "./push";

export function PushServiceWorker() {
  const session = useSession();
  const accountID = session?.id;

  useEffect(() => {
    registerServiceWorker()
      .then(() =>
        accountID && getPushSupport() === "supported"
          ? resyncPush(accountID)
          : undefined,
      )
      .catch(() => undefined);
  }, [accountID]);

  return null;
}
