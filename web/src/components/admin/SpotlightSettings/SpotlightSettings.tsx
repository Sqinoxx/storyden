import { useState } from "react";
import { Controller, UseFormReturn, useWatch } from "react-hook-form";

import {
  FeatureSpotlightPreview,
} from "@/components/site/FeatureSpotlight/FeatureSpotlight";
import { resetFeatureSpotlight } from "@/components/site/FeatureSpotlight/useFeatureSpotlight";
import { Button } from "@/components/ui/button";
import { FormControl } from "@/components/ui/form/FormControl";
import { FormHelperText } from "@/components/ui/form/FormHelperText";
import { FormLabel } from "@/components/ui/form/FormLabel";
import { Heading } from "@/components/ui/heading";
import { IconButton } from "@/components/ui/icon-button";
import { MarketplaceIcon } from "@/components/ui/icons/Marketplace";
import { Input } from "@/components/ui/input";
import { Switch } from "@/components/ui/switch";
import { useTranslation } from "@/lib/i18n";
import {
  SpotlightSettings,
  SpotlightTarget,
  SpotlightTargets,
  spotlightConfig,
  spotlightStorageId,
} from "@/lib/settings/spotlights";
import { CardBox, Grid, HStack, LStack, WStack, styled } from "@/styled-system/jsx";
import { lstack } from "@/styled-system/patterns";

import { Form, Props, useSpotlightSettings } from "./useSpotlightSettings";

export function SpotlightSettingsForm(props: Props) {
  const t = useTranslation();
  const { form, savedSpotlights, onSubmit } = useSpotlightSettings(props);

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
          <Heading size="md">{t.featureSpotlight.admin.title}</Heading>
          <Button type="submit" loading={form.formState.isSubmitting}>
            {t.common.save}
          </Button>
        </WStack>
        <styled.p color="fg.muted">
          {t.featureSpotlight.admin.description}
        </styled.p>
      </CardBox>

      {SpotlightTargets.map((target) => (
        <SpotlightTargetCard
          key={target}
          target={target}
          form={form}
          saved={savedSpotlights}
        />
      ))}
    </styled.form>
  );
}

const targetIcons: Record<SpotlightTarget, React.ReactNode> = {
  marketplace: <MarketplaceIcon />,
};

function SpotlightTargetCard({
  target,
  form,
  saved,
}: {
  target: SpotlightTarget;
  form: UseFormReturn<Form>;
  saved: SpotlightSettings;
}) {
  const t = useTranslation();
  const defaults = t.featureSpotlight[target];
  const { control, register, setValue } = form;
  const [resetForMe, setResetForMe] = useState(false);

  const config = useWatch({ control, name: `spotlights.${target}` });
  const savedVersion = spotlightConfig(saved, target).version;
  const pendingShowAgain = config.version > savedVersion;

  function handleShowAgainEveryone() {
    setValue(`spotlights.${target}.version`, savedVersion + 1, {
      shouldDirty: true,
    });
  }

  function handleShowAgainMe() {
    resetFeatureSpotlight(spotlightStorageId(target, savedVersion));
    setResetForMe(true);
  }

  return (
    <CardBox data-testid={`spotlight-admin-${target}`}>
      <Grid
        gridTemplateColumns={{ base: "1fr", md: "minmax(0, 1fr) auto" }}
        gap="6"
        alignItems="start"
      >
        <LStack gap="4">
          <HStack gap="2">
            <Heading size="sm">{t.featureSpotlight.admin.targets[target]}</Heading>
            <styled.span
              fontSize="xs"
              color="fg.muted"
              borderWidth="thin"
              borderColor="border.default"
              borderRadius="full"
              px="2"
            >
              {t.featureSpotlight.admin.round} {config.version}
            </styled.span>
          </HStack>

          <FormControl>
            <Controller
              control={control}
              name={`spotlights.${target}.enabled`}
              render={({ field }) => (
                <Switch
                  checked={field.value}
                  onCheckedChange={({ checked }) => field.onChange(checked)}
                >
                  {t.featureSpotlight.admin.enabledLabel}
                </Switch>
              )}
            />
            <FormHelperText>{t.featureSpotlight.admin.enabledHelp}</FormHelperText>
          </FormControl>

          <FormControl>
            <FormLabel>{t.featureSpotlight.admin.titleLabel}</FormLabel>
            <Input
              aria-label={t.featureSpotlight.admin.titleLabel}
              placeholder={defaults.title}
              maxLength={80}
              {...register(`spotlights.${target}.title`)}
            />
          </FormControl>

          <FormControl>
            <FormLabel>{t.featureSpotlight.admin.descriptionLabel}</FormLabel>
            <styled.textarea
              aria-label={t.featureSpotlight.admin.descriptionLabel}
              placeholder={defaults.description}
              maxLength={280}
              rows={3}
              width="full"
              borderWidth="thin"
              borderRadius="l2"
              borderColor="border.default"
              p="2"
              fontSize="sm"
              {...register(`spotlights.${target}.description`)}
            />
            <FormHelperText>
              {t.featureSpotlight.admin.defaultTextHelp}
            </FormHelperText>
          </FormControl>

          <LStack gap="2">
            <HStack gap="2" flexWrap="wrap">
              <Button
                type="button"
                size="sm"
                variant="subtle"
                disabled={pendingShowAgain}
                onClick={handleShowAgainEveryone}
              >
                {t.featureSpotlight.admin.showAgainEveryone}
              </Button>
              <Button
                type="button"
                size="sm"
                variant="ghost"
                onClick={handleShowAgainMe}
              >
                {t.featureSpotlight.admin.showAgainMe}
              </Button>
            </HStack>
            <FormHelperText>
              {pendingShowAgain
                ? t.featureSpotlight.admin.showAgainPending
                : resetForMe
                  ? t.featureSpotlight.admin.showAgainMeDone
                  : t.featureSpotlight.admin.showAgainEveryoneHelp}
            </FormHelperText>
          </LStack>
        </LStack>

        <LStack
          gap="2"
          alignItems="center"
          p="4"
          borderRadius="l3"
          bg="bg.subtle"
          minW="72"
          opacity={config.enabled ? "full" : "5"}
        >
          <styled.p fontSize="xs" color="fg.muted" alignSelf="flex-start">
            {t.featureSpotlight.admin.preview}
          </styled.p>
          <FeatureSpotlightPreview
            title={config.title.trim() || defaults.title}
            description={config.description.trim() || defaults.description}
          >
            <IconButton type="button" variant="ghost" size="sm" tabIndex={-1}>
              {targetIcons[target]}
            </IconButton>
          </FeatureSpotlightPreview>
        </LStack>
      </Grid>
    </CardBox>
  );
}
