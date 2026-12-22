import { API_ADDRESS } from "@/config";

import { MAX_BATCH, UsageEvent, encodeReport } from "./events";

const FLUSH_DELAY = 5_000;

let queue: UsageEvent[] = [];
let timer: ReturnType<typeof setTimeout> | undefined;

function isStandalone() {
  return (
    window.matchMedia("(display-mode: standalone)").matches ||
    (navigator as { standalone?: boolean }).standalone === true
  );
}

/**
 * Notes what happens on a page for the admin statistics. Nothing is stored on
 * the device and the server keeps no name with it.
 */
export function trackUsage(event: UsageEvent) {
  if (typeof window === "undefined" || !navigator.sendBeacon) return;

  queue.push(event);

  if (document.visibilityState === "hidden") {
    queueMicrotask(flushUsage);
  } else if (queue.length >= MAX_BATCH) {
    flushUsage();
  } else {
    timer ??= setTimeout(flushUsage, FLUSH_DELAY);
  }
}

export function flushUsage() {
  clearTimeout(timer);
  timer = undefined;
  if (queue.length === 0) return;

  const events = queue;
  queue = [];

  // Error pages may render without the injected config, the API is unknown then.
  if (!("__storyden__" in window)) return;

  for (let i = 0; i < events.length; i += MAX_BATCH) {
    navigator.sendBeacon(
      `${API_ADDRESS}/api/beacon`,
      encodeReport(events.slice(i, i + MAX_BATCH), isStandalone()),
    );
  }
}
