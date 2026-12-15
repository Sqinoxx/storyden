"use client";

import { useState } from "react";
import { toast } from "sonner";

import { useSession } from "@/auth";
import { PushHint } from "@/components/notifications/PushHelp/PushHint";
import { Button } from "@/components/ui/button";
import { useTranslation } from "@/lib/i18n";
import { enablePush, getPushSupport } from "@/lib/push/push";
import { HStack, VStack, styled } from "@/styled-system/jsx";

import type { PushPromptReason } from "./PushPromptProvider";

type Props = {
  reason: PushPromptReason;
  onDone: () => void;
};

export function PushPromptContent({ reason, onDone }: Props) {
  const t = useTranslation();
  const session = useSession();
  const [busy, setBusy] = useState(false);
  const needsInstall = getPushSupport() === "needs_install";

  async function handleEnable() {
    if (!session) {
      onDone();
      return;
    }
    setBusy(true);
    try {
      const result = await enablePush(session.id);
      if (result === "enabled") {
        toast.success(t.push.enabledToast);
      } else if (result === "denied") {
        toast.info(t.push.blocked);
      } else {
        toast.error(t.push.failed);
      }
    } catch {
      toast.error(t.push.failed);
    } finally {
      setBusy(false);
      onDone();
    }
  }

  return (
    <VStack alignItems="start" gap="4" data-testid="push-prompt">
      <styled.p>{t.push.prompt[reason].body}</styled.p>

      {needsInstall ? (
        <>
          <PushHint>{t.push.installHint}</PushHint>
          <Button w="full" onClick={onDone}>
            {t.push.understood}
          </Button>
        </>
      ) : (
        <>
          <PushHint>{t.push.promptFootnote}</PushHint>
          <HStack w="full">
            <Button flexGrow="1" variant="outline" onClick={onDone}>
              {t.push.later}
            </Button>
            <Button flexGrow="1" loading={busy} onClick={handleEnable}>
              {t.push.enable}
            </Button>
          </HStack>
        </>
      )}
    </VStack>
  );
}
