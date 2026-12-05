import { getColourVariants } from "@/utils/colour";

export function buildThemeCSS(accentColour: string): string {
  const rules = Object.entries(getColourVariants(accentColour))
    .map(([k, v]) => `${k}: ${v};`)
    .join(" ");

  return `:root { ${rules} }`;
}
