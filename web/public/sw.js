// Bump the version whenever offline.html changes, otherwise browsers keep the old copy.
const OFFLINE_CACHE = "offline-v1";
const OFFLINE_URL = "/offline.html";

self.addEventListener("install", (event) => {
  self.skipWaiting();
  event.waitUntil(
    caches
      .open(OFFLINE_CACHE)
      .then((cache) => cache.add(new Request(OFFLINE_URL, { cache: "reload" })))
      .catch(() => undefined),
  );
});

self.addEventListener("activate", (event) => {
  event.waitUntil(
    Promise.all([
      self.clients.claim(),
      self.registration.navigationPreload
        ? self.registration.navigationPreload.enable()
        : undefined,
      caches
        .keys()
        .then((keys) =>
          Promise.all(
            keys
              .filter((key) => key.startsWith("offline-") && key !== OFFLINE_CACHE)
              .map((key) => caches.delete(key)),
          ),
        ),
    ]),
  );
});

self.addEventListener("fetch", (event) => {
  if (event.request.mode !== "navigate" || event.request.method !== "GET") return;
  event.respondWith(navigate(event));
});

async function navigate(event) {
  try {
    const response =
      (await event.preloadResponse) || (await fetch(event.request));
    const isPage = !new URL(event.request.url).pathname.startsWith("/api/");
    if (isPage && [502, 503, 504].includes(response.status)) {
      return (await offlinePage()) || response;
    }
    return response;
  } catch (error) {
    const page = await offlinePage();
    if (page) return page;
    throw error;
  }
}

function offlinePage() {
  return caches.match(OFFLINE_URL, { cacheName: OFFLINE_CACHE });
}

self.addEventListener("push", (event) => {
  let data = {};
  try {
    data = event.data ? event.data.json() : {};
  } catch {
    data = { body: event.data ? event.data.text() : "" };
  }

  const title = data.title || "Neue Benachrichtigung";
  const url = data.url || "/notifications";

  event.waitUntil(
    self.registration.showNotification(title, {
      body: data.body || "",
      tag: data.tag,
      renotify: Boolean(data.tag),
      icon: "/icon-192x192.png",
      badge: "/badge-96x96.png",
      data: { url },
    }),
  );
});

self.addEventListener("notificationclick", (event) => {
  event.notification.close();
  event.waitUntil(reportOpen());

  const target = new URL(
    (event.notification.data && event.notification.data.url) || "/",
    self.location.origin,
  ).href;

  event.waitUntil(
    self.clients
      .matchAll({ type: "window", includeUncontrolled: true })
      .then((windows) => {
        for (const client of windows) {
          if (new URL(client.url).origin !== self.location.origin) continue;
          if (client.url === target) return client.focus();
          if (!("navigate" in client)) continue;
          return client
            .focus()
            .then((c) => c.navigate(target))
            .catch(() => self.clients.openWindow(target));
        }
        return self.clients.openWindow(target);
      }),
  );
});

function reportOpen() {
  return fetch(`${apiAddress()}/api/beacon`, {
    method: "POST",
    mode: "cors",
    credentials: "include",
    keepalive: true,
    headers: { "Content-Type": "text/plain" },
    body: JSON.stringify({ e: [{ t: "push_open" }] }),
  }).catch(() => undefined);
}

function apiAddress() {
  const configured = new URL(self.location.href).searchParams.get("api");
  return (configured || self.location.origin).replace(/\/+$/, "");
}

self.addEventListener("pushsubscriptionchange", (event) => {
  const options =
    (event.oldSubscription && event.oldSubscription.options) || null;

  event.waitUntil(
    Promise.resolve(event.newSubscription)
      .then((sub) => {
        if (sub) return sub;
        if (!options || !options.applicationServerKey) return null;
        return self.registration.pushManager.subscribe({
          userVisibleOnly: true,
          applicationServerKey: options.applicationServerKey,
        });
      })
      .then((sub) => {
        if (!sub) return;
        const json = sub.toJSON();
        if (!json.endpoint || !json.keys) return;
        return fetch(`${apiAddress()}/api/notifications/push/subscriptions`, {
          method: "PUT",
          mode: "cors",
          credentials: "include",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({
            endpoint: json.endpoint,
            keys: { p256dh: json.keys.p256dh, auth: json.keys.auth },
          }),
        });
      })
      .catch(() => undefined),
  );
});
