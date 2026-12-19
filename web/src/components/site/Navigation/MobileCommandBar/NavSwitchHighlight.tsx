"use client";

import { usePathname } from "next/navigation";
import { MouseEvent, PropsWithChildren, useRef } from "react";

import { css } from "@/styled-system/css";
import { Box } from "@/styled-system/jsx";

function routeMatches(pathname: string, href: string) {
  if (href === "/") return pathname === "/";
  return pathname === href || pathname.startsWith(`${href}/`);
}

function findActiveAnchor(root: HTMLElement, pathname: string) {
  let best: HTMLAnchorElement | null = null;
  root.querySelectorAll<HTMLAnchorElement>("a[href^='/']").forEach((a) => {
    const href = a.getAttribute("href")!;
    if (!routeMatches(pathname, href)) return;
    if (!best || href.length > best.getAttribute("href")!.length) best = a;
  });
  return best as HTMLAnchorElement | null;
}

const touchHoverReset = css({
  "@media (hover: none)": {
    "& :is(a, button):hover": {
      background: "transparent",
      color: "fg.subtle",
    },
  },
});

export function NavSwitchHighlight({ children }: PropsWithChildren) {
  const pathname = usePathname() ?? "/";
  const rootRef = useRef<HTMLDivElement>(null);
  const pillRef = useRef<HTMLDivElement>(null);

  function handleClickCapture(e: MouseEvent<HTMLDivElement>) {
    const root = rootRef.current;
    const pill = pillRef.current;
    if (!root || !pill) return;
    if (window.matchMedia("(prefers-reduced-motion: reduce)").matches) return;

    const target = (e.target as HTMLElement).closest<HTMLAnchorElement>(
      "a[href^='/']",
    );
    if (!target || !root.contains(target)) return;

    const from = findActiveAnchor(root, pathname);
    if (from === target) return;

    const box = root.getBoundingClientRect();
    const place = (el: HTMLElement) => {
      const r = el.getBoundingClientRect();
      return {
        transform: `translate(${r.left - box.left}px, ${r.top - box.top}px)`,
        width: `${r.width}px`,
        height: `${r.height}px`,
      };
    };

    const end = place(target);
    const start = from
      ? place(from)
      : { ...end, transform: `${end.transform} scale(0.6)` };

    pill.getAnimations().forEach((a) => a.cancel());
    pill.animate(
      [
        { ...start, opacity: 0, offset: 0 },
        { ...start, opacity: 1, offset: 0.15 },
        { ...end, opacity: 1, offset: 0.7 },
        { ...end, opacity: 0, offset: 1 },
      ],
      { duration: 360, easing: "ease-in-out" },
    );
  }

  return (
    <Box
      ref={rootRef}
      className={touchHoverReset}
      position="relative"
      w="full"
      isolation="isolate"
      onClickCapture={handleClickCapture}
    >
      <Box
        ref={pillRef}
        aria-hidden
        position="absolute"
        top="0"
        left="0"
        zIndex="hide"
        borderRadius="md"
        bg="bg.emphasized"
        opacity="0"
        pointerEvents="none"
      />
      {children}
    </Box>
  );
}
