import { CheckIcon } from "@/components/ui/icons/Check";
import { WarningIcon } from "@/components/ui/icons/Warning";
import { useTranslation } from "@/lib/i18n";
import { HStack, styled } from "@/styled-system/jsx";

import { SaveState } from "./useProtocolAutosave";

export function SaveIndicator({ state }: { state: SaveState }) {
  const t = useTranslation();
  const e = t.examProtocols;

  if (state === "idle") return null;

  const failed = state === "error" || state === "conflict";
  const label =
    state === "saving"
      ? e.saving
      : state === "dirty"
        ? e.unsaved
        : state === "saved"
          ? e.saved
          : e.saveFailed;

  return (
    <HStack
      gap="1"
      fontSize="xs"
      color={failed ? "fg.error" : "fg.subtle"}
      aria-live="polite"
      data-testid="exam-save-indicator"
      data-state={state}
    >
      {state === "saved" && <CheckIcon w="3" h="3" />}
      {failed && <WarningIcon w="3" h="3" />}
      <styled.span>{label}</styled.span>
    </HStack>
  );
}
