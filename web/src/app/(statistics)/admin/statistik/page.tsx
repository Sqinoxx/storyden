import type { Metadata } from "next";

import { Permission } from "@/api/openapi-schema";
import { getServerSession } from "@/auth/server-session";
import { UnreadyBanner } from "@/components/site/Unready";
import { StatisticsCenterScreen } from "@/screens/admin/StatisticsCenter/StatisticsCenterScreen";
import { hasPermission } from "@/utils/permissions";

export const metadata: Metadata = { title: "Statistik" };

export default async function Page() {
  try {
    const session = await getServerSession();
    if (!session || !hasPermission(session, Permission.VIEW_STATISTICS)) {
      return (
        <UnreadyBanner error="Du darfst die Statistik nicht ansehen. Frag jemanden aus dem Team nach der Berechtigung." />
      );
    }

    return <StatisticsCenterScreen />;
  } catch (error) {
    return <UnreadyBanner error={error} />;
  }
}
