import { useEffect, useLayoutEffect, useRef } from "react";

const STORAGE_PREFIX = "scroll-restoration:";

let poppedHref: string | null = null;

if (typeof window !== "undefined") {
  window.addEventListener("popstate", () => {
    poppedHref = window.location.href;
  });
}

function isHistoryNavigation() {
  if (poppedHref === window.location.href) return true;

  const [entry] = performance.getEntriesByType(
    "navigation",
  ) as PerformanceNavigationTiming[];
  return entry?.type === "back_forward" || entry?.type === "reload";
}

function storageKey(scope: string) {
  return `${STORAGE_PREFIX}${scope}:${window.location.pathname}${window.location.search}`;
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

export function useScrollRestoration(scope: string, ready: boolean) {
  const restored = useRef(false);
  const shouldRestore = useRef<boolean | null>(null);

  useEffect(() => {
    let key = storageKey(scope);
    let y = window.scrollY;

    const onScroll = () => {
      const current = storageKey(scope);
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
    };
  }, [scope]);

  useLayoutEffect(() => {
    if (shouldRestore.current === null) {
      shouldRestore.current = isHistoryNavigation();
      poppedHref = null;
    }
    if (!ready || restored.current) return;
    restored.current = true;
    if (!shouldRestore.current) return;

    const y = read(storageKey(scope));
    if (!y) return;

    const restore = () => window.scrollTo({ top: y, behavior: "instant" });
    restore();
    requestAnimationFrame(restore);
  }, [scope, ready]);
}
