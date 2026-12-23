"use client";

import { PropsWithChildren } from "react";

import { useAccountPhoneGet } from "@/api/openapi-client/accounts";
import { ListingPriceType, ListingStatus } from "@/api/openapi-schema";
import { blockSubmitWhileUploading } from "@/components/content/blockSubmitWhileUploading";
import { ChoiceChips } from "@/components/marketplace/ChoiceChips";
import { ListingCardView } from "@/components/marketplace/ListingCard";
import {
  ListingImagesField,
  MAX_LISTING_IMAGES,
} from "@/components/marketplace/ListingImagesField";
import { NativeSelect } from "@/components/marketplace/NativeSelect";
import { PhoneRequiredNotice } from "@/components/marketplace/PhoneRequiredNotice";
import { PublishedCheck } from "@/components/marketplace/PublishedCheck";
import {
  conditionOptions,
  priceTypeOptions,
} from "@/components/marketplace/options";
import publishedStyles from "@/components/marketplace/published-check.module.css";
import { useMarketCategories } from "@/components/marketplace/useMarketCategories";
import { UnreadyBanner } from "@/components/site/Unready";
import { Breadcrumbs } from "@/components/ui/Breadcrumbs";
import { Spinner } from "@/components/ui/Spinner";
import { Button } from "@/components/ui/button";
import { FormControl } from "@/components/ui/form/FormControl";
import { FormErrorText } from "@/components/ui/form/FormErrorText";
import { FormHelperText } from "@/components/ui/form/FormHelperText";
import { FormLabel } from "@/components/ui/form/FormLabel";
import { Heading } from "@/components/ui/heading";
import { Input, InputPrefix } from "@/components/ui/input";
import { useTranslation } from "@/lib/i18n";
import {
  addDays,
  eurosToCents,
  formatDate,
  formatRemaining,
} from "@/lib/marketplace/marketplace";
import { useSettings } from "@/lib/settings/settings-client";
import { Box, Flex, Grid, HStack, LStack, styled } from "@/styled-system/jsx";
import { getAssetURL } from "@/utils/asset";

import { useListingDraft } from "./useListingDraft";
import { Props, useListingForm } from "./useListingForm";

