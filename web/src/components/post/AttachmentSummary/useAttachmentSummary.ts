import { useCallback, useState } from "react";

import { handle } from "@/api/client";
import { threadAttachmentSummaryGet } from "@/api/openapi-client/threads";
import { AttachmentSummary } from "@/api/openapi-schema";

export type SummaryState =
  | { kind: "idle" }
  | { kind: "loading" }
  | { kind: "unavailable" }
  | { kind: "pending"; preview: string }
  | { kind: "done"; summary: string }
  | { kind: "failed" };

const tags = /<[^>]*>/g;

export function plainText(html: string) {
  return html
    .replace(/<\/li>/g, "\n")
    .replace(tags, "")
    .replace(/\n{2,}/g, "\n");
}

export function useAttachmentSummary(slug: string, assetID: string) {
  const [state, setState] = useState<SummaryState>({ kind: "idle" });

  const open = useCallback(async () => {
    setState({ kind: "loading" });
    await handle(
      async () => {
        const res: AttachmentSummary = await threadAttachmentSummaryGet(
          slug,
          assetID,
        );
        switch (res.status) {
          case "ready":
            setState({ kind: "done", summary: res.summary ?? "" });
            return;
          case "unavailable":
            setState({ kind: "unavailable" });
            return;
          default:
            setState({ kind: "pending", preview: res.preview });
        }
      },
      {
        errorToast: false,
        onError: async () => setState({ kind: "failed" }),
      },
    );
  }, [slug, assetID]);

  const close = useCallback(() => setState({ kind: "idle" }), []);

  return { state, open, close };
}
