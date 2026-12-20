import { useSyncExternalStore } from "react";

import { Asset } from "@/api/openapi-schema";

export type AttachmentFocus = {
  asset: Asset;
  query?: string;
  page?: number;
};

let current: AttachmentFocus | null = null;
const listeners = new Set<() => void>();

function emit() {
  listeners.forEach((l) => l());
}

export function openAttachmentFocus(focus: AttachmentFocus) {
  current = focus;
  emit();
}

export function closeAttachmentFocus() {
  current = null;
  emit();
}

function subscribe(listener: () => void) {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

export function useAttachmentFocus() {
  return useSyncExternalStore(
    subscribe,
    () => current,
    () => null,
  );
}
