"use client";

import { AnnouncementSettingsForm } from "@/components/admin/AnnouncementSettings/AnnouncementSettings";
import { UnreadyBanner } from "@/components/site/Unready";
import { useSettings } from "@/lib/settings/settings-client";

export function AnnouncementSettingsScreen() {
  const { ready, error, settings } = useSettings();
  if (!ready) {
    return <UnreadyBanner error={error} />;
  }

  return <AnnouncementSettingsForm settings={settings} />;
}
