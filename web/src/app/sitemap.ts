import type { MetadataRoute } from "next";

import { serverEnvironment } from "@/config";

export const dynamic = "force-dynamic";

export default function sitemap(): MetadataRoute.Sitemap {
  const { WEB_ADDRESS } = serverEnvironment();

  return [
    {
      url: new URL("/", WEB_ADDRESS).toString(),
      changeFrequency: "daily",
      priority: 1,
    },
    {
      url: new URL("/impressum", WEB_ADDRESS).toString(),
      changeFrequency: "yearly",
      priority: 0.3,
    },
  ];
}
