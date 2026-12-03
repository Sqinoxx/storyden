import { notFound } from "next/navigation";
import { PropsWithChildren } from "react";

import { getServerSession } from "@/auth/server-session";
import { canSeeExamProtocols } from "@/lib/exam-protocol/visibility";
import { getSettings } from "@/lib/settings/settings-server";

export default async function Layout({ children }: PropsWithChildren) {
  const [session, settings] = await Promise.all([
    getServerSession(),
    getSettings(),
  ]);

  if (
    session &&
    !canSeeExamProtocols(settings.exam_protocols_enabled, session)
  ) {
    notFound();
  }

  return <>{children}</>;
}
