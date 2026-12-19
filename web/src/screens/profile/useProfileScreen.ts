"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useRouter } from "next/navigation";
import { parseAsBoolean, useQueryState } from "nuqs";
import { useForm } from "react-hook-form";
import { z } from "zod";

import { handle } from "@/api/client";
import { useProfileGet } from "@/api/openapi-client/profiles";
import {
  Account,
  AccountMutableProps,
  ProfileGetOKResponse,
} from "@/api/openapi-schema";
import { useSession } from "@/auth";
import { useTranslation } from "@/lib/i18n";
import {
  ACADEMIC_META_KEY,
  SemesterSchema,
  parseAcademicMeta,
} from "@/lib/profile/academic";
import { useProfileMutations } from "@/lib/profile/mutation";
import type { SignatureConfig } from "@/lib/settings/settings";
import { hasPermissionOr } from "@/utils/permissions";
import { isSlug } from "@/utils/slugify";

export type Props = {
  initialSession?: Account;
  profile: ProfileGetOKResponse;
  initialSignatureConfig: SignatureConfig;
};

export const FormSchema = z.object({
  name: z.string().min(1, "Please enter a name."),
  handle: z
    .string()
    .min(1, "Please enter a handle")
    .max(30, "Handle must be 30 characters or less")
    .refine(isSlug, {
      message:
        "Handle may only contain lowercase letters, numbers, hyphens and underscores. No capital letters, spaces or special characters.",
    }),

  bio: z.string(),
  signature: z.string(),
  semester: SemesterSchema.optional(),
});
export type Form = z.infer<typeof FormSchema>;

export function useProfileScreen({
  initialSession,
  profile,
  initialSignatureConfig,
}: Props) {
  const t = useTranslation();
  const router = useRouter();
  const session = useSession(initialSession);
  const signaturesEnabled = initialSignatureConfig.enabled;
  const [isEditing, setEditing] = useQueryState("edit", {
    ...parseAsBoolean,
    defaultValue: false,
    clearOnDefault: true,
  });

  const form = useForm<Form>({
    mode: "onTouched",
    resolver: zodResolver(FormSchema),
    defaultValues: {
      name: profile.name,
      handle: profile.handle,
      bio: profile.bio,
      signature: profile.signature ?? "",
      semester: parseAcademicMeta(profile.meta)?.semester,
    },
  });

  const { update, revalidate } = useProfileMutations(profile.handle);

  const { data, error } = useProfileGet(profile.handle, {
    swr: { fallbackData: profile },
  });
  if (!data) {
    return {
      ready: false as const,
      error,
    };
  }

  function handleSetEditing() {
    setEditing(true);
  }

  const handleSave = form.handleSubmit(async ({ semester, ...data }) => {
    const payload: AccountMutableProps = {
      ...data,
      signature: signaturesEnabled ? data.signature : undefined,
      // Only the number is sent; the server anchors it to the current term.
      // Metadata is merged server-side, so unrelated settings survive.
      ...(semester === undefined
        ? {}
        : { meta: { [ACADEMIC_META_KEY]: { semester } } }),
    };

    await handle(
      async () => {
        await update(payload);

        if (data.handle !== profile.handle) {
          router.replace(`/m/${data.handle}`);
        } else {
          setEditing(false);
        }
      },
      {
        cleanup: async () => await revalidate(),
        promiseToast: {
          loading: t.toasts.updatingProfile,
          success: t.toasts.profileUpdated,
        },
      },
    );
  });

  const isSelf = session?.id === data.id;
  const canViewAccount = hasPermissionOr(
    session,
    () => isSelf,
    "VIEW_ACCOUNTS",
  );

  return {
    ready: true as const,
    form,
    state: {
      isEditing,
      isSelf,
      canViewAccount,
      signaturesEnabled,
    },
    data: {
      session,
      profile: data,
    },
    handlers: {
      handleSetEditing,
      handleSave,
    },
  };
}
