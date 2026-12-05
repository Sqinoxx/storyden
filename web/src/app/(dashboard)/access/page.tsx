import { accessPassList } from "@/api/openapi-server/access";
import { getServerSession } from "@/auth/server-session";
import {
  UnauthenticatedBanner,
  UnreadyBanner,
} from "@/components/site/Unready";
import { getSettings } from "@/lib/settings/settings-server";
import { AccessScreen } from "@/screens/access/AccessScreen";

export default async function Page() {
  try {
    const [session, settings] = await Promise.all([
      getServerSession(),
      getSettings(),
    ]);

    if (!session) {
      return <UnauthenticatedBanner initialSettings={settings} />;
    }

    const { data } = await accessPassList({ cache: "no-store" });

    return <AccessScreen initialPasses={data} />;
  } catch (e) {
    return <UnreadyBanner error={e} />;
  }
}
