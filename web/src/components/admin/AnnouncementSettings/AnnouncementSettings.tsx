import { createListCollection } from "@ark-ui/react";

import { ContentFormField } from "@/components/content/ContentComposer/ContentField";
import { FormErrorText } from "@/components/ui/FormErrorText";
import { Button } from "@/components/ui/button";
import { DatePickerInputField } from "@/components/ui/form/DatePickerField";
import { FormControl } from "@/components/ui/form/FormControl";
import { FormHelperText } from "@/components/ui/form/FormHelperText";
import { FormLabel } from "@/components/ui/form/FormLabel";
import { SelectField } from "@/components/ui/form/SelectField";
import { Heading } from "@/components/ui/heading";
import { useTranslation } from "@/lib/i18n";
import { CardBox, Stack, WStack, styled } from "@/styled-system/jsx";
import { lstack } from "@/styled-system/patterns";

import {
  Form,
  Props,
  useAnnouncementSettings,
} from "./useAnnouncementSettings";

export function AnnouncementSettingsForm(props: Props) {
  const t = useTranslation();
  const MOTD_TYPE_COLLECTION = createListCollection({
    items: [
      { label: t.settings.motd.typeCelebration, value: "celebration" },
      { label: t.settings.motd.typeInformation, value: "information" },
      { label: t.settings.motd.typeAlert, value: "alert" },
    ],
  });
  const {
    control,
    formState,
    onSubmit,
    onClearMotdDates,
    onClearMotd,
    motdContentInitialValue,
    motdContentResetKey,
  } = useAnnouncementSettings(props);

  return (
    <CardBox className={lstack()}>
      <styled.form
        width="full"
        display="flex"
        flexDirection="column"
        gap="4"
        alignItems="start"
        onSubmit={onSubmit}
      >
        <WStack>
          <Heading size="md">{t.settings.motd.title}</Heading>
          <Button type="submit">{t.settings.motd.save}</Button>
        </WStack>

        <FormControl>
          <WStack alignItems="center">
            <FormLabel>{t.settings.motd.content}</FormLabel>
            <Button
              type="button"
              size="xs"
              variant="outline"
              onClick={onClearMotd}
            >
              {t.settings.motd.clear}
            </Button>
          </WStack>
          <CardBox>
            <ContentFormField
              control={control}
              name="motdContent"
              initialValue={motdContentInitialValue}
              resetKey={motdContentResetKey}
              placeholder={t.settings.motd.contentPlaceholder}
            />
            <FormErrorText>
              {formState.errors.motdContent?.message}
            </FormErrorText>
          </CardBox>
          <FormHelperText>{t.settings.motd.contentHelper}</FormHelperText>
        </FormControl>

        <Stack
          gap="4"
          direction={{
            base: "column",
            lg: "row",
          }}
          width="full"
        >
          <FormControl>
            <FormLabel>{t.settings.motd.startsAt}</FormLabel>
            <DatePickerInputField<Form> name="motdStartAt" control={control} />
            <FormErrorText>
              {formState.errors.motdStartAt?.message}
            </FormErrorText>
          </FormControl>

          <FormControl>
            <FormLabel>{t.settings.motd.endsAt}</FormLabel>
            <DatePickerInputField<Form> name="motdEndAt" control={control} />
            <FormErrorText>{formState.errors.motdEndAt?.message}</FormErrorText>
          </FormControl>
        </Stack>
        <Button
          type="button"
          size="xs"
          variant="outline"
          onClick={onClearMotdDates}
        >
          {t.settings.motd.clearDates}
        </Button>

        <FormControl>
          <FormLabel>{t.settings.motd.alertType}</FormLabel>
          <SelectField<Form, (typeof MOTD_TYPE_COLLECTION.items)[number]>
            control={control}
            name="motdType"
            collection={MOTD_TYPE_COLLECTION}
            placeholder={t.settings.motd.alertTypePlaceholder}
          />
          <FormErrorText>{formState.errors.motdType?.message}</FormErrorText>
          <FormHelperText>{t.settings.motd.alertTypeHelper}</FormHelperText>
        </FormControl>

        <WStack justifyContent="end">
          <Button type="submit">{t.settings.motd.save}</Button>
        </WStack>
      </styled.form>
    </CardBox>
  );
}
