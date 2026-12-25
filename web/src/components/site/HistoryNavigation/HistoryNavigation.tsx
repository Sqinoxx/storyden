"use client";

import { usePathname } from "next/navigation";
import { useLayoutEffect } from "react";

import "@/utils/poppedHref";

const ATTRIBUTE = "data-history-navigation";

let poppedPathname: string | null = null;

if (typeof window !== "undefined") {
  window.addEventListener("popstate", () => {
    poppedPathname = window.location.pathname;
    document.documentElement.setAttribute(ATTRIBUTE, "");
  });
}

export function HistoryNavigation() {
  const pathname = usePathname();

  useLayoutEffect(() => {
    if (poppedPathname !== window.location.pathname) {
      document.documentElement.removeAttribute(ATTRIBUTE);
    }
    poppedPathname = null;
  }, [pathname]);

  return null;
}
