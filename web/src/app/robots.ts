import type { MetadataRoute } from "next";

import { serverEnvironment } from "@/config";

export const dynamic = "force-dynamic";

export default function robots(): MetadataRoute.Robots {
  const { WEB_ADDRESS } = serverEnvironment();

  return {
    rules: {
      userAgent: "*",
      allow: "/",
      disallow: [
        "/admin",
        "/settings",
        "/drafts",
        "/trash",
        "/notifications",
        "/queue",
        "/reports",
        "/roles",
        "/robots/",
        "/new",
        "/search",
        "/login",
        "/logout",
        "/register",
        "/password-reset",
        "/oauth",
        "/auth",
        "/invitation",
        "/xdev",
        "/client-ip-test",
        "/api/",
      ],
    },
    sitemap: new URL("/sitemap.xml", WEB_ADDRESS).toString(),
  };
}
