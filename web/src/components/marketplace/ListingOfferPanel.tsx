"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useForm } from "react-hook-form";
import { z } from "zod";

import { handle } from "@/api/client";
import { useAccountPhoneGet } from "@/api/openapi-client/accounts";
import {
  listingOfferSubmit,
  useListingContactGet,
} from "@/api/openapi-client/listings";
import { Listing, ListingPriceType, ListingStatus } from "@/api/openapi-schema";
import { usePushPrompt } from "@/components/notifications/PushPrompt/PushPromptProvider";
import { Button } from "@/components/ui/button";
import { FormControl } from "@/components/ui/form/FormControl";
import { FormErrorText } from "@/components/ui/form/FormErrorText";
import { FormLabel } from "@/components/ui/form/FormLabel";
import { Heading } from "@/components/ui/heading";
import { Input, InputPrefix } from "@/components/ui/input";
import { useTranslation } from "@/lib/i18n";
import { en } from "@/lib/i18n/translations/en";
import { useListingErrorMessage } from "@/lib/marketplace/errors";
import {
  centsToEuros,
  eurosToCents,
  formatCents,
} from "@/lib/marketplace/marketplace";
import { Box, HStack, LStack, styled } from "@/styled-system/jsx";

import { ContactButtons } from "./ContactButtons";
import { Panel } from "./Panel";
import { PhoneRequiredNotice } from "./PhoneRequiredNotice";

const FormSchema = z.object({
  amount: z.coerce
    .number({ invalid_type_error: en.validation.listingPriceInvalid })
    .min(0, en.validation.listingPriceNegative)
    .max(1000000, en.validation.listingPriceTooHigh),
  message: z.string().max(1000, en.validation.offerMessageTooLong),
});
type Form = z.infer<typeof FormSchema>;

type Props = {
  listing: Listing;
  onOffered: () => Promise<unknown>;
  mode?: "full" | "contact" | "form";
};

export function ListingOfferPanel({
  listing,
  onOffered,
  mode = "full",
}: Props) {
  const t = useTranslation();
  const pushPrompt = usePushPrompt();
  const describeError = useListingErrorMessage();
  const phone = useAccountPhoneGet();
  const contact = useListingContactGet(listing.slug, {
    swr: { enabled: listing.has_offered },
  });

  const savedOffer = listing.my_offer;
  const savedValues: Form = {
    amount: centsToEuros(savedOffer?.amount ?? listing.price),
    message: savedOffer?.message ?? "",
  };

  const form = useForm<Form>({
    mode: "onTouched",
    resolver: zodResolver(FormSchema),
    defaultValues: savedValues,
    values: savedValues,
    resetOptions: { keepDirtyValues: true },
  });

  const unavailable =
    listing.is_expired || listing.status === ListingStatus.sold;
  const isFree = listing.price_type === ListingPriceType.free;

  const onSubmit = form.handleSubmit(async (data) => {
    const offer = await handle(
      async () =>
        listingOfferSubmit(listing.slug, {
          amount: isFree ? 0 : eurosToCents(data.amount),
          message: data.message || undefined,
        }),
      {
        promiseToast: isFree
          ? {
              loading: t.marketplace.offer.interestSending,
              success: t.marketplace.offer.interestSent,
            }
          : {
              loading: t.marketplace.offer.sending,
              success: t.marketplace.offer.sent,
            },
        describeError: (error) => describeError(error, "offer"),
      },
    ).catch(() => undefined);
    if (offer) {
      form.reset(data);
      pushPrompt.offer("listing_offer");
      await onOffered();
      await contact.mutate();
    }
  });

  const whatsappMessage = (
    isFree
      ? t.marketplace.contact.whatsappInterestMessage
      : t.marketplace.contact.whatsappMessage
  )
    .replace("{title}", listing.title)
    .replace("{amount}", formatCents(savedOffer?.amount ?? 0));

  const submitLabel = isFree
    ? listing.has_offered
      ? t.marketplace.offer.interestUpdate
      : t.marketplace.offer.interestSubmit
    : listing.has_offered
      ? t.marketplace.offer.update
      : t.marketplace.offer.submit;

  const showContact = mode !== "form";
  const showForm = mode !== "contact";
  const Frame = mode === "form" ? Bare : Panel;

  return (
    <LStack gap="4" w="full">
      {showContact && listing.has_offered && savedOffer && contact.data && (
        <Panel tone="success" data-testid="listing-contact">
          <Heading size="sm">{t.marketplace.contact.title}</Heading>
          <ContactButtons
            phone={contact.data.phone}
            message={whatsappMessage}
          />
        </Panel>
      )}

      {!showForm ? null : unavailable ? (
        <Frame w="full">
          <styled.p color="fg.muted" textAlign="center">
            {t.marketplace.offer.unavailable}
          </styled.p>
        </Frame>
      ) : phone.data && !phone.data.phone ? (
        <PhoneRequiredNotice />
      ) : (
        <Frame w="full">
          <styled.form
            display="flex"
            flexDir="column"
            gap="3"
            onSubmit={onSubmit}
          >
            {mode !== "form" && (
              <Heading size="sm">
                {isFree
                  ? t.marketplace.offer.interestTitle
                  : t.marketplace.offer.title}
              </Heading>
            )}
            <styled.p fontSize="sm" color="fg.muted">
              {isFree
                ? t.marketplace.offer.interestDescription
                : t.marketplace.offer.description}
            </styled.p>
            {listing.status === ListingStatus.reserved && (
              <styled.p
                fontSize="sm"
                px="3"
                py="2"
                borderRadius="lg"
                bg="bg.warning"
                data-testid="listing-reserved-hint"
              >
                {t.marketplace.offer.reservedHint}
              </styled.p>
            )}
            {!isFree && (
              <FormControl>
                <FormLabel>{t.marketplace.offer.amount}</FormLabel>
                <HStack gap="0" alignItems="stretch" w="full">
                  <InputPrefix>€</InputPrefix>
                  <Input
                    type="number"
                    inputMode="decimal"
                    min={0}
                    step="0.01"
                    flex="1"
                    fontSize={{ base: "md", md: "sm" }}
                    borderTopLeftRadius="none"
                    borderBottomLeftRadius="none"
                    {...form.register("amount")}
                  />
                </HStack>
                <FormErrorText>
                  {form.formState.errors.amount?.message}
                </FormErrorText>
              </FormControl>
            )}
            <FormControl>
              <FormLabel>{t.marketplace.offer.message}</FormLabel>
              <Input
                fontSize={{ base: "md", md: "sm" }}
                placeholder={t.marketplace.offer.messagePlaceholder}
                {...form.register("message")}
              />
            </FormControl>
            <Button
              type="submit"
              size="lg"
              w="full"
              borderRadius="full"
              loading={form.formState.isSubmitting}
            >
              {submitLabel}
            </Button>
          </styled.form>
        </Frame>
      )}
    </LStack>
  );
}

const Bare = Box;
