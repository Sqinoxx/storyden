import { zodResolver } from "@hookform/resolvers/zod";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { z } from "zod";

import { handle } from "@/api/client";
import { useTranslation } from "@/lib/i18n";
import { useSettingsMutation } from "@/lib/settings/mutation";
import { MotdAlertTypeSchema, Settings } from "@/lib/settings/settings";

export type Props = {
  settings: Settings;
};

export const FormSchema = z
  .object({
    motdContent: z.string().optional(),
    motdStartAt: z.string().optional(),
    motdEndAt: z.string().optional(),
    motdType: MotdAlertTypeSchema.optional(),
  })
  .refine(
    (data) => {
      if (!data.motdStartAt || !data.motdEndAt) {
        return true;
      }

      const start = new Date(data.motdStartAt).getTime();
      const end = new Date(data.motdEndAt).getTime();
      if (Number.isNaN(start) || Number.isNaN(end)) {
        return true;
      }

      return start <= end;
    },
    {
      message: "MOTD end date must be after start date.",
      path: ["motdEndAt"],
    },
  );
export type Form = z.infer<typeof FormSchema>;

export function useAnnouncementSettings({ settings }: Props) {
  const t = useTranslation();
  const { revalidate, updateSettings } = useSettingsMutation();
  const [motdContentInitialValue, setMotdContentInitialValue] = useState<
    string | undefined
  >(settings.motd?.content);
  const [motdContentResetKey, setMotdContentResetKey] = useState<string>();
  const form = useForm<Form>({
    mode: "onTouched",
    resolver: zodResolver(FormSchema),
    defaultValues: {
      motdContent: settings.motd?.content,
      motdStartAt: settings.motd?.start_at,
      motdEndAt: settings.motd?.end_at,
      motdType: settings.motd?.metadata?.type,
    },
  });

  const onSubmit = form.handleSubmit(async (data) => {
    await handle(
      async () => {
        const motdType = data.motdType;
        const hasMotd =
          Boolean(data.motdContent?.trim()) ||
          Boolean(data.motdStartAt) ||
          Boolean(data.motdEndAt) ||
          Boolean(motdType);

        await updateSettings({
          motd: hasMotd
            ? {
                content: data.motdContent,
                start_at: toISODateTime(data.motdStartAt),
                end_at: toISODateTime(data.motdEndAt),
                metadata: motdType ? { type: motdType } : undefined,
              }
            : {},
        });
      },
      {
        promiseToast: {
          loading: t.roles.saving,
          success: t.roles.saved,
        },
        cleanup: async () => {
          await revalidate();
        },
      },
    );
  });

  const onClearMotdDates = () => {
    form.setValue("motdStartAt", "", {
      shouldDirty: true,
      shouldValidate: true,
    });
    form.setValue("motdEndAt", "", {
      shouldDirty: true,
      shouldValidate: true,
    });
  };

  const onClearMotd = () => {
    form.setValue("motdContent", undefined, {
      shouldDirty: true,
      shouldValidate: true,
    });
    onClearMotdDates();
    form.setValue("motdType", undefined, {
      shouldDirty: true,
      shouldValidate: true,
    });

    setMotdContentInitialValue(undefined);
    setMotdContentResetKey(String(Date.now()));
  };

  return {
    control: form.control,
    formState: form.formState,
    onSubmit,
    onClearMotdDates,
    onClearMotd,
    motdContentInitialValue,
    motdContentResetKey,
  };
}

function toISODateTime(value?: string): string | undefined {
  if (!value) return undefined;

  const parsed = new Date(value);
  if (Number.isNaN(parsed.getTime())) return undefined;

  return parsed.toISOString();
}
