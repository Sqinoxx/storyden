"use client";

import { useExamSurveyList } from "@/api/openapi-client/exam-protocols";
import { useSession } from "@/auth";
import { DraftIcon } from "@/components/ui/icons/Draft";
import { LinkButtonStyleProps } from "@/components/ui/link-button";
import {
  canManageExamProtocols,
  canSeeExamProtocols,
} from "@/lib/exam-protocol/visibility";
import { useTranslation } from "@/lib/i18n";
import { useSettings } from "@/lib/settings/settings-client";

import { Anchor, AnchorProps } from "./Anchor";

export const ExamProtocolsID = "exam-protocols";
export const ExamProtocolsRoute = "/gedankenprotokolle";

function useExamProtocolsEnabled() {
  const settings = useSettings(undefined, true);
  return settings.ready && settings.settings.exam_protocols_enabled === true;
}

export function useExamProtocolsVisible() {
  const session = useSession();
  const enabled = useExamProtocolsEnabled();
  const canManage = canManageExamProtocols(session);
  const canSee = canSeeExamProtocols(enabled, session);
  const { data } = useExamSurveyList({
    swr: {
      enabled: canSee && !canManage,
      revalidateOnFocus: false,
      shouldRetryOnError: false,
    },
  });
  return canManage || (canSee && (data?.surveys.length ?? 0) > 0);
}

export function ExamProtocolsAnchor(props: AnchorProps & LinkButtonStyleProps) {
  const t = useTranslation();
  const enabled = useExamProtocolsEnabled();
  const label = enabled
    ? t.examProtocols.nav
    : `${t.examProtocols.nav} (${t.marketSettings.betaBadge})`;

  return (
    <Anchor
      id={ExamProtocolsID}
      route={ExamProtocolsRoute}
      label={label}
      icon={<DraftIcon />}
      {...props}
    />
  );
}
