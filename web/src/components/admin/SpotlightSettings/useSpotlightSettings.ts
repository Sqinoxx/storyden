import { zodResolver } from "@hookform/resolvers/zod";
import { useForm } from "react-hook-form";
import { z } from "zod";

import { handle } from "@/api/client";
import { useTranslation } from "@/lib/i18n";
import { useSettingsMutation } from "@/lib/settings/mutation";
import { AdminSettings } from "@/lib/settings/settings";
import {
  SpotlightConfigSchema,
  SpotlightTargets,
  spotlightConfig,
} from "@/lib/settings/spotlights";

export type Props = {
  settings: AdminSettings;
};

export const FormSchema = z.object({
  spotlights: z.record(z.string(), SpotlightConfigSchema),
});
export type Form = z.infer<typeof FormSchema>;

export function useSpotlightSettings({ settings }: Props) {
  const t = useTranslation();
  const { revalidate, updateSettings } = useSettingsMutation();
  const form = useForm<Form>({
    mode: "onTouched",
    resolver: zodResolver(FormSchema),
    defaultValues: {
      spotlights: Object.fromEntries(
        SpotlightTargets.map((target) => [
          target,
          spotlightConfig(settings.metadata.spotlights, target),
        ]),
      ),
    },
  });

  const onSubmit = form.handleSubmit(async (data) => {
    const spotlights = Object.fromEntries(
      Object.entries(data.spotlights).map(([target, config]) => [
        target,
        {
          ...config,
          title: config.title.trim(),
          description: config.description.trim(),
        },
      ]),
    );

    await handle(
      async () => {
        await updateSettings({
          metadata: {
            ...settings.metadata,
            spotlights,
          },
        });
        form.reset({ spotlights });
      },
      {
        promiseToast: {
          loading: t.toasts.savingSettings,
          success: t.toasts.settingsSaved,
        },
        cleanup: async () => {
          await revalidate();
        },
      },
    );
  });

  return {
    form,
    savedSpotlights: settings.metadata.spotlights,
    onSubmit,
  };
}
