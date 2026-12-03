"use client";

import { useAdminSettingsGet } from "@/api/openapi-client/admin";
import { ExamProtocolSettingsForm } from "@/components/admin/ExamProtocolSettings/ExamProtocolSettings";
import { UnreadyBanner } from "@/components/site/Unready";
import { parseAdminSettings } from "@/lib/settings/settings";

export function ExamProtocolSettingsScreen() {
  const { error, data } = useAdminSettingsGet();
  if (!data) {
    return <UnreadyBanner error={error} />;
  }

  return <ExamProtocolSettingsForm settings={parseAdminSettings(data)} />;
}
