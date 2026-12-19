"use client";

import { Toaster } from "sonner";

import { useTheme } from "@/lib/theme/ThemeProvider";
import { useMediaQuery } from "@/utils/useMediaQuery";

const MOBILE_TOP_OFFSET = {
  top: "calc(env(safe-area-inset-top) + var(--spacing-6))",
};

export function SiteToaster() {
  const { resolvedTheme } = useTheme();
  const isWide = useMediaQuery("(min-width: 48em)");

  return (
    <Toaster
      theme={resolvedTheme}
      position={isWide === false ? "top-center" : "bottom-right"}
      offset={isWide === false ? MOBILE_TOP_OFFSET : undefined}
      mobileOffset={MOBILE_TOP_OFFSET}
    />
  );
}
