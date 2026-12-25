import { useRouter } from "next/navigation";
import { parseAsString, useQueryState } from "nuqs";
import { MouseEvent, useEffect, useRef } from "react";

import { useMediaQuery } from "@/utils/useMediaQuery";

const LISTING_PATH = "/flohmarkt/";
const TYPING = "input, textarea, select, [contenteditable]";
const OPEN_DIALOG =
  "[role=dialog]:not([hidden]), [role=alertdialog]:not([hidden])";

export function useListingPanel() {
  const router = useRouter();
  const isWide = useMediaQuery("(min-width: 1280px)");
  const [slug, setSlug] = useQueryState("listing", parseAsString);
  const ownsHistoryEntry = useRef(false);

  const open = isWide === undefined ? undefined : isWide && slug !== null;

  useEffect(() => {
    if (isWide === false && slug) router.replace(LISTING_PATH + slug);
  }, [isWide, slug, router]);

  useEffect(() => {
    const onPopState = () => {
      ownsHistoryEntry.current = false;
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
    setSlug(href.slice(LISTING_PATH.length), {
      history: slug || ownsHistoryEntry.current ? "replace" : "push",
    });
    ownsHistoryEntry.current = true;
  }

  function close() {
    if (!slug) return;
    setSlug(null, { history: "replace" });
    document
      .querySelector<HTMLElement>(
        `[data-glide="${CSS.escape(slug)}"] a[data-focus-ring]`,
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
      if (document.querySelector(OPEN_DIALOG)) return;
      closeRef.current();
    };
    window.addEventListener("keydown", onKeyDown, { capture: true });
    return () =>
      window.removeEventListener("keydown", onKeyDown, { capture: true });
  }, [open]);

  return { isWide, open, slug: open ? slug : null, handleListingClick, close };
}
