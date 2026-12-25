import { useRouter } from "next/navigation";
import { parseAsString, useQueryState } from "nuqs";
import { MouseEvent, useEffect, useRef } from "react";

import { useUsageDetail } from "@/lib/usage/UsageTracker";
import { useMediaQuery } from "@/utils/useMediaQuery";

const LISTING_PATH = "/flohmarkt/";
const TYPING = "input, textarea, select, [contenteditable]";
const OPEN_OVERLAY = [
  "[role=dialog]:not([hidden])",
  "[role=alertdialog]:not([hidden])",
  "[role=menu][data-state=open]",
  "[role=listbox][data-state=open]",
].join(", ");

function searchWithoutListing() {
  const params = new URLSearchParams(window.location.search);
  params.delete("listing");
  params.sort();
  return params.toString();
}

export function useListingPanel() {
  const router = useRouter();
  const isWide = useMediaQuery("(min-width: 1280px)");
  const [slug, setSlug] = useQueryState("listing", parseAsString);
  const slugRef = useRef<string | null>(null);
  const openedFrom = useRef<string | null>(null);
  const goingBack = useRef(false);

  const open = isWide === undefined ? undefined : isWide && slug !== null;
  useUsageDetail(open ? LISTING_PATH + slug : null);

  useEffect(() => {
    slugRef.current = slug;
    if (!slug) openedFrom.current = null;
    return () => {
      slugRef.current = null;
    };
  }, [slug]);

  useEffect(() => {
    if (isWide === false && slug) router.replace(LISTING_PATH + slug);
  }, [isWide, slug, router]);

  useEffect(() => {
    const onPopState = () => {
      openedFrom.current = null;
      goingBack.current = false;
    };
    window.addEventListener("popstate", onPopState);
    return () => {
      window.removeEventListener("popstate", onPopState);
      window.history.scrollRestoration = "auto";
    };
  }, []);

  function handleListingClick(event: MouseEvent<HTMLElement>) {
    if (!isWide || event.button !== 0) return;
    if (event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) {
      return;
    }

    const href = (event.target as Element)
      .closest(`a[href^="${LISTING_PATH}"]`)
      ?.getAttribute("href");
    if (!href) return;

    event.preventDefault();
    event.stopPropagation();

    // Going back must close the panel where the reader is now, not scroll to
    // where they were when it opened.
    window.history.scrollRestoration = "manual";
    const from = searchWithoutListing();
    const flushed = setSlug(href.slice(LISTING_PATH.length), {
      history: slug ? "replace" : "push",
    });
    if (!slug) {
      flushed.then(() => {
        if (slugRef.current) openedFrom.current = from;
      });
    }
  }

  function close(only?: string) {
    const current = slugRef.current;
    if (!current || goingBack.current) return;
    if (only !== undefined && only !== current) return;

    if (openedFrom.current === searchWithoutListing()) {
      goingBack.current = true;
      window.history.back();
    } else {
      setSlug(null, { history: "replace" });
    }

    document
      .querySelector<HTMLElement>(
        `[data-glide="${CSS.escape(current)}"] a[data-focus-ring]`,
      )
      ?.focus({ preventScroll: true });
  }

  const closeRef = useRef(close);
  closeRef.current = close;

  useEffect(() => {
    if (!open) return;
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key !== "Escape") return;
      if ((event.target as Element).matches?.(TYPING)) return;
      if (document.querySelector(OPEN_OVERLAY)) return;
      closeRef.current();
    };
    window.addEventListener("keydown", onKeyDown, { capture: true });
    return () =>
      window.removeEventListener("keydown", onKeyDown, { capture: true });
  }, [open]);

  return { isWide, open, slug: open ? slug : null, handleListingClick, close };
}
