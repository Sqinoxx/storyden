import {
  notificationPushConfigGet,
  notificationPushSubscribe,
  notificationPushUnsubscribe,
} from "@/api/openapi-client/notifications";

export type PushSupport = "supported" | "needs_install" | "unsupported";

export const SERVICE_WORKER_URL = "/sw.js";

function isIOS() {
  if (typeof navigator === "undefined") return false;
  const ua = navigator.userAgent;
  const iPadOS = navigator.platform === "MacIntel" && navigator.maxTouchPoints > 1;
  return /iPad|iPhone|iPod/.test(ua) || iPadOS;
}

function isStandalone() {
  if (typeof window === "undefined") return false;
  const nav = navigator as Navigator & { standalone?: boolean };
  return (
    window.matchMedia?.("(display-mode: standalone)").matches ||
    window.matchMedia?.("(display-mode: fullscreen)").matches ||
    nav.standalone === true
  );
}

export function getPushSupport(): PushSupport {
  if (typeof window === "undefined") return "unsupported";

  const capable =
    "serviceWorker" in navigator &&
    "PushManager" in window &&
    "Notification" in window;

  if (capable) return "supported";
  if (isIOS() && !isStandalone()) return "needs_install";
  return "unsupported";
}

export function getPermission(): NotificationPermission | "unsupported" {
  if (typeof window === "undefined" || !("Notification" in window)) {
    return "unsupported";
  }
  return Notification.permission;
}

export async function registerServiceWorker() {
  if (getPushSupport() !== "supported") return undefined;
  return navigator.serviceWorker.register(SERVICE_WORKER_URL, { scope: "/" });
}

async function readyRegistration() {
  await registerServiceWorker();
  return navigator.serviceWorker.ready;
}

export async function getCurrentSubscription() {
  if (getPushSupport() !== "supported") return null;
  const reg = await navigator.serviceWorker.getRegistration(SERVICE_WORKER_URL);
  if (!reg) return null;
  return reg.pushManager.getSubscription();
}

function urlBase64ToUint8Array(base64: string) {
  const padding = "=".repeat((4 - (base64.length % 4)) % 4);
  const normalised = (base64 + padding).replace(/-/g, "+").replace(/_/g, "/");
  const raw = atob(normalised);
  const out = new Uint8Array(raw.length);
  for (let i = 0; i < raw.length; i++) out[i] = raw.charCodeAt(i);
  return out;
}

function sameKey(sub: PushSubscription, key: Uint8Array) {
  const current = sub.options.applicationServerKey;
  if (!current) return false;
  const a = new Uint8Array(current);
  if (a.length !== key.length) return false;
  return a.every((v, i) => v === key[i]);
}

async function sendToServer(sub: PushSubscription) {
  const json = sub.toJSON();
  const p256dh = json.keys?.["p256dh"];
  const auth = json.keys?.["auth"];
  if (!json.endpoint || !p256dh || !auth) {
    throw new Error("incomplete push subscription");
  }
  await notificationPushSubscribe({
    endpoint: json.endpoint,
    keys: { p256dh, auth },
  });
}

export type EnableResult = "enabled" | "denied" | "unsupported" | "disabled";

export async function enablePush(): Promise<EnableResult> {
  if (getPushSupport() !== "supported") return "unsupported";

  const config = await notificationPushConfigGet();
  if (!config.enabled || !config.vapid_public_key) return "disabled";

  const permission =
    Notification.permission === "default"
      ? await Notification.requestPermission()
      : Notification.permission;

  if (permission !== "granted") return "denied";

  const reg = await readyRegistration();
  const key = urlBase64ToUint8Array(config.vapid_public_key);

  let sub = await reg.pushManager.getSubscription();
  if (sub && !sameKey(sub, key)) {
    await sub.unsubscribe();
    sub = null;
  }

  if (!sub) {
    sub = await reg.pushManager.subscribe({
      userVisibleOnly: true,
      applicationServerKey: key,
    });
  }

  await sendToServer(sub);

  return "enabled";
}

export async function disablePush() {
  const sub = await getCurrentSubscription();
  if (!sub) return;

  const endpoint = sub.endpoint;
  await sub.unsubscribe();
  await notificationPushUnsubscribe({ endpoint });
}

export async function resyncPush() {
  if (getPermission() !== "granted") return;
  const sub = await getCurrentSubscription();
  if (!sub) return;
  await sendToServer(sub);
}
