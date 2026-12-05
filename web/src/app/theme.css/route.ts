import { NextResponse } from "next/server";

import { getSettings } from "@/lib/settings/settings-server";
import { buildThemeCSS } from "@/lib/settings/theme-css";

export async function GET() {
  const settings = await getSettings();

  return new NextResponse(buildThemeCSS(settings.accent_colour), {
    headers: {
      "Content-Type": "text/css",
      "Cache-Control": "public, max-age=60, stale-while-revalidate=600",
    },
  });
}
