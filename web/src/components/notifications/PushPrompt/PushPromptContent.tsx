"use client";

import { useState } from "react";
import { toast } from "sonner";

import { useSession } from "@/auth";
import { PushHint } from "@/components/notifications/PushHelp/PushHint";
import { Button } from "@/components/ui/button";
import { useTranslation } from "@/lib/i18n";
import { enablePush, getPushSupport } from "@/lib/push/push";
import { useSettings } from "@/lib/settings/settings-client";
import { HStack, LStack, VStack, WStack, styled } from "@/styled-system/jsx";
import { getIconURL } from "@/utils/icon";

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
      <NotificationPreview reason={reason} />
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

function NotificationPreview({ reason }: { reason: PushPromptReason }) {
  const t = useTranslation();
  const settings = useSettings();
  const preview = t.push.prompt[reason].preview;
  const siteTitle = settings.ready ? settings.settings.title : "";

  return (
    <HStack
      aria-hidden
      data-testid="push-preview"
      w="full"
      gap="3"
      p="3"
      alignItems="start"
      borderRadius="l3"
      bg="bg.subtle"
      borderWidth="thin"
      borderColor="border.subtle"
      boxShadow="md"
      animation="push-preview-in"
      _motionReduce={{ animationName: "[none]" }}
    >
      <styled.img
        src={getIconURL("512x512")}
        alt=""
        w="10"
        h="10"
        flexShrink="0"
        borderRadius="l2"
        objectFit="cover"
      />
      <LStack gap="0.5" minW="0" flex="1">
        <WStack gap="2" w="full">
          <styled.span fontSize="xs" color="fg.muted" truncate>
            {siteTitle}
          </styled.span>
          <styled.span fontSize="xs" color="fg.subtle" flexShrink="0">
            {t.push.previewTime}
          </styled.span>
        </WStack>
        <styled.span fontSize="sm" fontWeight="semibold" lineHeight="tight">
          {preview.title}
        </styled.span>
        <styled.span fontSize="sm" color="fg.muted" lineHeight="normal">
          {preview.body}
        </styled.span>
      </LStack>
    </HStack>
  );
}
