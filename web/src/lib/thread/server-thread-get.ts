import { cache } from "react";
import "server-only";

import { threadGet } from "@/api/openapi-server/threads";

export const threadGetCached = cache(
  async (slug: string, page?: string, sort?: "asc" | "desc") => {
    return await threadGet(slug, { page, sort });
  },
);
