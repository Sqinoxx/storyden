"use client";

import {
  PropsWithChildren,
  createContext,
  useCallback,
  useContext,
  useMemo,
  useState,
} from "react";

import { notificationPushConfigGet } from "@/api/openapi-client/notifications";
import { useSession } from "@/auth";
import { ModalDrawer } from "@/components/site/Modaldrawer/Modaldrawer";
import { useTranslation } from "@/lib/i18n";
import {
  getCurrentSubscription,
  getPermission,
  getPushSupport,
} from "@/lib/push/push";

import { PushPromptContent } from "./PushPromptContent";

export type PushPromptReason =
  | "listing_create"
  | "listing_offer"
  | "access_request";

type PushPromptContextValue = {
  offer: (reason: PushPromptReason) => void;
};

const PushPromptContext = createContext<PushPromptContextValue>({
  offer: () => {},
});

const storageKey = (reason: PushPromptReason) =>
  `storyden:push-prompt:${reason}`;

function hasSeen(reason: PushPromptReason) {
  try {
    return window.localStorage.getItem(storageKey(reason)) !== null;
  } catch {
    return false;
  }
}

function markSeen(reason: PushPromptReason) {
  try {
    window.localStorage.setItem(storageKey(reason), new Date().toISOString());
  } catch {
    // storage unavailable, the prompt may show again next time
  }
}

async function shouldOffer(reason: PushPromptReason) {
  if (hasSeen(reason)) return false;

  const support = getPushSupport();
  if (support === "unsupported") return false;

  if (support === "supported") {
    if (getPermission() === "denied") return false;
    const sub = await getCurrentSubscription().catch(() => null);
    if (sub) return false;
  }

  try {
    const config = await notificationPushConfigGet();
    return config.enabled;
  } catch {
    return false;
  }
}

export function PushPromptProvider({ children }: PropsWithChildren) {
  const t = useTranslation();
  const session = useSession();
  const [reason, setReason] = useState<PushPromptReason | null>(null);
  const loggedIn = Boolean(session);

  const offer = useCallback(
    (next: PushPromptReason) => {
      if (!loggedIn) return;
      void shouldOffer(next).then((ok) => {
        if (!ok) return;
        markSeen(next);
        setReason(next);
      });
    },
    [loggedIn],
  );

  const value = useMemo(() => ({ offer }), [offer]);
  const close = () => setReason(null);

  return (
    <PushPromptContext.Provider value={value}>
      {children}
      <ModalDrawer
        isOpen={reason !== null}
        onClose={close}
        title={reason ? t.push.prompt[reason].title : undefined}
      >
        {reason && <PushPromptContent reason={reason} onDone={close} />}
      </ModalDrawer>
    </PushPromptContext.Provider>
  );
}

export function usePushPrompt() {
  return useContext(PushPromptContext);
}
