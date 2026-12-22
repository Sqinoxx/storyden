import { TrashItem, TrashItemKind } from "@/api/openapi-schema";

const DAY_MS = 24 * 60 * 60 * 1000;

export function trashItemURL({ id, kind, slug }: TrashItem): string {
  switch (kind) {
    case TrashItemKind.thread:
      return `/t/${slug}`;
    case TrashItemKind.reply:
      return `/t/${slug}#${id}`;
    case TrashItemKind.node:
      return `/l/${slug}`;
    case TrashItemKind.listing:
      return `/flohmarkt/${slug}`;
  }
}

export function trashDaysLeft(expiresAt: string, now = Date.now()): number {
  return Math.max(0, Math.ceil((new Date(expiresAt).getTime() - now) / DAY_MS));
}
