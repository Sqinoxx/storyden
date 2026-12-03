import { useMemo, useRef } from "react";
import { Controller } from "react-hook-form";

import { useAccessPassList } from "@/api/openapi-client/access";
import { useCategoryList } from "@/api/openapi-client/categories";
import { useExamProtocolConfigGet } from "@/api/openapi-client/exam-protocols";
import { Button } from "@/components/ui/button";
import { FormControl } from "@/components/ui/form/FormControl";
import { FormErrorText } from "@/components/ui/form/FormErrorText";
import { FormHelperText } from "@/components/ui/form/FormHelperText";
import { FormLabel } from "@/components/ui/form/FormLabel";
import { Heading } from "@/components/ui/heading";
import { AddIcon } from "@/components/ui/icons/Add";
import { Switch } from "@/components/ui/switch";
import { lockedCategoryOptions } from "@/lib/exam-protocol/categories";
import { DEFAULT_LOGO_PATH } from "@/lib/exam-protocol/format";
import { useTranslation } from "@/lib/i18n";
import { CardBox, HStack, LStack, WStack, styled } from "@/styled-system/jsx";
import { lstack } from "@/styled-system/patterns";
import { getAssetURL } from "@/utils/asset";

import { ExamTypeEditor } from "./ExamTypeEditor";
import {
  Props,
  emptyExam,
  useExamProtocolSettings,
} from "./useExamProtocolSettings";

export function ExamProtocolSettingsForm(props: Props) {
  const t = useTranslation();
  const a = t.examProtocols.admin;
  const { data: config } = useExamProtocolConfigGet();
  const fileInput = useRef<HTMLInputElement>(null);
  const {
    control,
    register,
    formState,
    exams,
    logoAsset,
    onSubmit,
    uploadLogo,
    resetLogo,
  } = useExamProtocolSettings(props);
  const { data: categoryData } = useCategoryList();
  const { data: passData } = useAccessPassList();
  const categories = useMemo(
    () =>
      lockedCategoryOptions(
        categoryData?.categories ?? [],
        passData?.passes ?? [],
      ),
    [categoryData, passData],
  );

  const logoSrc = logoAsset
    ? getAssetURL(`api/assets/${logoAsset}`)
    : DEFAULT_LOGO_PATH;

  return (
    <styled.form
      width="full"
      display="flex"
      flexDirection="column"
      gap="4"
      onSubmit={onSubmit}
    >
      <CardBox className={lstack()}>
        <WStack>
          <Heading size="md">{a.title}</Heading>
          <Button type="submit" loading={formState.isSubmitting}>
            {t.common.save}
          </Button>
        </WStack>

        <styled.p color="fg.muted">{a.description}</styled.p>

        <FormControl>
          <Controller
            control={control}
            name="enabled"
            render={({ field }) => (
              <Switch
                checked={field.value}
                onCheckedChange={({ checked }) => field.onChange(checked)}
              >
                {a.enabledLabel}
              </Switch>
            )}
          />
          <FormHelperText>{a.enabledHelp}</FormHelperText>
        </FormControl>

        <FormControl>
          <FormLabel>{a.exams}</FormLabel>
          <FormHelperText>{a.examsHelp}</FormHelperText>
          <LStack gap="3" mt="2">
            {exams.fields.map((field, index) => (
              <ExamTypeEditor
                key={field.key}
                index={index}
                examID={field.id}
                control={control}
                register={register}
                errors={formState.errors}
                categories={categories}
                canRemove={exams.fields.length > 1}
                onRemove={() => exams.remove(index)}
              />
            ))}
            <Button
              type="button"
              size="sm"
              variant="subtle"
              onClick={() => exams.append(emptyExam)}
            >
              <AddIcon /> {a.addExam}
            </Button>
          </LStack>
          <FormErrorText>
            {formState.errors.exams?.message ??
              formState.errors.exams?.root?.message}
          </FormErrorText>
        </FormControl>

        <FormControl>
          <FormLabel>{a.requiredFields}</FormLabel>
          <FormHelperText>{a.requiredFieldsHelp}</FormHelperText>
          <LStack gap="2" mt="2">
            {config?.fields.map((f) => (
              <Controller
                key={f.id}
                control={control}
                name={`required.${f.id}`}
                render={({ field }) => (
                  <Switch
                    size="sm"
                    checked={field.value ?? true}
                    onCheckedChange={({ checked }) => field.onChange(checked)}
                  >
                    {f.label.replace(/:$/, "")}
                  </Switch>
                )}
              />
            ))}
          </LStack>
        </FormControl>

        <FormControl>
          <FormLabel>{a.logo}</FormLabel>
          <FormHelperText>{a.logoHelp}</FormHelperText>
          <HStack gap="4" mt="2" alignItems="center">
            <styled.img
              src={logoSrc}
              alt={a.logo}
              w="20"
              h="20"
              objectFit="contain"
              borderWidth="thin"
              borderColor="border.subtle"
              borderRadius="md"
              bg="white"
            />
            <LStack gap="2">
              <styled.input
                ref={fileInput}
                type="file"
                accept="image/png,image/jpeg"
                display="none"
                data-testid="exam-logo-input"
                onChange={async (e) => {
                  const file = e.target.files?.[0];
                  e.target.value = "";
                  if (file) await uploadLogo(file);
                }}
              />
              <Button
                type="button"
                size="sm"
                variant="subtle"
                onClick={() => fileInput.current?.click()}
              >
                {a.logoUpload}
              </Button>
              {logoAsset && (
                <Button
                  type="button"
                  size="sm"
                  variant="ghost"
                  onClick={resetLogo}
                >
                  {a.logoReset}
                </Button>
              )}
            </LStack>
          </HStack>
        </FormControl>
      </CardBox>
    </styled.form>
  );
}
