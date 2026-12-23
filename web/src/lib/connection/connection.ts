import { useSyncExternalStore } from "react";
import { mutate } from "swr";

import { RequestError } from "@/api/common";
import { getAPIAddress } from "@/config";

export type ConnectionState =
  | { status: "online" }
  | { status: "waiting"; retryAt: number; seconds: number }
  | { status: "checking" }
  | { status: "restored" };

const CONFIRM_DELAY_MS = 1_000;
const PROBE_TIMEOUT_MS = 8_000;
const RESTORED_VISIBLE_MS = 2_500;
const RETRY_SECONDS = [5, 10, 15, 30];
const JITTER = 0.2;

const ONLINE: ConnectionState = { status: "online" };

let state: ConnectionState = ONLINE;
let attempt = 0;
let confirming = false;
let timer: ReturnType<typeof setTimeout> | undefined;

const listeners = new Set<() => void>();

function setState(next: ConnectionState) {
  state = next;
  listeners.forEach((listener) => listener());
}

function schedule(fn: () => void, delay: number) {
  clearTimeout(timer);
  timer = setTimeout(fn, delay);
}

export function isGatewayStatus(status: number): boolean {
  return status === 502 || status === 503 || status === 504;
}

export function isConnectionError(error: unknown): boolean {
  return (
    error instanceof TypeError ||
    (error instanceof RequestError && isGatewayStatus(error.status))
  );
}

async function probe(): Promise<boolean> {
  const controller = new AbortController();
  const timeout = setTimeout(() => controller.abort(), PROBE_TIMEOUT_MS);

  try {
    const response = await fetch(`${getAPIAddress()}/api/version`, {
      cache: "no-store",
      credentials: "omit",
      signal: controller.signal,
    });
    return response.status < 500;
  } catch {
    return false;
  } finally {
    clearTimeout(timeout);
  }
}

function waitForRetry() {
  const step = Math.min(attempt, RETRY_SECONDS.length - 1);
  const base = RETRY_SECONDS[step] ?? 30;
  // Spread clients out so they don't all hit a freshly booted server at once.
  const seconds = Math.round(base * (1 + Math.random() * JITTER));
  attempt += 1;

  setState({
    status: "waiting",
    retryAt: Date.now() + seconds * 1_000,
    seconds,
  });
  schedule(() => {
    if (!document.hidden) void retryConnection();
  }, seconds * 1_000);
}

export async function retryConnection() {
  if (state.status !== "waiting") return;

  clearTimeout(timer);
  setState({ status: "checking" });

  if (!(await probe())) {
    waitForRetry();
    return;
  }

  attempt = 0;
  setState({ status: "restored" });
  schedule(() => setState(ONLINE), RESTORED_VISIBLE_MS);
  void mutate(() => true);
}

export function reportConnectionProblem() {
  if (typeof window === "undefined") return;
  if (confirming || state.status === "waiting" || state.status === "checking") {
    return;
  }

  confirming = true;
  setTimeout(async () => {
    const reachable = await probe();
    confirming = false;
    if (!reachable) waitForRetry();
  }, CONFIRM_DELAY_MS);
}

export function watchConnection() {
  const retry = () => void retryConnection();
  const retryWhenVisible = () => {
    if (state.status !== "waiting" || document.hidden) return;
    if (Date.now() >= state.retryAt) retry();
  };

  window.addEventListener("offline", reportConnectionProblem);
  window.addEventListener("online", retry);
  document.addEventListener("visibilitychange", retryWhenVisible);

  return () => {
    window.removeEventListener("offline", reportConnectionProblem);
    window.removeEventListener("online", retry);
    document.removeEventListener("visibilitychange", retryWhenVisible);
  };
}

function subscribe(listener: () => void) {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

export function useConnection(): ConnectionState {
  return useSyncExternalStore(
    subscribe,
    () => state,
    () => ONLINE,
  );
}