export function ListingFormScreen(props: Props) {
  const t = useTranslation();
  const categories = useMarketCategories();
  const phone = useAccountPhoneGet();
  const settings = useSettings();
  const {
    form,
    priceType,
    assets,
    setAssets,
    uploading,
    setUploading,
    publishing,
    published,
    submitError,
    onSubmit,
  } = useListingForm(props);
  const draft = useListingDraft({
    form,
    listing: props.listing,
    assets,
    setAssets,
    publishing,
  });
  const errors = form.formState.errors;
  const preview = form.watch();

  if (!phone.data) {
    return <UnreadyBanner error={phone.error} />;
  }

  const title = props.listing
    ? t.marketplace.form.editTitle
    : t.marketplace.form.createTitle;

  const durationDays = settings.ready
    ? settings.settings.marketplace_listing_duration_days
    : undefined;
  const retentionDays = settings.ready
    ? settings.settings.marketplace_expired_retention_days
    : undefined;

  const visibility = props.listing
    ? props.listing.is_expired
      ? undefined
      : t.marketplace.form.visibilityCurrent
          .replace("{date}", formatDate(props.listing.expires_at))
          .replace("{remaining}", formatRemaining(t, props.listing.expires_at))
    : durationDays
      ? t.marketplace.form.visibilityNotice
          .replace("{days}", String(durationDays))
          .replace("{date}", formatDate(addDays(durationDays)))
      : undefined;

  return (
    <LStack gap="4" maxW="breakpoint-lg" mx="auto" w="full">
      <Breadcrumbs
        index={{ href: "/flohmarkt", label: t.nav.marketplace }}
        crumbs={[
          ...(props.listing
            ? [
                {
                  label: props.listing.title,
                  href: `/flohmarkt/${props.listing.slug}`,
                },
              ]
            : []),
          { label: title, href: "#" },
        ]}
      />

      {!phone.data.phone && !props.listing ? (
        <PhoneRequiredNotice />
      ) : (
        <Grid
          w="full"
          gap="8"
          alignItems="start"
          gridTemplateColumns={{
            base: "minmax(0, 1fr)",
            lg: "minmax(0, 1fr) token(sizes.64)",
          }}
        >
          <styled.form
            w="full"
            display="flex"
            flexDir="column"
            gap={{ base: "2", md: "4" }}
            position="relative"
            aria-busy={publishing}
            onSubmit={blockSubmitWhileUploading(uploading, onSubmit)}
          >
            {publishing && (
              <Box
                position={{ base: "fixed", lg: "absolute" }}
                inset="0"
                zIndex="overlay"
                display="flex"
                flexDirection="column"
                alignItems="center"
                justifyContent="center"
                gap="3"
                borderRadius={{ base: "none", lg: "l3" }}
                bg="bg.default/80"
                backdropBlur="md"
                backdropFilter="auto"
                data-testid="listing-publishing"
                aria-live="polite"
              >
                {published ? (
                  <PublishedCheck size="lg" />
                ) : (
                  <Spinner size="lg" />
                )}
                <styled.p
                  fontWeight="medium"
                  fontSize={published ? "lg" : undefined}
                  className={published ? publishedStyles["caption"] : undefined}
                >
                  {published
                    ? t.marketplace.form.created
                    : props.listing
                      ? t.marketplace.form.saving
                      : t.marketplace.form.creating}
                </styled.p>
                {!props.listing && !published && (
                  <styled.p fontSize="sm" color="fg.muted">
                    {t.marketplace.form.publishingHint}
                  </styled.p>
                )}
              </Box>
            )}
            <Heading
              size="2xl"
              fontWeight="bold"
              letterSpacing="tight"
              lineHeight="tight"
            >
              {title}
            </Heading>

            {draft.hasDraft && (
              <HStack
                w="full"
                gap="3"
                justify="space-between"
                flexWrap="wrap"
                fontSize="sm"
                color="fg.muted"
                data-testid="listing-draft"
              >
                <styled.p>
                  {draft.restoredAt
                    ? t.marketplace.form.draftRestored.replace(
                        "{date}",
                        formatDate(draft.restoredAt),
                      )
                    : t.marketplace.form.draftSaved}
                </styled.p>
                <Button
                  type="button"
                  size="xs"
                  variant="ghost"
                  onClick={draft.discard}
                >
                  {t.marketplace.form.draftDiscard}
                </Button>
              </HStack>
            )}

            <Section title={t.marketplace.form.sectionPhotos}>
              <FormControl>
                <ListingImagesField
                  value={assets}
                  onChange={setAssets}
                  onUploadingChange={setUploading}
                />
                <FormHelperText
                  hideBelow={assets.length === 0 ? "sm" : undefined}
                >
                  {t.marketplace.form.imagesHelp.replace(
                    "{max}",
                    String(MAX_LISTING_IMAGES),
                  )}
                </FormHelperText>
              </FormControl>
            </Section>

            <Section title={t.marketplace.form.sectionWhat}>
              <FormControl>
                <FormLabel>{t.marketplace.form.title}</FormLabel>
                <Input
                  fontSize={{ base: "md", md: "sm" }}
                  placeholder={t.marketplace.form.titlePlaceholder}
                  {...form.register("title")}
                />
                <FormErrorText>{errors.title?.message}</FormErrorText>
              </FormControl>

              <FormControl>
                <FormLabel>{t.marketplace.form.category}</FormLabel>
                <NativeSelect
                  options={categories.options}
                  {...form.register("category")}
                />
              </FormControl>

              <FormControl>
                <FormLabel>{t.marketplace.form.condition}</FormLabel>
                <ChoiceChips
                  label={t.marketplace.form.condition}
                  name="condition"
                  options={conditionOptions(t)}
                  registration={form.register("condition")}
                />
              </FormControl>
            </Section>

            <Section title={t.marketplace.form.sectionPrice}>
              <FormControl>
                <FormLabel>{t.marketplace.form.priceType}</FormLabel>
                <ChoiceChips
                  label={t.marketplace.form.priceType}
                  name="price_type"
                  options={priceTypeOptions(t)}
                  registration={form.register("price_type")}
                />
              </FormControl>

              {priceType !== ListingPriceType.free && (
                <FormControl maxW={{ md: "64" }}>
                  <FormLabel>{t.marketplace.form.price}</FormLabel>
                  <HStack gap="0" alignItems="stretch" w="full">
                    <InputPrefix>€</InputPrefix>
                    <Input
                      type="number"
                      inputMode="decimal"
                      min={0}
                      step="any"
                      flex="1"
                      fontSize={{ base: "md", md: "sm" }}
                      borderTopLeftRadius="none"
                      borderBottomLeftRadius="none"
                      {...form.register("price")}
                    />
                  </HStack>
                  <FormErrorText>{errors.price?.message}</FormErrorText>
                </FormControl>
              )}
            </Section>

            <Section title={t.marketplace.form.sectionDetails}>
              <FormControl>
                <FormLabel>{t.marketplace.form.description}</FormLabel>
                <styled.textarea
                  w="full"
                  minH="40"
                  p="2"
                  borderWidth="thin"
                  borderStyle="solid"
                  borderColor="border.default"
                  borderRadius="l2"
                  bg="bg.default"
                  fontSize={{ base: "md", md: "sm" }}
                  _placeholder={{ color: "fg.muted", opacity: "full" }}
                  placeholder={t.marketplace.form.descriptionPlaceholder}
                  {...form.register("description")}
                />
                <FormErrorText>{errors.description?.message}</FormErrorText>
              </FormControl>
            </Section>

            {submitError && !publishing && (
              <Box
                role="alert"
                data-testid="listing-submit-error"
                p="3"
                borderWidth="thin"
                borderStyle="solid"
                borderColor="border.error"
                borderRadius="l2"
                bg="bg.error"
                color="fg.error"
                fontSize="sm"
              >
                <styled.p fontWeight="semibold">{submitError.title}</styled.p>
                {submitError.description && (
                  <styled.p>{submitError.description}</styled.p>
                )}
              </Box>
            )}

            <Flex
              w="full"
              gap="3"
              direction={{ base: "column", sm: "row" }}
              justify="space-between"
              align={{ base: "stretch", sm: "center" }}
            >
              <styled.p
                fontSize="sm"
                color="fg.muted"
                data-testid="listing-visibility"
              >
                {visibility}
                {visibility && retentionDays && (
                  <>
                    {" "}
                    {t.marketplace.form.deletionNotice.replace(
                      "{days}",
                      String(retentionDays),
                    )}
                  </>
                )}
              </styled.p>
              <Button
                type="submit"
                size="lg"
                flexShrink="0"
                borderRadius="full"
                loading={(publishing && !published) || uploading}
                loadingText={uploading ? t.toasts.uploading : undefined}
                disabled={uploading || (publishing && !published)}
                pointerEvents={published ? "none" : undefined}
                aria-live="polite"
              >
                {published ? (
                  <PublishedCheck label={t.marketplace.form.created} />
                ) : props.listing ? (
                  t.marketplace.form.submitEdit
                ) : (
                  t.marketplace.form.submitCreate
                )}
              </Button>
            </Flex>
          </styled.form>

          <LStack
            gap="3"
            hideBelow="lg"
            position="sticky"
            top="[calc(var(--grid-row-padding-top) + var(--sizes-12) + var(--grid-row-padding-inner))]"
            aria-hidden
            data-testid="listing-preview"
          >
            <LStack gap="0.5">
              <styled.span fontWeight="semibold">
                {t.marketplace.form.preview}
              </styled.span>
              <styled.span fontSize="sm" color="fg.muted">
                {t.marketplace.form.previewHint}
              </styled.span>
            </LStack>
            <ListingCardView
              listing={{
                title: preview.title ?? "",
                price:
                  preview.price_type === ListingPriceType.free
                    ? 0
                    : eurosToCents(Number(preview.price) || 0),
                price_type: preview.price_type ?? ListingPriceType.negotiable,
                condition: preview.condition,
                status: props.listing?.status ?? ListingStatus.active,
                is_expired: false,
              }}
              coverURL={assets[0] ? getAssetURL(assets[0].path) : undefined}
            />
          </LStack>
        </Grid>
      )}
    </LStack>
  );
}

function Section({ title, children }: PropsWithChildren<{ title: string }>) {
  return (
    <styled.section
      w="full"
      display="flex"
      flexDir="column"
      gap="4"
      p={{ base: "0", md: "5" }}
      pt={{ base: "4", md: "5" }}
      borderTopWidth={{ base: "thin", md: "none" }}
      borderTopStyle="solid"
      borderColor="border.subtle"
      borderRadius={{ md: "xl" }}
      bg={{ md: "bg.default" }}
      outlineWidth={{ md: "thin" }}
      outlineStyle={{ md: "solid" }}
      outlineColor="border.subtle"
      outlineOffset="[calc(var(--border-widths-thin) * -1)]"
    >
      <Heading size="md" fontWeight="semibold">
        {title}
      </Heading>
      {children}
    </styled.section>
  );
}
