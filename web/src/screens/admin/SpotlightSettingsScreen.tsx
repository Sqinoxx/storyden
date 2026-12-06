"use client";

import { useAdminSettingsGet } from "@/api/openapi-client/admin";
import { SpotlightSettingsForm } from "@/components/admin/SpotlightSettings/SpotlightSettings";
import { UnreadyBanner } from "@/components/site/Unready";
import { parseAdminSettings } from "@/lib/settings/settings";

export function SpotlightSettingsScreen() {
  const { error, data } = useAdminSettingsGet();
  if (!data) {
    return <UnreadyBanner error={error} />;
  }

  return <SpotlightSettingsForm settings={parseAdminSettings(data)} />;
}
