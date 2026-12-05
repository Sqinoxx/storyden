import { getServerSession } from "@/auth/server-session";
import { UnreadyBanner } from "@/components/site/Unready";
import { AdminScreen } from "@/screens/admin/AdminScreen";
import { canAccessAdminArea } from "@/utils/permissions";

export default async function Page() {
  try {
    const session = await getServerSession();
    if (!session || !canAccessAdminArea(session)) {
      return (
        <UnreadyBanner error="Not authorised to view the system configuration page." />
      );
    }

    return <AdminScreen />;
  } catch (error) {
    return <UnreadyBanner error={error} />;
  }
}
