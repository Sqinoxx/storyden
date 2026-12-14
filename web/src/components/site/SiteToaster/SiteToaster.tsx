"use client";

import { Toaster } from "sonner";

import { useTheme } from "@/lib/theme/ThemeProvider";
import { useMediaQuery } from "@/utils/useMediaQuery";

export function SiteToaster() {
  const { resolvedTheme } = useTheme();
  const isWide = useMediaQuery("(min-width: 48em)");

  return (
    <Toaster
      theme={resolvedTheme}
      position={isWide === false ? "top-center" : "bottom-right"}
    />
  );
}
