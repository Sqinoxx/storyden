import { useSession } from "@/auth";
import { NotificationSettings } from "@/components/settings/NotificationSettings/NotificationSettings";

export function MemberNotificationSettingsScreen() {
  const session = useSession();
  if (!session) {
    return null;
  }

  return <NotificationSettings />;
}
