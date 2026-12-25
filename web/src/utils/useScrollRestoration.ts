import { useEffect, useLayoutEffect, useRef } from "react";

import { clearPoppedHref, getPoppedHref } from "./poppedHref";

const STORAGE_PREFIX = "scroll-restoration:";

function isHistoryNavigation() {
  if (getPoppedHref() === window.location.href) return true;

  const [entry] = performance.getEntriesByType(
    "navigation",
  ) as PerformanceNavigationTiming[];
  return entry?.type === "back_forward" || entry?.type === "reload";
}

function storageKey(
  scope: string,
  ignoredParam?: string,
  href = window.location.href,
) {
  const url = new URL(href);
  if (ignoredParam) url.searchParams.delete(ignoredParam);
  return `${STORAGE_PREFIX}${scope}:${url.pathname}?${url.searchParams}`;
}

function read(key: string) {
  try {
    const value = sessionStorage.getItem(key);
    return value == null ? null : Number(value);
  } catch {
    return null;
  }
}

function write(key: string, y: number) {
  try {
    sessionStorage.setItem(key, String(Math.round(y)));
  } catch {}
}

export function useScrollRestoration(
  scope: string,
  ready: boolean,
  ignoredParam?: string,
) {
  const restored = useRef(false);
  const shouldRestore = useRef<boolean | null>(null);

  useEffect(() => {
    let key = storageKey(scope, ignoredParam);
    let y = window.scrollY;

    const onScroll = () => {
      const current = storageKey(scope, ignoredParam);
      if (current !== key) {
        write(key, y);
        key = current;
        restored.current = true;
      }
      y = window.scrollY;
    };
    const persist = () => write(key, y);

    window.addEventListener("scroll", onScroll, { passive: true });
    window.addEventListener("pagehide", persist);
    return () => {
      window.removeEventListener("scroll", onScroll);
      window.removeEventListener("pagehide", persist);
      persist();
      const popped = getPoppedHref();
      if (popped && storageKey(scope, ignoredParam, popped) === key) {
        clearPoppedHref();
      }
    };
  }, [scope, ignoredParam]);

  useLayoutEffect(() => {
    if (shouldRestore.current === null) {
      shouldRestore.current = isHistoryNavigation();
      clearPoppedHref();
    }
    if (!ready || restored.current) return;
    restored.current = true;
    if (!shouldRestore.current) return;

    const y = read(storageKey(scope, ignoredParam));
    if (!y) return;

    const restore = () => window.scrollTo({ top: y, behavior: "instant" });
    restore();
    requestAnimationFrame(restore);
  }, [scope, ready, ignoredParam]);
}
