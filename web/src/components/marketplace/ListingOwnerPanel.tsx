"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";

import { handle } from "@/api/client";
import {
  listingDelete,
  listingRenew,
  listingUpdate,
  useListingOfferList,
} from "@/api/openapi-client/listings";
import { Listing, ListingPriceType, ListingStatus } from "@/api/openapi-schema";
import { MemberBadge } from "@/components/member/MemberBadge/MemberBadge";
import { Button } from "@/components/ui/button";
import { FormControl } from "@/components/ui/form/FormControl";
import { FormHelperText } from "@/components/ui/form/FormHelperText";
import { FormLabel } from "@/components/ui/form/FormLabel";
import { Heading } from "@/components/ui/heading";
import { HoldToConfirmButton } from "@/components/ui/hold-to-confirm";
import { DeleteIcon } from "@/components/ui/icons/Delete";
import { LinkButton } from "@/components/ui/link-button";
import { useTranslation } from "@/lib/i18n";
import { useListingErrorMessage } from "@/lib/marketplace/errors";
import { formatCents, formatDate } from "@/lib/marketplace/marketplace";
import { useTrashRestore } from "@/lib/trash/useTrashRestore";
import { HStack, LStack, styled } from "@/styled-system/jsx";

import { ChoiceChips } from "./ChoiceChips";
import { ContactButtons } from "./ContactButtons";
import { Panel } from "./Panel";
import { statusOptions } from "./options";

const RENEW_WINDOW_MS = 7 * 24 * 60 * 60 * 1000;

type Props = {
  listing: Listing;
  onChange: () => Promise<unknown>;
  onDeleted?: () => void;
};

