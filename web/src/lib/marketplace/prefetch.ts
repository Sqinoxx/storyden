import { PrefetchKind } from "next/dist/client/components/router-reducer/router-reducer-types";
import { useRouter } from "next/navigation";

import { listingList } from "@/api/openapi-client/listings";
import { ListingListOKResponse, ListingListParams } from "@/api/openapi-schema";
import { getAssetThumbnailURL } from "@/utils/asset";
import { useHoverIntent } from "@/utils/useHoverIntent";

export const GALLERY_IMAGE_WIDTH = 1280;

const MAX_AGE_MS = 10_000;

let firstPage: { at: number; result: Promise<ListingListOKResponse> } | null =
  null;

export function prefetchFirstPage() {
  if (firstPage && Date.now() - firstPage.at < MAX_AGE_MS) return;
  const result = listingList({});
  result.catch(() => {
    if (firstPage?.result === result) firstPage = null;
  });
  firstPage = { at: Date.now(), result };
}

export function takePrefetchedListings(params: ListingListParams) {
  if (Object.values(params).some((v) => v !== undefined)) return undefined;
  const taken = firstPage;
  firstPage = null;
  if (!taken || Date.now() - taken.at >= MAX_AGE_MS) return undefined;
  return taken.result.catch(() => undefined);
}

export function useMarketplacePrefetch(href: string) {
  const router = useRouter();
  return useHoverIntent(() => {
    if (window.location.pathname === href) return;
    router.prefetch(href, { kind: PrefetchKind.FULL });
    prefetchFirstPage();
  });
}

export function useListingPrefetch(href?: string, coverURL?: string) {
  const router = useRouter();
  return useHoverIntent(() => {
    if (!href) return;
    router.prefetch(href, { kind: PrefetchKind.FULL });
    if (coverURL) {
      new Image().src = getAssetThumbnailURL(coverURL, GALLERY_IMAGE_WIDTH);
    }
  });
}
