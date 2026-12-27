import { Arguments, useSWRConfig } from "swr";

import { handle } from "@/api/client";
import {
  getThreadGetKey,
  getThreadListKey,
  threadUpdate,
} from "@/api/openapi-client/threads";
import { Identifier, ThreadReference } from "@/api/openapi-schema";
import { useTranslation } from "@/lib/i18n";

export function useMoveThread(thread: ThreadReference) {
  const t = useTranslation();
  const { mutate } = useSWRConfig();

  const [threadListPath] = getThreadListKey();
  const [threadPath] = getThreadGetKey(thread.slug);

  function isAffectedKey(key: Arguments) {
    return (
      Array.isArray(key) && (key[0] === threadListPath || key[0] === threadPath)
    );
  }

  return async function moveThread(categoryID: Identifier) {
    await handle(
      async () => {
        await threadUpdate(thread.slug, { category: categoryID });
      },
      {
        promiseToast: {
          loading: t.toasts.movingThread,
          success: t.toasts.moved,
        },
        async cleanup() {
          await mutate(isAffectedKey);
        },
      },
    );
  };
}
