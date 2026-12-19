import { Asset, ListingCondition, ListingPriceType } from "@/api/openapi-schema";

export type ListingDraftValues = {
  title: string;
  description: string;
  price: number | string;
  price_type: ListingPriceType;
  category: string;
  condition: ListingCondition;
};

export type ListingDraft = {
  values: ListingDraftValues;
  assets: Asset[];
  savedAt: string;
};

const PREFIX = "storyden:marketplace:listing-draft";
const MAX_AGE_MS = 30 * 24 * 60 * 60 * 1000;

export function listingDraftKey(accountID: string, slug?: string) {
  return `${PREFIX}:${accountID}:${slug ?? "new"}`;
}

export function readListingDraft(key: string): ListingDraft | undefined {
  try {
    const raw = window.localStorage.getItem(key);
    if (!raw) return undefined;
    const draft = JSON.parse(raw) as ListingDraft;
    if (!draft?.values || !Array.isArray(draft.assets)) return undefined;
    if (Date.now() - new Date(draft.savedAt).getTime() > MAX_AGE_MS) {
      window.localStorage.removeItem(key);
      return undefined;
    }
    return draft;
  } catch {
    return undefined;
  }
}

export function writeListingDraft(
  key: string,
  values: ListingDraftValues,
  assets: Asset[],
) {
  try {
    const draft: ListingDraft = {
      values,
      assets,
      savedAt: new Date().toISOString(),
    };
    window.localStorage.setItem(key, JSON.stringify(draft));
  } catch {}
}

export function clearListingDraft(key: string) {
  try {
    window.localStorage.removeItem(key);
  } catch {}
}
