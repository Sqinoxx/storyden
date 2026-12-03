import { getServerSession } from "@/auth/server-session";
import {
  UnauthenticatedBanner,
  UnreadyBanner,
} from "@/components/site/Unready";
import { getSettings } from "@/lib/settings/settings-server";
import { ExamSurveyIndexScreen } from "@/screens/exam-protocol/ExamSurveyIndexScreen";

export default async function Page() {
  try {
    const [session, settings] = await Promise.all([
      getServerSession(),
      getSettings(),
    ]);

    if (!session) {
      return <UnauthenticatedBanner initialSettings={settings} />;
    }

    return <ExamSurveyIndexScreen />;
  } catch (e) {
    return <UnreadyBanner error={e} />;
  }
}
