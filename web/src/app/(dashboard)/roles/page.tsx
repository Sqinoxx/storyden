import { roleList } from "@/api/openapi-server/roles";
import { getServerSession } from "@/auth/server-session";
import {
  UnauthenticatedBanner,
  UnreadyBanner,
} from "@/components/site/Unready";
import { getSettings } from "@/lib/settings/settings-server";
import { RoleScreen } from "@/screens/role/RoleScreen";

export default async function Page() {
  try {
    const [session, settings] = await Promise.all([
      getServerSession(),
      getSettings(),
    ]);

    if (!session) {
      return <UnauthenticatedBanner initialSettings={settings} />;
    }

    const { data } = await roleList();

    return <RoleScreen session={session} initialRoles={data} />;
  } catch (e) {
    return <UnreadyBanner error={e} />;
  }
}
