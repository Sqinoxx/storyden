import { getServerSession } from "@/auth/server-session";
import {
  UnauthenticatedBanner,
  UnreadyBanner,
} from "@/components/site/Unready";
import { getSettings } from "@/lib/settings/settings-server";
import { ExamProtocolEditorScreen } from "@/screens/exam-protocol/ExamProtocolEditorScreen";

type Props = {
  params: Promise<{ id: string; subject: string }>;
};

export default async function Page(props: Props) {
  const { id, subject } = await props.params;

  try {
    const [session, settings] = await Promise.all([
      getServerSession(),
      getSettings(),
    ]);

    if (!session) {
      return <UnauthenticatedBanner initialSettings={settings} />;
    }

    return <ExamProtocolEditorScreen surveyID={id} subjectID={subject} />;
  } catch (e) {
    return <UnreadyBanner error={e} />;
  }
}