export function ListingOwnerPanel({ listing, onChange, onDeleted }: Props) {
  const t = useTranslation();
  const router = useRouter();
  const { offerUndo } = useTrashRestore();
  const [isConfirmingDelete, setConfirmingDelete] = useState(false);
  const [isDeleting, setDeleting] = useState(false);
  const offers = useListingOfferList(listing.slug, {
    swr: { enabled: listing.can_manage },
  });

  const canRenew =
    new Date(listing.expires_at).getTime() - Date.now() <= RENEW_WINDOW_MS;
  const isFree = listing.price_type === ListingPriceType.free;

  const describeError = useListingErrorMessage();

  async function handleStatus(status: ListingStatus) {
    await handle(
      async () => {
        await listingUpdate(listing.slug, { status });
        await onChange();
      },
      {
        promiseToast: {
          loading: t.marketplace.form.saving,
          success: t.marketplace.owner.statusUpdated,
        },
        describeError: (error) => describeError(error),
      },
    ).catch(() => undefined);
  }

  async function handleRenew() {
    await handle(
      async () => {
        await listingRenew(listing.slug);
        await onChange();
      },
      {
        promiseToast: {
          loading: t.marketplace.form.saving,
          success: t.marketplace.owner.renewed,
        },
        describeError: (error) => describeError(error),
      },
    ).catch(() => undefined);
  }

  async function handleDelete() {
    await handle(
      async () => {
        await listingDelete(listing.slug);
        if (onDeleted) {
          onDeleted();
        } else {
          router.push(
            listing.is_own
              ? "/flohmarkt?scope=mine"
              : "/flohmarkt?scope=manage",
          );
        }
        offerUndo(listing.id, t.marketplace.owner.deleted);
      },
      { describeError: (error) => describeError(error) },
    ).catch(() => undefined);
  }

  const sellerMessage = (
    isFree
      ? t.marketplace.contact.whatsappSellerInterestMessage
      : t.marketplace.contact.whatsappSellerMessage
  ).replace("{title}", listing.title);

  const manageCard = (
    <Panel>
      <Heading size="sm">
        {listing.is_own
          ? t.marketplace.owner.title
          : t.marketplace.owner.moderationTitle}
      </Heading>

      {listing.is_own && (
        <FormControl>
          <FormLabel>{t.marketplace.owner.setStatus}</FormLabel>
          <ChoiceChips
            label={t.marketplace.owner.setStatus}
            name="listing-status"
            value={listing.status}
            onChange={(v) => handleStatus(v as ListingStatus)}
            options={statusOptions(t)}
          />
          {listing.status === ListingStatus.sold && (
            <FormHelperText>{t.marketplace.owner.soldHint}</FormHelperText>
          )}
        </FormControl>
      )}

      <HStack gap="2" flexWrap="wrap">
        {listing.is_own && (
          <LinkButton
            href={`/flohmarkt/${listing.slug}/edit`}
            size="sm"
            variant="outline"
            borderRadius="full"
          >
            {t.marketplace.owner.edit}
          </LinkButton>
        )}
        {listing.can_manage && (
          <Button
            type="button"
            size="sm"
            variant="outline"
            borderRadius="full"
            disabled={!canRenew}
            onClick={handleRenew}
          >
            {t.marketplace.owner.renew}
          </Button>
        )}
        {!isConfirmingDelete && (
          <Button
            type="button"
            size="sm"
            variant="ghost"
            borderRadius="full"
            colorPalette="red"
            color="fg.error"
            onClick={() => setConfirmingDelete(true)}
          >
            <DeleteIcon />
            {t.marketplace.owner.delete}
          </Button>
        )}
      </HStack>
      {isConfirmingDelete && (
        <LStack
          gap="3"
          w="full"
          p="3"
          borderRadius="lg"
          borderWidth="thin"
          borderStyle="solid"
          colorPalette="red"
          borderColor="colorPalette.a7"
          bg="colorPalette.a2"
        >
          <styled.p fontSize="sm" fontWeight="semibold">
            {t.marketplace.owner.deleteConfirm}
          </styled.p>
          <styled.p fontSize="sm" color="fg.muted">
            {t.marketplace.owner.deleteDescription}
          </styled.p>
          <LStack gap="2" alignItems="flex-start">
            <HoldToConfirmButton
              label={t.marketplace.owner.holdToDelete}
              holdingLabel={t.marketplace.owner.holdingDelete}
              doneLabel={t.marketplace.owner.deleting}
              hint={t.marketplace.owner.holdToDeleteHint}
              disabled={isDeleting}
              onConfirm={async () => {
                setDeleting(true);
                try {
                  await handleDelete();
                } finally {
                  setDeleting(false);
                }
              }}
            />
          </LStack>
          <Button
            type="button"
            size="sm"
            variant="ghost"
            disabled={isDeleting}
            onClick={() => setConfirmingDelete(false)}
          >
            {t.common.cancel}
          </Button>
        </LStack>
      )}
      {listing.can_manage && !canRenew && (
        <FormHelperText>{t.marketplace.owner.renewHelp}</FormHelperText>
      )}
    </Panel>
  );

  const offerList = offers.data?.offers ?? [];

  return (
    <LStack gap="4" w="full">
      {manageCard}

      {listing.can_manage && (
        <Panel data-testid="listing-offers" gap="0">
          <HStack justify="space-between" pb="2">
            <Heading size="sm">
              {isFree
                ? t.marketplace.owner.interestsTitle
                : t.marketplace.owner.offersTitle}
            </Heading>
            {offerList.length > 0 && (
              <styled.span
                minW="6"
                h="6"
                px="1.5"
                borderRadius="full"
                bg="bg.accent"
                color="fg.accent"
                fontSize="xs"
                fontWeight="semibold"
                display="inline-flex"
                alignItems="center"
                justifyContent="center"
              >
                {offerList.length}
              </styled.span>
            )}
          </HStack>
          {offers.data?.offers.length === 0 && (
            <styled.p fontSize="sm" color="fg.muted">
              {isFree
                ? t.marketplace.owner.noInterests
                : t.marketplace.owner.noOffers}
            </styled.p>
          )}
          {offerList.map((o) => (
            <LStack
              key={o.id}
              gap="2"
              w="full"
              py="3"
              borderTopWidth="thin"
              borderTopStyle="solid"
              borderColor="border.subtle"
            >
              <HStack justify="space-between" w="full" gap="3">
                <MemberBadge
                  profile={o.buyer}
                  size="sm"
                  name="full-horizontal"
                />
                {isFree ? (
                  <styled.span fontSize="sm" color="fg.muted">
                    {t.marketplace.owner.interested}
                  </styled.span>
                ) : (
                  <styled.span
                    fontWeight="bold"
                    fontSize="lg"
                    fontVariantNumeric="tabular-nums"
                    flexShrink="0"
                  >
                    {formatCents(o.amount)}
                  </styled.span>
                )}
              </HStack>
              {o.message && (
                <styled.p
                  fontSize="sm"
                  whiteSpace="pre-wrap"
                  px="3"
                  py="2"
                  borderRadius="lg"
                  bg="bg.muted"
                >
                  {o.message}
                </styled.p>
              )}
              <styled.span fontSize="xs" color="fg.muted">
                {formatDate(o.updatedAt)}
              </styled.span>
              {o.buyer_phone && (
                <ContactButtons phone={o.buyer_phone} message={sellerMessage} />
              )}
            </LStack>
          ))}
        </Panel>
      )}
    </LStack>
  );
}
