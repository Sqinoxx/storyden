import { zodResolver } from "@hookform/resolvers/zod";
import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { useForm } from "react-hook-form";
import { z } from "zod";

import { handle } from "@/api/client";
import { listingCreate, listingUpdate } from "@/api/openapi-client/listings";
import {
  Asset,
  Listing,
  ListingCondition,
  ListingPriceType,
} from "@/api/openapi-schema";
import { useMarketCategories } from "@/components/marketplace/useMarketCategories";
import { usePushPrompt } from "@/components/notifications/PushPrompt/PushPromptProvider";
import { useTranslation } from "@/lib/i18n";
import { en } from "@/lib/i18n/translations/en";
import {
  ErrorDescription,
  useListingErrorMessage,
} from "@/lib/marketplace/errors";
import {
  centsToEuros,
  eurosToCents,
  listingURL,
} from "@/lib/marketplace/marketplace";

const v = en.validation;

export const FormSchema = z.object({
  title: z
    .string()
    .trim()
    .min(3, v.listingTitleTooShort)
    .max(100, v.listingTitleTooLong),
  description: z.string().max(5000, v.listingDescriptionTooLong),
  price: z.coerce
    .number({ invalid_type_error: v.listingPriceInvalid })
    .min(0, v.listingPriceNegative)
    .max(1000000, v.listingPriceTooHigh),
  price_type: z.nativeEnum(ListingPriceType),
  category: z.string().min(1, v.listingCategoryRequired),
  condition: z.nativeEnum(ListingCondition),
});
export type Form = z.infer<typeof FormSchema>;

const PUBLISHED_HOLD_MS = 1400;

export type Props = {
  listing?: Listing;
};

export function useListingForm({ listing }: Props) {
  const t = useTranslation();
  const { categories } = useMarketCategories();
  const router = useRouter();
  const pushPrompt = usePushPrompt();
  const [assets, setAssets] = useState<Asset[]>(listing?.assets ?? []);
  const [uploading, setUploading] = useState(false);
  const [publishing, setPublishing] = useState(false);
  const [published, setPublished] = useState(false);
  const [submitError, setSubmitError] = useState<ErrorDescription>();
  const describeError = useListingErrorMessage();

  const form = useForm<Form>({
    mode: "onTouched",
    resolver: zodResolver(FormSchema),
    defaultValues: {
      title: listing?.title ?? "",
      description: listing?.description ?? "",
      price: listing ? centsToEuros(listing.price) : 0,
      price_type: listing?.price_type ?? ListingPriceType.negotiable,
      category: listing?.category ?? categories[0]?.id ?? "",
      condition: listing?.condition ?? ListingCondition.used,
    },
  });

  const priceType = form.watch("price_type");

  const firstCategory = categories[0]?.id;
  useEffect(() => {
    if (firstCategory && !form.getValues("category")) {
      form.setValue("category", firstCategory);
    }
  }, [firstCategory, form]);

  const onSubmit = form.handleSubmit(
    async (data) => {
      if (publishing) return;
      setPublishing(true);
      setSubmitError(undefined);
      const body = {
        title: data.title,
        description: data.description,
        price:
          data.price_type === ListingPriceType.free
            ? 0
            : eurosToCents(data.price),
        price_type: data.price_type,
        category: data.category,
        condition: data.condition,
        asset_ids: assets.map((a) => a.id),
      };

      const saved = await handle(
        async () => {
          if (listing) {
            return await listingUpdate(listing.slug, body);
          }
          return await listingCreate(body);
        },
        {
          promiseToast: listing
            ? {
                loading: t.marketplace.form.saving,
                success: t.marketplace.form.saved,
              }
            : undefined,
          describeError: (error) => {
            const described = describeError(error, listing ? "save" : "create");
            setSubmitError(described);
            return described;
          },
        },
      ).catch(() => undefined);

      if (saved) {
        if (!listing) {
          setPublished(true);
          await new Promise((resolve) =>
            setTimeout(resolve, PUBLISHED_HOLD_MS),
          );
          pushPrompt.offer("listing_create");
          router.replace("/flohmarkt");
        }
        router.push(listingURL(saved));
      } else {
        setPublishing(false);
      }
    },
    () => setSubmitError({ title: t.marketplace.errors.checkFields }),
  );

  return {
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
  };
}
