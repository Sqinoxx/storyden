import { zodResolver } from "@hookform/resolvers/zod";
import { useForm } from "react-hook-form";
import { z } from "zod";

import { handle } from "@/api/client";
import { moderationActionCreate } from "@/api/openapi-client/admin";
import { ModerationActionPurgeAccountContentType } from "@/api/openapi-schema";
import { useTranslation } from "@/lib/i18n";

export type Props = {
  accountId: string;
  handle: string;
  onSave?: () => void;
};

const schema = z.object({
  contentTypes: z
    .array(z.nativeEnum(ModerationActionPurgeAccountContentType))
    .min(1, "Select at least one content type to purge"),
});

type FormValues = z.infer<typeof schema>;

export function useAccountPurgeScreen({ accountId, onSave }: Props) {
  const t = useTranslation();
  const form = useForm<FormValues>({
    mode: "onTouched",
    resolver: zodResolver(schema),
    defaultValues: {
      contentTypes: [],
    },
  });

  async function handlePurge(data: FormValues) {
    await handle(
      async () => {
        await moderationActionCreate({
          action: "purge_account",
          account_id: accountId,
          include: data.contentTypes,
        });

        onSave?.();
      },
      {
        promiseToast: {
          loading: t.moderation.purging,
          success: t.moderation.purged,
        },
      },
    );
  }

  return {
    form,
    handlers: {
      handlePurge: form.handleSubmit(handlePurge),
    },
  };
}
