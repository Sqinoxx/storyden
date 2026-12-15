import type { Metadata } from "next";

import { getSettings } from "@/lib/settings/settings-server";
import { ImpressumPageScreen } from "@/screens/impressum/ImpressumPageScreen";

export async function generateMetadata(): Promise<Metadata> {
  const settings = await getSettings();

  return {
    title: `Impressum | ${settings.title}`,
    description: "Impressum und Anbieterkennzeichnung nach § 5 DDG",
    alternates: { canonical: "/impressum" },
  };
}

export default function Page() {
  return <ImpressumPageScreen />;
}
