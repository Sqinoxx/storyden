self.addEventListener("install", () => {
  self.skipWaiting();
});

self.addEventListener("activate", (event) => {
  event.waitUntil(self.clients.claim());
});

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
