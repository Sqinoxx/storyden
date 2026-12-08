import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";

import { threadGet } from "@/api/openapi-client/threads";
import { Thread, Visibility } from "@/api/openapi-schema";

import { handle } from "@/api/client";

export type Props = { editing?: string };

export function useComposeScreen({ editing }: Props) {
  const router = useRouter();
  const [redirecting, setRedirecting] = useState(false);
  const [loadingDraft, setLoadingDraft] = useState(editing !== undefined);
  const [draft, setDraft] = useState<Thread | undefined>(undefined);

  useEffect(() => {
    if (editing === undefined) {
      setDraft(undefined);
      setLoadingDraft(false);
      return;
    }

    setLoadingDraft(true);
    handle(
      async () => {
        const thread = await threadGet(editing);
        if (thread.visibility === Visibility.review) {
          setRedirecting(true);
          router.replace(`/t/${thread.slug}`);
          return;
        }
        setDraft(thread);
      },
      {
        cleanup: async () => setLoadingDraft(false),
      },
    );
  }, [editing, router]);

  return {
    loadingDraft: loadingDraft || redirecting,
    draft,
  };
}
