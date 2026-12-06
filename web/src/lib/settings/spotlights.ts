import { z } from "zod";

export const SpotlightTargets = ["marketplace"] as const;
export type SpotlightTarget = (typeof SpotlightTargets)[number];

export const SpotlightConfigSchema = z.object({
  enabled: z.boolean().default(true),
  title: z.string().max(80).default(""),
  description: z.string().max(280).default(""),
  version: z.number().int().min(1).default(1),
});
export type SpotlightConfig = z.infer<typeof SpotlightConfigSchema>;

export const DefaultSpotlightConfig: SpotlightConfig = {
  enabled: true,
  title: "",
  description: "",
  version: 1,
};

export const SpotlightSettingsSchema = z
  .record(z.string(), SpotlightConfigSchema)
  .default({});
export type SpotlightSettings = z.infer<typeof SpotlightSettingsSchema>;

const storageIds: Record<SpotlightTarget, string> = {
  marketplace: "marketplace-2026-12",
};

export function spotlightConfig(
  settings: SpotlightSettings | undefined,
  target: SpotlightTarget,
): SpotlightConfig {
  return settings?.[target] ?? DefaultSpotlightConfig;
}

export function spotlightStorageId(
  target: SpotlightTarget,
  version: number,
): string {
  const base = storageIds[target];
  return version > 1 ? `${base}:v${version}` : base;
}
