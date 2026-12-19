import { zodResolver } from "@hookform/resolvers/zod";
import { useFieldArray, useForm } from "react-hook-form";
import { toast } from "sonner";
import { z } from "zod";

import { handle } from "@/api/client";
import { assetUpload } from "@/api/openapi-client/assets";
import { ExamType } from "@/api/openapi-schema";
import { slugify, uniqueID } from "@/lib/exam-protocol/subjects";
import { useTranslation } from "@/lib/i18n";
import { useSettingsMutation } from "@/lib/settings/mutation";
import { AdminSettings } from "@/lib/settings/settings";

export type Props = {
  settings: AdminSettings;
};

const SubjectSchema = z.object({
  id: z.string(),
  name: z.string().trim().min(1).max(64),
});

const ExamSchema = z.object({
  id: z.string(),
  name: z.string().trim().min(1).max(64),
  titleTemplate: z.string().trim().max(200),
  categoryID: z.string(),
  subjects: z.array(SubjectSchema).min(1),
});

export const FormSchema = z.object({
  enabled: z.boolean(),
  exams: z.array(ExamSchema).min(1),
  required: z.record(z.string(), z.boolean().optional()),
});
export type Form = z.infer<typeof FormSchema>;
export type ExamForm = z.infer<typeof ExamSchema>;

export const emptyExam: ExamForm = {
  id: "",
  name: "",
  titleTemplate: "Fragensammlung {semester} {jahr}",
  categoryID: "",
  subjects: [{ id: "", name: "" }],
};

function toForm(e: ExamType): ExamForm {
  return {
    id: e.id,
    name: e.name,
    titleTemplate: e.title_template,
    categoryID: e.category_id ?? "",
    subjects: e.subjects,
  };
}

export function useExamProtocolSettings({ settings }: Props) {
  const t = useTranslation();
  const { revalidate, updateSettings } = useSettingsMutation();
  const exam = settings.services?.exam;

  const form = useForm<Form>({
    mode: "onTouched",
    resolver: zodResolver(FormSchema),
    defaultValues: {
      enabled: exam?.enabled ?? false,
      exams: (exam?.exams ?? []).map(toForm),
      required: exam?.required_fields ?? {},
    },
  });

  const exams = useFieldArray({
    control: form.control,
    name: "exams",
    keyName: "key",
  });

  const onSubmit = form.handleSubmit(
    async (data) => {
      await handle(
        async () => {
          await updateSettings({
            services: {
              exam: {
                enabled: data.enabled,
                exams: withIDs(data.exams),
                required_fields: definedOnly(data.required),
              },
            },
          });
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
    },
    () => {
      toast.error(t.examProtocols.admin.invalid);
    },
  );

  async function saveLogo(logo: string) {
    await updateSettings({ services: { exam: { logo_asset: logo } } });
  }

  async function uploadLogo(file: File) {
    await handle(
      async () => {
        const asset = await assetUpload(file, { filename: file.name });
        await saveLogo(asset.filename);
      },
      {
        promiseToast: {
          loading: t.toasts.uploading,
          success: t.toasts.settingsSaved,
        },
        cleanup: async () => {
          await revalidate();
        },
      },
    );
  }

  async function resetLogo() {
    await handle(
      async () => {
        await saveLogo("");
      },
      {
        cleanup: async () => {
          await revalidate();
        },
      },
    );
  }

  return {
    control: form.control,
    register: form.register,
    formState: form.formState,
    exams,
    logoAsset: exam?.logo_asset,
    onSubmit,
    uploadLogo,
    resetLogo,
  };
}

function withIDs(exams: Form["exams"]): ExamType[] {
  const takenExams = new Set(exams.map((e) => e.id).filter(Boolean));

  return exams.map((e) => {
    const takenSubjects = new Set(e.subjects.map((s) => s.id).filter(Boolean));

    return {
      id: e.id || uniqueID(slugify(e.name, "pruefung"), takenExams),
      name: e.name.trim(),
      title_template: e.titleTemplate.trim(),
      category_id: e.categoryID || undefined,
      subjects: e.subjects.map((s) => ({
        id: s.id || uniqueID(slugify(s.name, "fach"), takenSubjects),
        name: s.name.trim(),
      })),
    };
  });
}

function definedOnly(required: Form["required"]): Record<string, boolean> {
  return Object.fromEntries(
    Object.entries(required).filter(
      (entry): entry is [string, boolean] => entry[1] !== undefined,
    ),
  );
}
