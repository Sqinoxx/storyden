import { useRouter } from "next/navigation";
import { toast } from "sonner";
import { useSWRConfig } from "swr";

import { handle } from "@/api/client";
import { trashRestore } from "@/api/openapi-client/trash";
import { Identifier } from "@/api/openapi-schema";
import { useTranslation } from "@/lib/i18n";

import { trashItemURL } from "./trash";

const UNDO_DURATION_MS = 10_000;

export function useTrashRestore() {
  const t = useTranslation();
  const router = useRouter();
  const { mutate } = useSWRConfig();

  async function restore(id: Identifier) {
    await handle(async () => {
      const item = await trashRestore(id);

      toast.success(t.trash.restored, {
        action: {
          label: t.trash.view,
          onClick: () => router.push(trashItemURL(item)),
        },
      });

      await mutate(() => true);
    });
  }

  function offerUndo(id: Identifier, message: string) {
    toast.success(message, {
      duration: UNDO_DURATION_MS,
      action: { label: t.common.undo, onClick: () => void restore(id) },
    });
  }

  return { restore, offerUndo };
}
