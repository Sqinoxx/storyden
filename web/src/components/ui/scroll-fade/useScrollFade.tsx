"use client";

import { useCallback, useRef } from "react";

import { css } from "@/styled-system/css";

export const scrollFadeClass = css({
  maskImage:
    "[linear-gradient(to right, transparent, black var(--scroll-fade-start), black calc(100% - var(--scroll-fade-end)), transparent)]",
  transitionProperty: "[--scroll-fade-start, --scroll-fade-end]",
  transitionDuration: "normal",
  transitionTimingFunction: "default",
  "&[data-fade-start=true]": { "--scroll-fade-start": "var(--spacing-8)" },
  "&[data-fade-end=true]": { "--scroll-fade-end": "var(--spacing-8)" },
});

export function useScrollFade<T extends HTMLElement>() {
  const cleanup = useRef<(() => void) | null>(null);

  return useCallback((el: T | null) => {
    cleanup.current?.();
    cleanup.current = null;
    if (!el) return;

    const update = () => {
      const max = el.scrollWidth - el.clientWidth;
      el.dataset["fadeStart"] = String(el.scrollLeft > 4);
      el.dataset["fadeEnd"] = String(el.scrollLeft < max - 4);
    };

    update();
    el.addEventListener("scroll", update, { passive: true });
    const resize = new ResizeObserver(update);
    resize.observe(el);
    const mutation = new MutationObserver(update);
    mutation.observe(el, { childList: true, subtree: true });

    cleanup.current = () => {
      el.removeEventListener("scroll", update);
      resize.disconnect();
      mutation.disconnect();
    };
  }, []);
}
